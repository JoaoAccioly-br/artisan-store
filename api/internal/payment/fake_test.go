package payment_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

func TestFakeProvider(t *testing.T) {
	const secret = "fake-webhook-secret"
	p := payment.NewFakeProvider(payment.FakeProviderConfig{
		WebhookSecret: secret,
	})

	assert.Equal(t, domain.PaymentProviderNameFake, p.Name())

	t.Run("creates deterministic Pix charge with valid BR Code", func(t *testing.T) {
		orderID := uuid.MustParse("01930000-0000-7000-8000-000000000099")
		exp := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)

		charge, err := p.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     orderID,
			OrderNumber: 42,
			AmountCents: 3500,
			ExpiresAt:   exp,
		})
		require.NoError(t, err)
		assert.Equal(t, payment.GenerateTxID(orderID), charge.TxID)
		assert.Equal(t, "fake_"+charge.TxID, charge.ExternalRef)
		assert.Contains(t, charge.QRCodePayload, "br.gov.bcb.pix")
		assert.Contains(t, charge.QRCodePayload, "35.00")
		assert.Equal(t, exp, charge.ExpiresAt)
	})

	t.Run("rejects non-positive charge amount", func(t *testing.T) {
		_, err := p.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     uuid.New(),
			AmountCents: 0,
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("verifies and parses webhook statuses", func(t *testing.T) {
		raw := []byte(`{"txid":"ART123","status":"CONCLUIDA","amount_cents":3500,"external_ref":"gw_99"}`)
		h := http.Header{}
		h.Set(payment.WebhookSignatureHeader, payment.SignWebhookBody(secret, raw))

		require.NoError(t, p.VerifyWebhook(h, raw))

		ev, err := p.ParseWebhook(raw)
		require.NoError(t, err)
		assert.Equal(t, "ART123", ev.TxID)
		assert.Equal(t, "paid", ev.Status)
		assert.Equal(t, int64(3500), ev.AmountCents)
		assert.Equal(t, "gw_99", ev.ExternalRef)

		for _, tc := range []struct {
			rawStatus string
			expected  string
		}{
			{rawStatus: "pago", expected: "paid"},
			{rawStatus: "expirado", expected: "expired"},
			{rawStatus: "estornado", expected: "refunded"},
			{rawStatus: "pending", expected: "pending"},
		} {
			ev2, pErr := p.ParseWebhook([]byte(`{"txid":"T1","status":"` + tc.rawStatus + `","amount_cents":100}`))
			require.NoError(t, pErr)
			assert.Equal(t, tc.expected, ev2.Status)
		}

		_, err = p.ParseWebhook(nil)
		require.Error(t, err)
		_, err = p.ParseWebhook([]byte(`{bad json`))
		require.Error(t, err)
		_, err = p.ParseWebhook([]byte(`{"txid":"","status":"","amount_cents":0}`))
		require.Error(t, err)
	})

	t.Run("refund validates txid", func(t *testing.T) {
		require.NoError(t, p.RefundPixCharge(context.Background(), payment.RefundRequest{TxID: "ART123", AmountCents: 100}))
		err := p.RefundPixCharge(context.Background(), payment.RefundRequest{TxID: "  "})
		require.Error(t, err)
	})
}
