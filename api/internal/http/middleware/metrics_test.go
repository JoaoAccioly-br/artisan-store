package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/metrics"
)

func TestMetricsMiddleware_UsesChiRoutePatternAndUnmatchedFallback(t *testing.T) {
	reg := metrics.NewRegistry()

	r := chi.NewRouter()
	r.Use(middleware.Metrics(reg))
	r.Get("/api/v1/public/products/{slug}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/public/products/bolo-chocolate", nil)
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	require.Equal(t, http.StatusOK, rec1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/rota-inexistente-aleatoria-12345", nil)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	require.Equal(t, http.StatusNotFound, rec2.Code)

	mRec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := mRec.Body.String()

	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="/api/v1/public/products/{slug}",status_code="200"} 1`)
	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="unmatched",status_code="404"} 1`)
	assert.NotContains(t, body, "bolo-chocolate")
	assert.NotContains(t, body, "rota-inexistente-aleatoria-12345")
	assert.Contains(t, body, `artisan_http_in_flight_requests 0`)
}

func TestMetricsMiddleware_PreservesSSEFlusherAndWriteDeadline(t *testing.T) {
	reg := metrics.NewRegistry()

	var flushErr error
	var deadlineErr error
	sseHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rc := http.NewResponseController(w)
		deadlineErr = rc.SetWriteDeadline(time.Time{})
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("event: ping\n\n"))
		flushErr = rc.Flush()
	})

	chain := middleware.Metrics(reg)(sseHandler)
	rec := &sseDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders/stream", nil)
	chain.ServeHTTP(rec, req)

	require.NoError(t, deadlineErr)
	require.NoError(t, flushErr)
	assert.True(t, rec.deadlineSet)
	assert.True(t, rec.Flushed)
	assert.Equal(t, "event: ping\n\n", rec.Body.String())
}

func TestMetricsMiddleware_Records500OnRecoveredPanicAndDecrementsInFlight(t *testing.T) {
	reg := metrics.NewRegistry()
	var logBuf bytes.Buffer
	log := logger.NewWithWriter(&logBuf, "test", "error")

	r := chi.NewRouter()
	r.Use(middleware.Logger(log))
	r.Use(middleware.Metrics(reg))
	r.Use(middleware.Recoverer(log))
	r.Get("/api/v1/public/products/{slug}", func(http.ResponseWriter, *http.Request) {
		panic("unexpected boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/products/bolo-que-falha-999", nil)
	rec := httptest.NewRecorder()
	require.NotPanics(t, func() {
		r.ServeHTTP(rec, req)
	})
	require.Equal(t, http.StatusInternalServerError, rec.Code)

	mRec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := mRec.Body.String()

	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="/api/v1/public/products/{slug}",status_code="500"} 1`)
	assert.NotContains(t, body, "bolo-que-falha-999")
	assert.Contains(t, body, `artisan_http_in_flight_requests 0`)
}

func TestMetricsBearerAuth(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("metrics-ok"))
	})

	t.Run("empty or whitespace-only token allows direct access", func(t *testing.T) {
		for _, expected := range []string{"", "   \t  "} {
			h := middleware.MetricsBearerAuth(expected, nil)(okHandler)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "metrics-ok", rec.Body.String())
		}
	})

	t.Run("configured token enforces constant-time bearer auth edge cases", func(t *testing.T) {
		h := middleware.MetricsBearerAuth("  super-secret-scrape-token  ", nil)(okHandler)

		rejectedHeaders := []struct {
			name   string
			header string
		}{
			{name: "missing header", header: ""},
			{name: "whitespace only header", header: "   "},
			{name: "prefix without token", header: "Bearer"},
			{name: "prefix with whitespace only token", header: "Bearer    "},
			{name: "wrong scheme Basic", header: "Basic super-secret-scrape-token"},
			{name: "wrong scheme Token", header: "Token super-secret-scrape-token"},
			{name: "leading space before scheme", header: " Bearer super-secret-scrape-token"},
			{name: "wrong token", header: "Bearer wrong-token"},
			{name: "token with extra suffix", header: "Bearer super-secret-scrape-token extra"},
			{name: "prefix of valid token", header: "Bearer super-secret"},
		}

		for _, tc := range rejectedHeaders {
			t.Run("rejects "+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
				if tc.header != "" {
					req.Header.Set("Authorization", tc.header)
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				assert.Equal(t, http.StatusUnauthorized, rec.Code)
			})
		}

		acceptedHeaders := []struct {
			name   string
			header string
		}{
			{name: "exact Bearer token", header: "Bearer super-secret-scrape-token"},
			{name: "case-insensitive bearer scheme", header: "bearer super-secret-scrape-token"},
			{name: "extra whitespace around valid token", header: "Bearer   super-secret-scrape-token  "},
		}

		for _, tc := range acceptedHeaders {
			t.Run("accepts "+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
				req.Header.Set("Authorization", tc.header)
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				assert.Equal(t, http.StatusOK, rec.Code)
				assert.Equal(t, "metrics-ok", rec.Body.String())
			})
		}
	})
}
