package service

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type spyRefundProvider struct {
	payment.Provider
	refundCalls []payment.RefundRequest
	refundErr   error
}

func (s *spyRefundProvider) RefundPixCharge(ctx context.Context, req payment.RefundRequest) error {
	s.refundCalls = append(s.refundCalls, req)
	if s.refundErr != nil {
		return s.refundErr
	}
	return s.Provider.RefundPixCharge(ctx, req)
}

func TestPaymentService_WebhookAndListOrderPayments(t *testing.T) {
	const webhookSecret = "unit-webhook-secret"
	ctx := context.Background()

	setup := func() (*fakeOrderDB, *seededOrderCatalog, *recordedOrderEvents, *spyRefundProvider, *PaymentService, *OrderService) {
		db := newFakeOrderDB()
		cat := seedFakeOrderCatalog(db)
		pub := &recordedOrderEvents{}
		baseProv := payment.NewFakeProvider(payment.FakeProviderConfig{WebhookSecret: webhookSecret})
		prov := &spyRefundProvider{Provider: baseProv}
		paySvc := newPaymentServiceWithQuerier(db, db.runInTx, prov, pub, nil)
		ordSvc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{PaymentProvider: prov}, nil)
		return db, &cat, pub, prov, paySvc, ordSvc
	}

	makeSignedRequest := func(body string) (http.Header, []byte) {
		raw := []byte(body)
		h := http.Header{}
		h.Set(payment.WebhookSignatureHeader, payment.SignWebhookBody(webhookSecret, raw))
		return h, raw
	}

	t.Run("constructor validation", func(t *testing.T) {
		svc, err := NewPaymentService(nil, nil, nil, nil)
		assert.Nil(t, svc)
		require.Error(t, err)
	})

	t.Run("happy path confirms Pix order, commits reservations, emits SSE, and replays idempotently", func(t *testing.T) {
		db, cat, pub, _, paySvc, ordSvc := setup()

		ord, _, err := ordSvc.CreatePublicOrder(ctx, "pay-happy-001", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Ana Pix",
			CustomerPhone: "11999998888",
			PaymentMethod: domain.PaymentMethodPixOnline,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 7}}, // 10 - 7 = 3 <= min 4 -> stock.low
		})
		require.NoError(t, err)
		require.NotNil(t, ord.Payment)

		body := fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":%d,"external_ref":"gw_ext_1"}`, ord.Payment.TxID, ord.TotalCents)
		h, raw := makeSignedRequest(body)

		status, err := paySvc.HandlePixWebhook(ctx, h, raw)
		require.NoError(t, err)
		assert.Equal(t, "confirmed", status)

		assert.Equal(t, string(domain.OrderStatusConfirmed), db.state.orders[ord.ID].Status)
		assert.Equal(t, string(domain.PaymentStatusPaid), db.state.orders[ord.ID].PaymentStatus)
		assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)
		assert.Equal(t, int32(0), db.state.variants[cat.readyVarID].ReservedStock)
		assert.Len(t, pub.updated, 1)
		assert.Len(t, pub.stock, 1)

		// Replay idempotente retorna already_paid sem duplicar eventos ou baixa
		status2, err := paySvc.HandlePixWebhook(ctx, h, raw)
		require.NoError(t, err)
		assert.Equal(t, "already_paid", status2)
		assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)
		assert.Len(t, pub.updated, 1)

		// ListOrderPayments retorna pagamento pago
		list, err := paySvc.ListOrderPayments(ctx, ord.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, domain.PaymentRecordStatusPaid, list[0].Status)
		assert.Equal(t, "gw_ext_1", list[0].ExternalRef)
	})

	t.Run("rejects invalid HMAC, amount mismatch, and unknown txid", func(t *testing.T) {
		_, cat, _, _, paySvc, ordSvc := setup()

		ord, _, err := ordSvc.CreatePublicOrder(ctx, "pay-bad-001", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Bia Pix",
			CustomerPhone: "11999997777",
			PaymentMethod: domain.PaymentMethodPixOnline,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.NoError(t, err)

		// Invalid HMAC -> 401
		badHeaders := http.Header{}
		badHeaders.Set(payment.WebhookSignatureHeader, "sha256=deadbeef")
		_, err = paySvc.HandlePixWebhook(ctx, badHeaders, []byte(`{"txid":"`+ord.Payment.TxID+`","status":"paid","amount_cents":2990}`))
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeUnauthorized, domErr.Code)

		// Amount mismatch -> 400
		hMismatch, rawMismatch := makeSignedRequest(fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":100}`, ord.Payment.TxID))
		_, err = paySvc.HandlePixWebhook(ctx, hMismatch, rawMismatch)
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		// Unknown txid -> 404
		hMissing, rawMissing := makeSignedRequest(`{"txid":"ART_NON_EXISTENT","status":"paid","amount_cents":2990}`)
		_, err = paySvc.HandlePixWebhook(ctx, hMissing, rawMissing)
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeNotFound, domErr.Code)
	})

	t.Run("late webhook after expiration does not revive cancelled order and triggers refund", func(t *testing.T) {
		db, cat, pub, prov, paySvc, ordSvc := setup()

		ord, _, err := ordSvc.CreatePublicOrder(ctx, "pay-late-001", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Carlos Tardio",
			CustomerPhone: "11999996666",
			PaymentMethod: domain.PaymentMethodPixOnline,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 2}},
		})
		require.NoError(t, err)

		// Simula expiração via worker: libera reserva, expira pagamento e cancela pedido
		_, err = ordSvc.CancelOrder(ctx, uuid.New(), ord.ID, CancelOrderInput{Reason: "Expirado"})
		require.NoError(t, err)
		require.Equal(t, int32(0), db.state.variants[cat.readyVarID].ReservedStock)
		require.Equal(t, int32(10), db.state.variants[cat.readyVarID].CurrentStock)

		body := fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":%d}`, ord.Payment.TxID, ord.TotalCents)
		h, raw := makeSignedRequest(body)

		status, err := paySvc.HandlePixWebhook(ctx, h, raw)
		require.NoError(t, err)
		assert.Equal(t, "late_payment_rejected", status)

		// Pedido continua cancelado e estoque intacto; refund foi disparado e pagamento marcado estornado
		assert.Equal(t, string(domain.OrderStatusCancelled), db.state.orders[ord.ID].Status)
		assert.Equal(t, int32(10), db.state.variants[cat.readyVarID].CurrentStock)
		assert.Len(t, prov.refundCalls, 1)
		assert.Equal(t, ord.Payment.TxID, prov.refundCalls[0].TxID)
		assert.Equal(t, string(domain.PaymentRecordStatusRefunded), db.state.payments[ord.Payment.ID].Status)
		assert.Len(t, pub.updated, 1) // apenas o cancelamento inicial
	})

	t.Run("ignores non-paid webhook events cleanly", func(t *testing.T) {
		_, _, _, _, paySvc, _ := setup()
		h, raw := makeSignedRequest(`{"txid":"ART123","status":"expired","amount_cents":1000}`)
		status, err := paySvc.HandlePixWebhook(ctx, h, raw)
		require.NoError(t, err)
		assert.Equal(t, "ignored", status)
	})
}

func (tx *fakeOrderTx) GetPaymentByTxID(_ context.Context, txid pgtype.Text) (sqlc.Payment, error) {
	return tx.GetPaymentByTxIDForUpdate(context.Background(), txid)
}

func (db *fakeOrderDB) GetPaymentByTxID(ctx context.Context, txid pgtype.Text) (sqlc.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetPaymentByTxID(ctx, txid)
}

func (tx *fakeOrderTx) GetPaymentByTxIDForUpdate(_ context.Context, txid pgtype.Text) (sqlc.Payment, error) {
	if !txid.Valid {
		return sqlc.Payment{}, pgx.ErrNoRows
	}
	for _, p := range tx.db.state.payments {
		if p.Txid.Valid && p.Txid.String == txid.String {
			return p, nil
		}
	}
	return sqlc.Payment{}, pgx.ErrNoRows
}

func (tx *fakeOrderTx) MarkPaymentPaid(_ context.Context, arg sqlc.MarkPaymentPaidParams) (sqlc.Payment, error) {
	p, ok := tx.db.state.payments[arg.ID]
	if !ok {
		return sqlc.Payment{}, pgx.ErrNoRows
	}
	p.Status = string(domain.PaymentRecordStatusPaid)
	p.PaidAt = arg.PaidAt
	if arg.ExternalRef != "" {
		p.ExternalRef = pgtype.Text{String: arg.ExternalRef, Valid: true}
	}
	p.UpdatedAt = time.Now().UTC()
	tx.db.state.payments[p.ID] = p
	return p, nil
}

func (tx *fakeOrderTx) ListPaymentsByOrderID(_ context.Context, orderID uuid.UUID) ([]sqlc.Payment, error) {
	var out []sqlc.Payment
	for _, p := range tx.db.state.payments {
		if p.OrderID == orderID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (db *fakeOrderDB) ListPaymentsByOrderID(ctx context.Context, orderID uuid.UUID) ([]sqlc.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListPaymentsByOrderID(ctx, orderID)
}
