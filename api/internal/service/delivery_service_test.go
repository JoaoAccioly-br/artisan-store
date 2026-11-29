package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type fakeDeliveryQuerier struct {
	sqlc.Querier
	zones         map[uuid.UUID]sqlc.DeliveryZone
	deliveries    map[uuid.UUID]sqlc.Delivery
	orders        map[uuid.UUID]sqlc.Order
	users         map[uuid.UUID]sqlc.User
	payments      map[uuid.UUID]sqlc.Payment
	zoneLinkCount int64
}

func newFakeDeliveryQuerier() *fakeDeliveryQuerier {
	return &fakeDeliveryQuerier{
		zones:      make(map[uuid.UUID]sqlc.DeliveryZone),
		deliveries: make(map[uuid.UUID]sqlc.Delivery),
		orders:     make(map[uuid.UUID]sqlc.Order),
		users:      make(map[uuid.UUID]sqlc.User),
		payments:   make(map[uuid.UUID]sqlc.Payment),
	}
}

func (f *fakeDeliveryQuerier) runInTx(_ context.Context, fn func(q sqlc.Querier) error) error {
	return fn(f)
}

func (f *fakeDeliveryQuerier) ListActiveDeliveryZones(_ context.Context) ([]sqlc.DeliveryZone, error) {
	out := make([]sqlc.DeliveryZone, 0, len(f.zones))
	for _, z := range f.zones {
		if z.Active {
			out = append(out, z)
		}
	}
	return out, nil
}

func (f *fakeDeliveryQuerier) CreateDeliveryZone(_ context.Context, arg sqlc.CreateDeliveryZoneParams) (sqlc.DeliveryZone, error) {
	now := time.Now().UTC()
	z := sqlc.DeliveryZone{
		ID:               arg.ID,
		Neighborhood:     arg.Neighborhood,
		CepStart:         arg.CepStart,
		CepEnd:           arg.CepEnd,
		FeeCents:         arg.FeeCents,
		EstimatedMinutes: arg.EstimatedMinutes,
		Active:           arg.Active,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	f.zones[z.ID] = z
	return z, nil
}

func (f *fakeDeliveryQuerier) GetDeliveryZoneByID(_ context.Context, id uuid.UUID) (sqlc.DeliveryZone, error) {
	z, ok := f.zones[id]
	if !ok {
		return sqlc.DeliveryZone{}, pgx.ErrNoRows
	}
	return z, nil
}

func (f *fakeDeliveryQuerier) CountDeliveriesByZoneID(_ context.Context, _ pgtype.UUID) (int64, error) {
	return f.zoneLinkCount, nil
}

func (f *fakeDeliveryQuerier) DeleteDeliveryZone(_ context.Context, id uuid.UUID) (int64, error) {
	if _, ok := f.zones[id]; !ok {
		return 0, nil
	}
	delete(f.zones, id)
	return 1, nil
}

func (f *fakeDeliveryQuerier) GetDeliveryByID(_ context.Context, id uuid.UUID) (sqlc.GetDeliveryByIDRow, error) {
	d, ok := f.deliveries[id]
	if !ok {
		return sqlc.GetDeliveryByIDRow{}, pgx.ErrNoRows
	}
	o := f.orders[d.OrderID]
	var driverName string
	if d.DriverID.Valid {
		driverName = f.users[uuid.UUID(d.DriverID.Bytes)].Name
	}
	return sqlc.GetDeliveryByIDRow{
		ID:               d.ID,
		OrderID:          d.OrderID,
		DriverID:         d.DriverID,
		DeliveryZoneID:   d.DeliveryZoneID,
		AddressSnapshot:  d.AddressSnapshot,
		Status:           d.Status,
		FeeCents:         d.FeeCents,
		EstimatedMinutes: d.EstimatedMinutes,
		FailureReason:    d.FailureReason,
		DispatchedAt:     d.DispatchedAt,
		DeliveredAt:      d.DeliveredAt,
		CreatedAt:        d.CreatedAt,
		UpdatedAt:        d.UpdatedAt,
		OrderNumber:      o.OrderNumber,
		CustomerName:     o.CustomerName,
		CustomerPhone:    o.CustomerPhone,
		PaymentMethod:    o.PaymentMethod,
		PaymentStatus:    o.PaymentStatus,
		TotalCents:       o.TotalCents,
		ChangeForCents:   o.ChangeForCents,
		DriverName:       driverName,
	}, nil
}

func (f *fakeDeliveryQuerier) GetDeliveryByIDForUpdate(_ context.Context, id uuid.UUID) (sqlc.Delivery, error) {
	d, ok := f.deliveries[id]
	if !ok {
		return sqlc.Delivery{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeDeliveryQuerier) GetUserByID(_ context.Context, id uuid.UUID) (sqlc.User, error) {
	u, ok := f.users[id]
	if !ok {
		return sqlc.User{}, pgx.ErrNoRows
	}
	return u, nil
}

func (f *fakeDeliveryQuerier) AssignDeliveryDriver(_ context.Context, arg sqlc.AssignDeliveryDriverParams) (sqlc.Delivery, error) {
	d := f.deliveries[arg.ID]
	d.DriverID = arg.DriverID
	d.Status = arg.Status
	d.FailureReason = ""
	d.UpdatedAt = time.Now().UTC()
	f.deliveries[arg.ID] = d
	return d, nil
}

func (f *fakeDeliveryQuerier) UpdateDeliveryStatus(_ context.Context, arg sqlc.UpdateDeliveryStatusParams) (sqlc.Delivery, error) {
	d := f.deliveries[arg.ID]
	d.Status = arg.Status
	d.FailureReason = arg.FailureReason
	d.DispatchedAt = arg.DispatchedAt
	d.DeliveredAt = arg.DeliveredAt
	d.UpdatedAt = time.Now().UTC()
	f.deliveries[arg.ID] = d
	return d, nil
}

func (f *fakeDeliveryQuerier) GetOrderByIDForUpdate(_ context.Context, id uuid.UUID) (sqlc.Order, error) {
	o, ok := f.orders[id]
	if !ok {
		return sqlc.Order{}, pgx.ErrNoRows
	}
	return o, nil
}

func (f *fakeDeliveryQuerier) MarkNonPixPendingPaymentsPaidByOrderID(_ context.Context, arg sqlc.MarkNonPixPendingPaymentsPaidByOrderIDParams) error {
	for id, p := range f.payments {
		if p.OrderID == arg.OrderID && p.Status == string(domain.PaymentRecordStatusPending) && p.Method != string(domain.PaymentMethodPixOnline) {
			p.Status = string(domain.PaymentRecordStatusPaid)
			p.PaidAt = arg.PaidAt
			f.payments[id] = p
		}
	}
	return nil
}

func (f *fakeDeliveryQuerier) UpdateOrderState(_ context.Context, arg sqlc.UpdateOrderStateParams) (sqlc.Order, error) {
	o := f.orders[arg.ID]
	o.Status = arg.Status
	o.PaymentStatus = arg.PaymentStatus
	o.UpdatedAt = time.Now().UTC()
	f.orders[arg.ID] = o
	return o, nil
}

func TestDeliveryService_UnitEdgeCases(t *testing.T) {
	ctx := context.Background()

	t.Run("constructor requires non-nil pool", func(t *testing.T) {
		svc, err := NewDeliveryService(nil, nil, nil)
		assert.Nil(t, svc)
		require.Error(t, err)
	})

	t.Run("QuoteDelivery validates input, matches zone, and returns DELIVERY_ZONE_NOT_COVERED", func(t *testing.T) {
		fq := newFakeDeliveryQuerier()
		svc := newDeliveryServiceWithQuerier(fq, fq.runInTx, nil, nil)

		_, err := svc.QuoteDelivery(ctx, "", "")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		_, err = svc.CreateDeliveryZone(ctx, CreateDeliveryZoneInput{
			Neighborhood:     "Jardins",
			CEPStart:         "01400-000",
			CEPEnd:           "01499-999",
			FeeCents:         900,
			EstimatedMinutes: 35,
			Active:           true,
		})
		require.NoError(t, err)

		q, err := svc.QuoteDelivery(ctx, "01415-001", "")
		require.NoError(t, err)
		assert.Equal(t, "Jardins", q.Neighborhood)
		assert.Equal(t, int64(900), q.FeeCents)
		assert.Equal(t, 35, q.EstimatedMinutes)

		_, err = svc.QuoteDelivery(ctx, "99999-000", "Longe")
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)
		assert.Equal(t, "DELIVERY_ZONE_NOT_COVERED", domErr.Details["reason"])
	})

	t.Run("CreateDeliveryZone validates CEP pairs and DeleteDeliveryZone blocks linked deliveries", func(t *testing.T) {
		fq := newFakeDeliveryQuerier()
		svc := newDeliveryServiceWithQuerier(fq, fq.runInTx, nil, nil)

		_, err := svc.CreateDeliveryZone(ctx, CreateDeliveryZoneInput{
			Neighborhood:     "A",
			CEPStart:         "01400-000",
			CEPEnd:           "",
			FeeCents:         -10,
			EstimatedMinutes: 0,
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "neighborhood")
		assert.Contains(t, domErr.Details, "cep_range")
		assert.Contains(t, domErr.Details, "fee_cents")
		assert.Contains(t, domErr.Details, "estimated_minutes")

		z, err := svc.CreateDeliveryZone(ctx, CreateDeliveryZoneInput{
			Neighborhood:     "Moema",
			CEPStart:         "04077-000",
			CEPEnd:           "04077-999",
			FeeCents:         700,
			EstimatedMinutes: 25,
			Active:           true,
		})
		require.NoError(t, err)

		fq.zoneLinkCount = 2
		err = svc.DeleteDeliveryZone(ctx, z.ID)
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)
	})

	t.Run("AssignDeliveryDriver validates driver role/active and UpdateDeliveryStatus syncs order & RBAC", func(t *testing.T) {
		fq := newFakeDeliveryQuerier()
		pub := &recordedOrderEvents{}
		svc := newDeliveryServiceWithQuerier(fq, fq.runInTx, pub, nil)

		driverA := uuid.New()
		driverB := uuid.New()
		kitchenID := uuid.New()
		inactiveDriver := uuid.New()
		fq.users[driverA] = sqlc.User{ID: driverA, Name: "Entregador A", Role: string(domain.RoleEntregador), Active: true}
		fq.users[driverB] = sqlc.User{ID: driverB, Name: "Entregador B", Role: string(domain.RoleEntregador), Active: true}
		fq.users[kitchenID] = sqlc.User{ID: kitchenID, Name: "Cozinha", Role: string(domain.RoleCozinha), Active: true}
		fq.users[inactiveDriver] = sqlc.User{ID: inactiveDriver, Name: "Inativo", Role: string(domain.RoleEntregador), Active: false}

		orderID := uuid.New()
		deliveryID := uuid.New()
		payID := uuid.New()
		fq.orders[orderID] = sqlc.Order{
			ID:            orderID,
			OrderNumber:   101,
			OrderType:     string(domain.OrderTypeDelivery),
			Status:        string(domain.OrderStatusReady),
			PaymentMethod: string(domain.PaymentMethodCashDelivery),
			PaymentStatus: string(domain.PaymentStatusPending),
			TotalCents:    5000,
		}
		fq.deliveries[deliveryID] = sqlc.Delivery{
			ID:              deliveryID,
			OrderID:         orderID,
			Status:          string(domain.DeliveryStatusPending),
			AddressSnapshot: []byte(`{"street":"Rua A","number":"1","neighborhood":"Centro","city":"SP","state":"SP","zip_code":"01001000"}`),
		}
		fq.payments[payID] = sqlc.Payment{
			ID:          payID,
			OrderID:     orderID,
			Provider:    domain.PaymentProviderNameManual,
			Method:      string(domain.PaymentMethodCashDelivery),
			Status:      string(domain.PaymentRecordStatusPending),
			AmountCents: 5000,
		}

		// Rejeita cozinha e entregador inativo
		_, err := svc.AssignDeliveryDriver(ctx, deliveryID, kitchenID)
		require.Error(t, err)
		_, err = svc.AssignDeliveryDriver(ctx, deliveryID, inactiveDriver)
		require.Error(t, err)

		// Atribui entregador A
		assigned, err := svc.AssignDeliveryDriver(ctx, deliveryID, driverA)
		require.NoError(t, err)
		assert.Equal(t, domain.DeliveryStatusAssigned, assigned.Status)
		require.NotNil(t, assigned.DriverID)
		assert.Equal(t, driverA, *assigned.DriverID)

		// Entregador B não pode visualizar ou alterar entrega de A
		_, err = svc.GetDelivery(ctx, driverB, domain.RoleEntregador, deliveryID)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeForbidden, domErr.Code)

		_, err = svc.UpdateDeliveryStatus(ctx, driverB, domain.RoleEntregador, deliveryID, UpdateDeliveryStatusInput{
			Status: domain.DeliveryStatusOut,
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeForbidden, domErr.Code)

		// Entregador A avança para em_rota -> pedido sincroniza para saiu_para_entrega
		outDel, err := svc.UpdateDeliveryStatus(ctx, driverA, domain.RoleEntregador, deliveryID, UpdateDeliveryStatusInput{
			Status: domain.DeliveryStatusOut,
		})
		require.NoError(t, err)
		assert.Equal(t, domain.DeliveryStatusOut, outDel.Status)
		assert.NotNil(t, outDel.DispatchedAt)
		assert.Equal(t, string(domain.OrderStatusOutForDelivery), fq.orders[orderID].Status)

		// falhou sem motivo -> erro de validação
		_, err = svc.UpdateDeliveryStatus(ctx, driverA, domain.RoleEntregador, deliveryID, UpdateDeliveryStatusInput{
			Status: domain.DeliveryStatusFailed,
		})
		require.Error(t, err)

		// Entregador A conclui entrega -> pedido vai para entregue e pagamento dinheiro vira pago
		doneDel, err := svc.UpdateDeliveryStatus(ctx, driverA, domain.RoleEntregador, deliveryID, UpdateDeliveryStatusInput{
			Status: domain.DeliveryStatusDelivered,
		})
		require.NoError(t, err)
		assert.Equal(t, domain.DeliveryStatusDelivered, doneDel.Status)
		assert.NotNil(t, doneDel.DeliveredAt)
		assert.Equal(t, string(domain.OrderStatusDelivered), fq.orders[orderID].Status)
		assert.Equal(t, string(domain.PaymentStatusPaid), fq.orders[orderID].PaymentStatus)
		assert.Equal(t, string(domain.PaymentRecordStatusPaid), fq.payments[payID].Status)
		assert.Len(t, pub.updated, 2)
	})
}
