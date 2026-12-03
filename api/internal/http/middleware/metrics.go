package middleware

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
)

// HTTPRequestMetrics define o contrato mínimo consumido pelo middleware de instrumentação HTTP.
type HTTPRequestMetrics interface {
	IncHTTPInFlight()
	DecHTTPInFlight()
	ObserveHTTPRequest(method, route string, statusCode int, duration time.Duration)
}

// Metrics instrumenta todas as requisições HTTP (contagem, latência e in-flight) usando o
// padrão de rota do chi para evitar explosão de cardinalidade de labels no Prometheus.
func Metrics(recorder HTTPRequestMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if recorder == nil {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder.IncHTTPInFlight()
			defer recorder.DecHTTPInFlight()

			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}

			route := "unmatched"
			if rctx := chi.RouteContext(r.Context()); rctx != nil {
				if pattern := strings.TrimSpace(rctx.RoutePattern()); pattern != "" {
					route = pattern
				}
			}

			recorder.ObserveHTTPRequest(r.Method, route, status, time.Since(start))
		})
	}
}

// MetricsBearerAuth protege o endpoint /metrics com token Bearer comparado em tempo constante
// quando expectedToken está configurado. Com expectedToken vazio, permite acesso direto
// (uso típico atrás do Caddy em rede Docker interna).
func MetricsBearerAuth(expectedToken string, log *slog.Logger) func(http.Handler) http.Handler {
	token := strings.TrimSpace(expectedToken)
	return func(next http.Handler) http.Handler {
		if token == "" {
			return next
		}

		expectedBytes := []byte(token)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			provided, err := extractBearerToken(r.Header.Get("Authorization"))
			if err != nil {
				response.Error(w, log, domain.NewUnauthorizedError("Token de métricas ausente ou inválido"))
				return
			}

			if subtle.ConstantTimeCompare([]byte(provided), expectedBytes) != 1 {
				response.Error(w, log, domain.NewUnauthorizedError("Token de métricas inválido"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
