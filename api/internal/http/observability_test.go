package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/metrics"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type observabilityPinger struct {
	err error
}

func (p observabilityPinger) Ping(context.Context) error {
	return p.err
}

func testObservabilityConfig(metricsEnabled bool, metricsToken string) *config.Config {
	return &config.Config{
		AppEnv:                  "test",
		AllowedOrigins:          []string{"http://localhost:3000"},
		RateLimitRPM:            2,
		AuthRateLimitRPM:        10,
		PublicOrderRateLimitRPM: 10,
		MetricsEnabled:          metricsEnabled,
		MetricsAuthToken:        metricsToken,
	}
}

func TestRouter_Readyz_HealthyDrainingAndDBDown(t *testing.T) {
	var ready atomic.Bool
	ready.Store(true)

	log := logger.New("test", "error")
	r := apphttp.NewRouter(testObservabilityConfig(true, ""), log, apphttp.RouterDeps{
		DB:      observabilityPinger{},
		IsReady: ready.Load,
	})

	t.Run("returns 200 when ready and DB healthy", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.Equal(t, http.StatusOK, rec.Code)

		var body map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "ok", body["status"])
		assert.Equal(t, "up", body["database"])
	})

	t.Run("returns 503 with draining detail when shutdown starts while /healthz stays 200", func(t *testing.T) {
		ready.Store(false)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.Equal(t, http.StatusServiceUnavailable, rec.Code)

		var body map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		errObj, ok := body["error"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, string(domain.CodeServiceUnavailable), errObj["code"])
		details, ok := errObj["details"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, true, details["draining"])

		recHealth := httptest.NewRecorder()
		r.ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		require.Equal(t, http.StatusOK, recHealth.Code)
	})

	t.Run("returns 503 when database is nil", func(t *testing.T) {
		rNilDB := apphttp.NewRouter(testObservabilityConfig(true, ""), log, apphttp.RouterDeps{
			DB: nil,
		})
		rec := httptest.NewRecorder()
		rNilDB.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.Equal(t, http.StatusServiceUnavailable, rec.Code)

		var body map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		errObj, ok := body["error"].(map[string]any)
		require.True(t, ok)
		details, ok := errObj["details"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "down", details["database"])
	})

	t.Run("returns 503 when database ping fails", func(t *testing.T) {
		rDown := apphttp.NewRouter(testObservabilityConfig(true, ""), log, apphttp.RouterDeps{
			DB: observabilityPinger{err: errors.New("connection refused")},
		})
		rec := httptest.NewRecorder()
		rDown.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	})
}

func TestRouter_MetricsEndpoint_AuthDisableAndRateLimitExemption(t *testing.T) {
	log := logger.New("test", "error")

	t.Run("protected by bearer token and exempt from API rate limit", func(t *testing.T) {
		reg := metrics.NewRegistry()
		r := apphttp.NewRouter(testObservabilityConfig(true, "scrape-token-123"), log, apphttp.RouterDeps{
			DB:      observabilityPinger{},
			Metrics: reg,
		})

		// Sem token -> 401
		recUnauth := httptest.NewRecorder()
		r.ServeHTTP(recUnauth, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		require.Equal(t, http.StatusUnauthorized, recUnauth.Code)

		// Mais requisições que RateLimitRPM (2) em /readyz e /metrics devem todas passar com 200
		for range 5 {
			recReady := httptest.NewRecorder()
			r.ServeHTTP(recReady, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			require.Equal(t, http.StatusOK, recReady.Code)

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			req.Header.Set("Authorization", "Bearer scrape-token-123")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), `artisan_http_requests_total{method="GET",route="/readyz",status_code="200"}`)
		}
	})

	t.Run("returns 404 when METRICS_ENABLED=false", func(t *testing.T) {
		reg := metrics.NewRegistry()
		r := apphttp.NewRouter(testObservabilityConfig(false, ""), log, apphttp.RouterDeps{
			DB:      observabilityPinger{},
			Metrics: reg,
		})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestOrderEventBridge_RecordsDomainMetrics(t *testing.T) {
	reg := metrics.NewRegistry()
	broker := realtime.NewInMemoryBroker()
	defer func() { _ = broker.Close() }()

	bridge := apphttp.NewOrderEventBridge(broker, nil, reg)
	ctx := context.Background()

	bridge.PublishOrderCreated(ctx, service.OrderCreatedEvent{
		OrderID: uuid.New(),
		Origin:  domain.OrderOriginWeb,
	})
	bridge.PublishOrderUpdated(ctx, service.OrderUpdatedEvent{
		OrderID: uuid.New(),
		Status:  domain.OrderStatusConfirmed,
	})
	bridge.PublishOrderExpired(ctx, service.OrderExpiredEvent{
		OrderID: uuid.New(),
	})
	bridge.PublishStockLow(ctx, service.StockLowEvent{
		Alerts: []domain.StockAlert{
			{TargetType: domain.StockTargetMaterial},
			{TargetType: domain.StockTargetProductVariant},
		},
	})

	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()

	assert.Contains(t, body, `artisan_orders_created_total{origin="web"} 1`)
	assert.Contains(t, body, `artisan_orders_status_updates_total{status="confirmado"} 1`)
	assert.Contains(t, body, `artisan_reservations_expired_total 1`)
	assert.Contains(t, body, `artisan_stock_low_alerts_total{target_type="material"} 1`)
	assert.Contains(t, body, `artisan_stock_low_alerts_total{target_type="product_variant"} 1`)
}

type syncSSERecorder struct {
	mu          sync.Mutex
	header      http.Header
	body        bytes.Buffer
	statusCode  int
	flushed     int
	deadlineSet bool
	lastDead    time.Time
	flushCh     chan struct{}
}

func newSyncSSERecorder() *syncSSERecorder {
	return &syncSSERecorder{
		header:  make(http.Header),
		flushCh: make(chan struct{}, 16),
	}
}

func (r *syncSSERecorder) Header() http.Header {
	return r.header
}

func (r *syncSSERecorder) WriteHeader(code int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.statusCode == 0 {
		r.statusCode = code
	}
}

func (r *syncSSERecorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.statusCode == 0 {
		r.statusCode = http.StatusOK
	}
	return r.body.Write(p)
}

func (r *syncSSERecorder) Flush() {
	r.mu.Lock()
	r.flushed++
	r.mu.Unlock()
	select {
	case r.flushCh <- struct{}{}:
	default:
	}
}

func (r *syncSSERecorder) SetWriteDeadline(t time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deadlineSet = true
	r.lastDead = t
	return nil
}

func (r *syncSSERecorder) snapshot() (status int, body string, flushed int, deadlineSet bool, lastDead time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.statusCode, r.body.String(), r.flushed, r.deadlineSet, r.lastDead
}

func TestRouter_SSE_PreservesFlusherAndWriteDeadlineThroughFullChain(t *testing.T) {
	log := logger.New("test", "error")
	reg := metrics.NewRegistry()
	broker := realtime.NewInMemoryBroker()
	defer func() { _ = broker.Close() }()

	jwtMgr, err := security.NewJWTManager("test-secret-with-at-least-32-characters-0001", 15*time.Minute)
	require.NoError(t, err)
	accessToken, _, err := jwtMgr.GenerateAccessToken(domain.User{
		ID:     uuid.New(),
		Email:  "admin@doceria.test",
		Role:   domain.RoleAdmin,
		Active: true,
	})
	require.NoError(t, err)

	r := apphttp.NewRouter(testObservabilityConfig(true, ""), log, apphttp.RouterDeps{
		DB:                   observabilityPinger{},
		JWTManager:           jwtMgr,
		Realtime:             broker,
		SSEHeartbeatInterval: 5 * time.Second,
		Metrics:              reg,
	})

	reqCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders/stream", nil).WithContext(reqCtx)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	rec := newSyncSSERecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.ServeHTTP(rec, req)
	}()

	// Aguarda o flush inicial (retry + keepalive) provando que Flusher atravessou toda a cadeia.
	select {
	case <-rec.flushCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for initial SSE flush through full router chain")
	}

	bridge := apphttp.NewOrderEventBridge(broker, log, reg)
	bridge.PublishOrderCreated(context.Background(), service.OrderCreatedEvent{
		OrderID: uuid.New(),
		Origin:  domain.OrderOriginWeb,
	})

	// Aguarda o evento ser gravado e flushed no stream SSE.
	require.Eventually(t, func() bool {
		_, body, _, _, _ := rec.snapshot()
		return strings.Contains(body, "event: order.created")
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for SSE handler to exit after context cancellation")
	}

	status, body, flushed, deadlineSet, lastDead := rec.snapshot()
	assert.Equal(t, http.StatusOK, status)
	assert.True(t, deadlineSet, "SetWriteDeadline must unwrap through Logger + Metrics middleware")
	assert.True(t, lastDead.IsZero(), "SSE must clear write deadline with zero time")
	assert.GreaterOrEqual(t, flushed, 2)
	assert.Contains(t, body, "event: order.created")

	mRec := httptest.NewRecorder()
	r.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	require.Equal(t, http.StatusOK, mRec.Code)
	metricsBody := mRec.Body.String()
	assert.Contains(t, metricsBody, `artisan_http_requests_total{method="GET",route="/api/v1/admin/orders/stream",status_code="200"} 1`)
	assert.Contains(t, metricsBody, `artisan_http_in_flight_requests 1`) // apenas o próprio scrape /metrics em voo
}

type stubObservabilityPayments struct {
	err error
}

func (s stubObservabilityPayments) ListOrderPayments(context.Context, uuid.UUID) ([]domain.Payment, error) {
	return nil, nil
}

func (s stubObservabilityPayments) HandlePixWebhook(context.Context, http.Header, []byte) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	return "confirmed", nil
}

func TestRouter_Metrics_HighCardinalityProtectionAndPixWebhookCounters(t *testing.T) {
	log := logger.New("test", "error")
	reg := metrics.NewRegistry()
	cfg := testObservabilityConfig(true, "")
	cfg.RateLimitRPM = 100

	r := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
		DB:       observabilityPinger{},
		Payments: stubObservabilityPayments{},
		Metrics:  reg,
	})

	// 404 com caminho arbitrário nunca deve vazar nos labels Prometheus.
	rec404 := httptest.NewRecorder()
	r.ServeHTTP(rec404, httptest.NewRequest(http.MethodGet, "/scanner-probe-987654321/wp-login.php", nil))
	require.Equal(t, http.StatusNotFound, rec404.Code)

	// 405 em rota existente
	rec405 := httptest.NewRecorder()
	r.ServeHTTP(rec405, httptest.NewRequest(http.MethodPost, "/readyz", nil))
	require.Equal(t, http.StatusMethodNotAllowed, rec405.Code)

	// Webhook Pix ok
	reqOK := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", strings.NewReader(`{"txid":"TX1","status":"paid","amount_cents":1500}`))
	reqOK.Header.Set("Content-Type", "application/json")
	reqOK.Header.Set("X-Webhook-Signature", "sha256=valid")
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	require.Equal(t, http.StatusOK, recOK.Code)

	// Webhook Pix error
	rErr := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
		DB:       observabilityPinger{},
		Payments: stubObservabilityPayments{err: domain.NewInvalidWebhookSignatureError("Assinatura inválida")},
		Metrics:  reg,
	})
	reqErr := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", strings.NewReader(`{"txid":"TX1","status":"paid","amount_cents":1500}`))
	reqErr.Header.Set("Content-Type", "application/json")
	reqErr.Header.Set("X-Webhook-Signature", "sha256=bad")
	recErr := httptest.NewRecorder()
	rErr.ServeHTTP(recErr, reqErr)
	require.Equal(t, http.StatusUnauthorized, recErr.Code)

	mRec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := mRec.Body.String()

	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="unmatched",status_code="404"} 1`)
	assert.NotContains(t, body, "scanner-probe-987654321")
	assert.NotContains(t, body, "wp-login.php")
	assert.Contains(t, body, `artisan_pix_webhooks_total{result="ok"} 1`)
	assert.Contains(t, body, `artisan_pix_webhooks_total{result="error"} 1`)
	assert.Contains(t, body, `artisan_http_in_flight_requests 0`)
}
