package middleware_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
)

func TestCaptureRawBodyForPaths(t *testing.T) {
	var logBuf bytes.Buffer
	log := logger.NewWithWriter(&logBuf, "development", "debug")

	t.Run("preserves exact raw wire bytes and headers on Pix webhook route while keeping r.Body readable", func(t *testing.T) {
		rawPayload := []byte(`{"txid":"ART123",  "status":"paid", "amount_cents": 1500}`)

		var gotRaw []byte
		var gotOK bool
		var gotHeaders http.Header
		var gotDecoded map[string]any

		h := middleware.CaptureRawBodyForPaths(1024, log, middleware.IsPixWebhookRoute)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotRaw, gotOK = middleware.GetRawBody(r.Context())
				gotHeaders, _ = middleware.GetRawHeaders(r.Context())
				bodyBytes, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.NoError(t, json.Unmarshal(bodyBytes, &gotDecoded))
				w.WriteHeader(http.StatusOK)
			}),
		)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", bytes.NewReader(rawPayload))
		req.Header.Set("X-Webhook-Signature", "sha256=abc123")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.True(t, gotOK)
		assert.Equal(t, rawPayload, gotRaw)
		assert.Equal(t, "sha256=abc123", gotHeaders.Get("X-Webhook-Signature"))
		assert.Equal(t, "ART123", gotDecoded["txid"])
	})

	t.Run("passes through non-target routes without reading or capturing raw body", func(t *testing.T) {
		var gotOK bool
		var gotStreamed string

		h := middleware.CaptureRawBodyForPaths(1024, log, middleware.IsPixWebhookRoute)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, gotOK = middleware.GetRawBody(r.Context())
				b, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				gotStreamed = string(b)
				w.WriteHeader(http.StatusOK)
			}),
		)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/orders", strings.NewReader(`{"hello":"world"}`))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.False(t, gotOK)
		assert.Equal(t, `{"hello":"world"}`, gotStreamed)
	})

	t.Run("returns 413 PAYLOAD_TOO_LARGE when webhook body exceeds limit", func(t *testing.T) {
		called := false
		h := middleware.CaptureRawBodyForPaths(32, log, middleware.IsPixWebhookRoute)(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			}),
		)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", strings.NewReader(strings.Repeat("a", 64)))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.False(t, called)
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		var errResp oapi.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
		assert.Equal(t, string(domain.CodePayloadTooLarge), errResp.Error.Code)
	})
}
