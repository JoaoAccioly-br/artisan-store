package payment_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

func TestNewPixHTTPProvider_Validation(t *testing.T) {
	base := payment.PixHTTPConfig{
		BaseURL:       "https://gw.example.com",
		APIKey:        "api-key",
		WebhookSecret: "wh-secret",
		PixKey:        "pix@doceria.com",
	}

	cases := []struct {
		name   string
		mutate func(*payment.PixHTTPConfig)
		errMsg string
	}{
		{name: "missing base url", mutate: func(c *payment.PixHTTPConfig) { c.BaseURL = " " }, errMsg: "base URL"},
		{name: "missing api key", mutate: func(c *payment.PixHTTPConfig) { c.APIKey = " " }, errMsg: "API key"},
		{name: "missing secret", mutate: func(c *payment.PixHTTPConfig) { c.WebhookSecret = "" }, errMsg: "webhook secret"},
		{name: "missing pix key", mutate: func(c *payment.PixHTTPConfig) { c.PixKey = "" }, errMsg: "pix key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.mutate(&cfg)
			_, err := payment.NewPixHTTPProvider(cfg)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.errMsg)
		})
	}
}

func TestPixHTTPProvider_HTTPInteractions(t *testing.T) {
	const (
		apiKey        = "gw-secret-key"
		webhookSecret = "wh-secret-123"
	)

	t.Run("CreatePixCharge sends auth header and parses gateway response", func(t *testing.T) {
		var gotAuth string
		var gotPath string
		var gotReq map[string]any

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization")
			gotPath = r.URL.Path
			body, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(body, &gotReq))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"txid":"GW_TX_001","external_ref":"ext_987","qr_code_payload":"000201GATEWAY"}`))
		}))
		defer srv.Close()

		prov, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srv.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			MerchantName:  "Doceria",
			MerchantCity:  "Sao Paulo",
			HTTPClient:    srv.Client(),
		})
		require.NoError(t, err)
		assert.Equal(t, domain.PaymentProviderNamePix, prov.Name())

		exp := time.Date(2026, 11, 29, 18, 0, 0, 0, time.UTC)
		charge, err := prov.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     uuid.New(),
			OrderNumber: 77,
			AmountCents: 4990,
			ExpiresAt:   exp,
			Description: "Pedido #77",
		})
		require.NoError(t, err)
		assert.Equal(t, "Bearer "+apiKey, gotAuth)
		assert.Equal(t, "/charges", gotPath)
		assert.Equal(t, float64(4990), gotReq["amount_cents"])
		assert.Equal(t, "GW_TX_001", charge.TxID)
		assert.Equal(t, "ext_987", charge.ExternalRef)
		assert.Equal(t, "000201GATEWAY", charge.QRCodePayload)
		assert.Equal(t, exp, charge.ExpiresAt)
	})

	t.Run("CreatePixCharge generates fallback EMV BR Code when gateway omits qr_code_payload", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"external_ref":"ext_only"}`))
		}))
		defer srv.Close()

		prov, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srv.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			HTTPClient:    srv.Client(),
		})
		require.NoError(t, err)

		orderID := uuid.New()
		charge, err := prov.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     orderID,
			AmountCents: 2500,
			ExpiresAt:   time.Now().UTC().Add(15 * time.Minute),
		})
		require.NoError(t, err)
		assert.Equal(t, payment.GenerateTxID(orderID), charge.TxID)
		assert.Contains(t, charge.QRCodePayload, "br.gov.bcb.pix")
		assert.Contains(t, charge.QRCodePayload, "25.00")
	})

	t.Run("maps 5xx and network timeout to SERVICE_UNAVAILABLE and 4xx to INTERNAL_ERROR", func(t *testing.T) {
		srv503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("upstream down"))
		}))
		defer srv503.Close()

		prov503, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srv503.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			HTTPClient:    srv503.Client(),
		})
		require.NoError(t, err)

		_, err = prov503.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     uuid.New(),
			AmountCents: 1000,
			ExpiresAt:   time.Now().UTC().Add(time.Minute),
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeServiceUnavailable, domErr.Code)

		srv400 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("bad request"))
		}))
		defer srv400.Close()

		prov400, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srv400.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			HTTPClient:    srv400.Client(),
		})
		require.NoError(t, err)

		_, err = prov400.CreatePixCharge(context.Background(), payment.CreatePixChargeRequest{
			OrderID:     uuid.New(),
			AmountCents: 1000,
			ExpiresAt:   time.Now().UTC().Add(time.Minute),
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)

		// Timeout via context cancelado
		srvSlow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer srvSlow.Close()

		provSlow, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srvSlow.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			HTTPClient:    srvSlow.Client(),
		})
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()
		_, err = provSlow.CreatePixCharge(ctx, payment.CreatePixChargeRequest{
			OrderID:     uuid.New(),
			AmountCents: 1000,
			ExpiresAt:   time.Now().UTC().Add(time.Minute),
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeServiceUnavailable, domErr.Code)
	})

	t.Run("RefundPixCharge posts to /charges/{txid}/refund and validates errors", func(t *testing.T) {
		var gotPath string
		var gotBody map[string]any

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			body, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(body, &gotBody))
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		prov, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       srv.URL,
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
			HTTPClient:    srv.Client(),
		})
		require.NoError(t, err)

		require.NoError(t, prov.RefundPixCharge(context.Background(), payment.RefundRequest{
			TxID:        "TX999",
			ExternalRef: "ext_999",
			AmountCents: 4200,
			Reason:      "Cancelado",
		}))
		assert.Equal(t, "/charges/TX999/refund", gotPath)
		assert.Equal(t, float64(4200), gotBody["amount_cents"])
		assert.Equal(t, "ext_999", gotBody["external_ref"])

		err = prov.RefundPixCharge(context.Background(), payment.RefundRequest{TxID: ""})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("VerifyWebhook and ParseWebhook delegate to HMAC and JSON parser", func(t *testing.T) {
		prov, err := payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       "https://gw.example.com",
			APIKey:        apiKey,
			WebhookSecret: webhookSecret,
			PixKey:        "pix@doceria.com",
		})
		require.NoError(t, err)

		raw := []byte(`{"txid":"TX1","status":"paid","amount_cents":1500}`)
		h := http.Header{}
		h.Set(payment.WebhookSignatureHeader, payment.SignWebhookBody(webhookSecret, raw))
		require.NoError(t, prov.VerifyWebhook(h, raw))

		ev, err := prov.ParseWebhook(raw)
		require.NoError(t, err)
		assert.Equal(t, "TX1", ev.TxID)
		assert.Equal(t, "paid", ev.Status)
	})
}
