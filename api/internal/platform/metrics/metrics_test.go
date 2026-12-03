package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/platform/metrics"
)

func TestRegistry_ExposesHTTPBusinessDBAndRealtimeMetrics(t *testing.T) {
	reg := metrics.NewRegistry()

	reg.RegisterDBPool(func() metrics.DBPoolStats {
		return metrics.DBPoolStats{
			AcquiredConns: 2,
			IdleConns:     3,
			TotalConns:    5,
			MaxConns:      20,
			AcquireCount:  42,
		}
	})
	reg.RegisterRealtimeStats(
		func() int { return 4 },
		func() int64 { return 1 },
	)

	reg.IncHTTPInFlight()
	reg.ObserveHTTPRequest(http.MethodGet, "/api/v1/public/menu", http.StatusOK, 25*time.Millisecond)
	reg.ObserveHTTPRequest(http.MethodGet, "", http.StatusNotFound, 5*time.Millisecond)
	reg.DecHTTPInFlight()

	reg.IncOrderCreated("web")
	reg.IncOrderCreated("")
	reg.IncOrderStatusUpdated("confirmado")
	reg.IncReservationExpired()
	reg.IncStockLowAlert("material")
	reg.IncPixWebhook("ok")
	reg.IncPixWebhook("error")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	reg.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()

	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="/api/v1/public/menu",status_code="200"} 1`)
	assert.Contains(t, body, `artisan_http_requests_total{method="GET",route="unmatched",status_code="404"} 1`)
	assert.Contains(t, body, `artisan_http_request_duration_seconds_count{method="GET",route="/api/v1/public/menu"} 1`)
	assert.Contains(t, body, `artisan_http_in_flight_requests 0`)
	assert.Contains(t, body, `artisan_orders_created_total{origin="web"} 1`)
	assert.Contains(t, body, `artisan_orders_created_total{origin="unknown"} 1`)
	assert.Contains(t, body, `artisan_orders_status_updates_total{status="confirmado"} 1`)
	assert.Contains(t, body, `artisan_reservations_expired_total 1`)
	assert.Contains(t, body, `artisan_stock_low_alerts_total{target_type="material"} 1`)
	assert.Contains(t, body, `artisan_pix_webhooks_total{result="ok"} 1`)
	assert.Contains(t, body, `artisan_pix_webhooks_total{result="error"} 1`)
	assert.Contains(t, body, `artisan_db_pool_acquired_conns 2`)
	assert.Contains(t, body, `artisan_db_pool_idle_conns 3`)
	assert.Contains(t, body, `artisan_db_pool_total_conns 5`)
	assert.Contains(t, body, `artisan_db_pool_max_conns 20`)
	assert.Contains(t, body, `artisan_db_pool_acquire_count_total 42`)
	assert.Contains(t, body, `artisan_sse_active_subscribers 4`)
	assert.Contains(t, body, `artisan_sse_events_dropped_total 1`)
	assert.Contains(t, body, `go_goroutines`)
}

func TestRegistry_NilReceiverIsSafe(t *testing.T) {
	var reg *metrics.Registry
	assert.NotPanics(t, func() {
		reg.IncHTTPInFlight()
		reg.DecHTTPInFlight()
		reg.ObserveHTTPRequest(http.MethodGet, "/healthz", http.StatusOK, time.Millisecond)
		reg.IncOrderCreated("web")
		reg.IncOrderStatusUpdated("novo")
		reg.IncReservationExpired()
		reg.IncStockLowAlert("variant")
		reg.IncPixWebhook("ok")
		reg.RegisterDBPool(func() metrics.DBPoolStats { return metrics.DBPoolStats{} })
		reg.RegisterRealtimeStats(func() int { return 0 }, func() int64 { return 0 })
	})
}
