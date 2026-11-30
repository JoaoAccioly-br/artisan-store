package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/httprate"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
)

// RateLimit aplica limitação de requisições por IP usando janela deslizante de 1 minuto.
func RateLimit(requestsPerMinute int, log *slog.Logger) func(http.Handler) http.Handler {
	return RateLimitForPaths(requestsPerMinute, log, nil)
}

// RateLimitForPaths aplica limitação de requisições por IP apenas às requisições que
// satisfazem o predicado match (ou todas, quando match é nil).
func RateLimitForPaths(
	requestsPerMinute int,
	log *slog.Logger,
	match func(*http.Request) bool,
) func(http.Handler) http.Handler {
	if requestsPerMinute <= 0 {
		return func(next http.Handler) http.Handler {
			return next
		}
	}

	limiter := httprate.LimitBy(
		requestsPerMinute,
		time.Minute,
		clientIPKey,
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			if log != nil {
				log.Warn("rate limit exceeded",
					slog.String("request_id", GetRequestID(r.Context())),
					slog.String("remote_ip", r.RemoteAddr),
					slog.String("path", r.URL.Path),
				)
			}
			response.Error(w, log, domain.NewRateLimitedError("Muitas requisições. Tente novamente em instantes."))
		}),
	)

	if match == nil {
		return limiter
	}

	return func(next http.Handler) http.Handler {
		limitedNext := limiter(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !match(r) {
				next.ServeHTTP(w, r)
				return
			}
			limitedNext.ServeHTTP(w, r)
		})
	}
}

// clientIPKey usa o IP extraído de r.RemoteAddr e canonicalizado para evitar spoofing de cabeçalhos
// (TrustedProxyRealIP atualiza r.RemoteAddr somente quando o peer pertence a TRUSTED_PROXIES).
func clientIPKey(r *http.Request) (string, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(ip), nil
}

// IsPublicOrderRateLimitedRoute identifica requisições públicas de criação ou cancelamento de pedido
// sujeitas ao limite estrito de requisições por IP.
func IsPublicOrderRateLimitedRoute(r *http.Request) bool {
	if r == nil || r.Method != http.MethodPost {
		return false
	}
	if r.URL.Path == "/api/v1/public/orders" {
		return true
	}
	return strings.HasPrefix(r.URL.Path, "/api/v1/public/orders/") && strings.HasSuffix(r.URL.Path, "/cancel")
}
