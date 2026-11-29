package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type fakeWorkerTx struct {
	*fakeOrderTx
	now time.Time
}

func (tx *fakeWorkerTx) ListExpiredPixOrdersForUpdateSkipLocked(_ context.Context, arg sqlc.ListExpiredPixOrdersForUpdateSkipLockedParams) ([]sqlc.Order, error) {
	out := make([]sqlc.Order, 0)
	for _, o := range tx.db.state.orders {
		if o.Status == string(domain.OrderStatusNew) &&
			o.PaymentMethod == string(domain.PaymentMethodPixOnline) &&
			o.PaymentStatus == string(domain.PaymentStatusPending) &&
			o.ReservationExpiresAt.Valid &&
			!o.ReservationExpiresAt.Time.After(arg.NowAt) {
			out = append(out, o)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ReservationExpiresAt.Time.Before(out[j].ReservationExpiresAt.Time)
	})
	if len(out) > int(arg.Limit) {
		out = out[:arg.Limit]
	}
	return out, nil
}

func TestNewReservationWorker_ValidationAndDefaults(t *testing.T) {
	w, err := NewReservationWorker(nil, nil, ReservationWorkerConfig{}, nil)
	assert.Nil(t, w)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires database pool")

	w = newReservationWorkerWithRunner(nil, nil, ReservationWorkerConfig{}, nil)
	assert.Equal(t, 30*time.Second, w.interval)
	assert.Equal(t, 50, w.batchSize)
}

func TestReservationWorker_ProcessExpiredOnce(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	pub := &recordedOrderEvents{}
	t0 := time.Date(2026, 11, 28, 16, 0, 0, 0, time.UTC)

	svc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{}, nil)
	svc.nowFunc = func() time.Time { return t0 }
	ctx := context.Background()

	// Pedido Pix 1: vai expirar (criado em t0, expira em t0+15m)
	expiredPixOrd, _, err := svc.CreatePublicOrder(ctx, "worker-pix-expired", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "Cliente Expirado",
		CustomerPhone: "11911110000",
		PaymentMethod: domain.PaymentMethodPixOnline,
		Items: []OrderItemInput{
			{ProductVariantID: cat.readyVarID, Quantity: 4},
			{ProductVariantID: cat.madeVarID, Quantity: 2},
		},
	})
	require.NoError(t, err)

	// Pedido Dinheiro na entrega: nunca expira pelo worker
	cashOrd, _, err := svc.CreatePublicOrder(ctx, "worker-cash-keep", CreatePublicOrderInput{
		Type:            domain.OrderTypeDelivery,
		CustomerName:    "Cliente Dinheiro",
		CustomerPhone:   "11922220000",
		DeliveryAddress: defaultDeliveryAddress(),
		PaymentMethod:   domain.PaymentMethodCashDelivery,
		Items:           []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
	})
	require.NoError(t, err)

	// Pedido Pix 2: criado em t0+10m (expira em t0+25m, ainda válido em t0+16m)
	svc.nowFunc = func() time.Time { return t0.Add(10 * time.Minute) }
	activePixOrd, _, err := svc.CreatePublicOrder(ctx, "worker-pix-active", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "Cliente Ativo",
		CustomerPhone: "11933330000",
		PaymentMethod: domain.PaymentMethodPixOnline,
		Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 2}},
	})
	require.NoError(t, err)

	// Estoque reservado antes da varredura: 4 + 1 + 2 = 7 unidades de variação; 300k açúcar, 200k chocolate
	assert.Equal(t, int32(7), db.state.variants[cat.readyVarID].ReservedStock)
	assert.Equal(t, int64(300_000), db.state.materials[cat.matSugarID].ReservedStockMilli)
	assert.Equal(t, int64(200_000), db.state.materials[cat.matChocolateID].ReservedStockMilli)

	workerNow := t0.Add(16 * time.Minute)
	worker := newReservationWorkerWithRunner(func(_ context.Context, fn func(q sqlc.Querier) error) error {
		db.mu.Lock()
		defer db.mu.Unlock()
		snapshot := cloneFakeOrderState(db.state)
		if fnErr := fn(&fakeWorkerTx{fakeOrderTx: &fakeOrderTx{db: db}, now: workerNow}); fnErr != nil {
			db.state = snapshot
			return fnErr
		}
		if db.failTxCommit != nil {
			db.state = snapshot
			return db.failTxCommit
		}
		return nil
	}, pub, ReservationWorkerConfig{Interval: 10 * time.Millisecond, BatchSize: 10}, nil)
	worker.nowFunc = func() time.Time { return workerNow }

	// Se o commit falhar, não deve emitir eventos nem persistir alteração
	db.failTxCommit = errors.New("simulated commit error")
	count, err := worker.ProcessExpiredOnce(ctx)
	require.Error(t, err)
	assert.Equal(t, 0, count)
	assert.Empty(t, pub.expired)
	assert.Equal(t, int32(7), db.state.variants[cat.readyVarID].ReservedStock)
	db.failTxCommit = nil

	// Execução normal em t0+16m: apenas expiredPixOrd vence
	count, err = worker.ProcessExpiredOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	// Reservas liberadas apenas do pedido expirado: 7 - 4 = 3 unidades de variação; 0 materiais
	assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].ReservedStock)
	assert.Equal(t, int64(0), db.state.materials[cat.matSugarID].ReservedStockMilli)
	assert.Equal(t, int64(0), db.state.materials[cat.matChocolateID].ReservedStockMilli)

	gotExpired := db.state.orders[expiredPixOrd.ID]
	assert.Equal(t, string(domain.OrderStatusCancelled), gotExpired.Status)
	assert.Equal(t, string(domain.PaymentStatusExpired), gotExpired.PaymentStatus)
	assert.False(t, gotExpired.ReservationExpiresAt.Valid)
	assert.True(t, gotExpired.CancelledAt.Valid)
	assert.Equal(t, defaultExpiredPixCancelReason, gotExpired.CancellationReason)

	assert.Equal(t, string(domain.OrderStatusNew), db.state.orders[cashOrd.ID].Status)
	assert.Equal(t, string(domain.OrderStatusNew), db.state.orders[activePixOrd.ID].Status)

	require.Len(t, pub.expired, 1)
	assert.Equal(t, expiredPixOrd.ID, pub.expired[0].OrderID)
	assert.Equal(t, domain.OrderStatusCancelled, pub.expired[0].Status)
	assert.Equal(t, domain.PaymentStatusExpired, pub.expired[0].PaymentStatus)

	// Segunda varredura sem novos vencidos retorna 0
	count, err = worker.ProcessExpiredOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestReservationWorker_RunStopsOnCancel(t *testing.T) {
	db := newFakeOrderDB()
	pub := &recordedOrderEvents{}

	worker := newReservationWorkerWithRunner(func(_ context.Context, fn func(q sqlc.Querier) error) error {
		db.mu.Lock()
		defer db.mu.Unlock()
		return fn(&fakeWorkerTx{fakeOrderTx: &fakeOrderTx{db: db}})
	}, pub, ReservationWorkerConfig{Interval: 5 * time.Millisecond, BatchSize: 5}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker.Run(ctx)
	}()

	time.Sleep(25 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker.Run did not stop promptly after context cancellation")
	}
	_ = pgtype.UUID{}
	_ = uuid.Nil
}
