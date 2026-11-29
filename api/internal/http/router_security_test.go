package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/security"
)

func TestRouter_SecurityHardening(t *testing.T) {
	var logBuf bytes.Buffer
	log := logger.NewWithWriter(&logBuf, "production", "debug")

	jwtManager, err := security.NewJWTManager("test-secret-key-with-at-least-32-characters-ok", 15*time.Minute)
	require.NoError(t, err)

	adminID := uuid.New()
	adminToken, _, err := jwtManager.GenerateAccessToken(domain.User{
		ID:    adminID,
		Email: "admin@doceria.com",
		Role:  domain.RoleAdmin,
	})
	require.NoError(t, err)

	t.Run("sets security headers, HSTS in production and Cache-Control no-store on admin routes", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:         "production",
			AllowedOrigins: []string{"https://doceria.com"},
			RateLimitRPM:   100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
		assert.Equal(t, "no-referrer", rec.Header().Get("Referrer-Policy"))
		assert.NotEmpty(t, rec.Header().Get("Permissions-Policy"))
		assert.Contains(t, rec.Header().Get("Strict-Transport-Security"), "max-age=31536000")
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	})

	t.Run("blocks unauthenticated admin request before malformed JSON body decoding", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader("{malformed json"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		var body oapi.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, string(domain.CodeUnauthorized), body.Error.Code)
	})

	t.Run("returns 413 PAYLOAD_TOO_LARGE when JSON body exceeds 1 MiB limit", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		oversized := `{"email":"a@b.com","password":"` + strings.Repeat("x", (1<<20)+512) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/login", strings.NewReader(oversized))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		var body oapi.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, string(domain.CodePayloadTooLarge), body.Error.Code)
	})

	t.Run("immediately rejects deactivated user and enforces live role downgrade via UserStatusChecker", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}

		// Usuário desativado mesmo com JWT válido -> 401
		routerInactive := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
			JWTManager: jwtManager,
			UserStatusChecker: func(_ context.Context, _ uuid.UUID) (domain.Role, bool, error) {
				return domain.RoleAdmin, false, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		rec := httptest.NewRecorder()
		routerInactive.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)

		// Usuário rebaixado de admin para cozinha -> 403 em rota admin-only
		routerDemoted := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
			JWTManager: jwtManager,
			UserStatusChecker: func(_ context.Context, _ uuid.UUID) (domain.Role, bool, error) {
				return domain.RoleCozinha, true, nil
			},
		})

		req2 := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
		req2.Header.Set("Authorization", "Bearer "+adminToken)
		rec2 := httptest.NewRecorder()
		routerDemoted.ServeHTTP(rec2, req2)
		assert.Equal(t, http.StatusForbidden, rec2.Code)
	})

	t.Run("applies stricter AuthRateLimitRPM on login endpoint", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:           "development",
			RateLimitRPM:     100,
			AuthRateLimitRPM: 2,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/login", strings.NewReader("{bad"))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = "198.51.100.25:44321"
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		}

		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/login", strings.NewReader("{bad"))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.25:44321"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	})

	t.Run("sanitizes invalid X-Request-Id header", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/nao-existe", nil)
		req.Header.Set(middleware.RequestIDHeader, "bad id with spaces; <script>")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		gotID := rec.Header().Get(middleware.RequestIDHeader)
		assert.NotEmpty(t, gotID)
		assert.NotContains(t, gotID, "<script>")
		assert.NotContains(t, gotID, " ")
	})

	t.Run("TrustedProxyRealIP ignores spoofed XFF from untrusted peers and trusts configured CIDR", func(t *testing.T) {
		var seenRemoteAddr string
		h := middleware.TrustedProxyRealIP([]string{"10.0.0.0/8"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seenRemoteAddr = r.RemoteAddr
			w.WriteHeader(http.StatusOK)
		}))

		// Peer não confiável tentando forjar X-Forwarded-For -> ignorado
		req1 := httptest.NewRequest(http.MethodGet, "/", nil)
		req1.RemoteAddr = "203.0.113.50:9999"
		req1.Header.Set("X-Forwarded-For", "1.2.3.4")
		h.ServeHTTP(httptest.NewRecorder(), req1)
		assert.Equal(t, "203.0.113.50:9999", seenRemoteAddr)

		// Peer confiável com múltiplos proxies -> pega o primeiro hop não confiável da direita para a esquerda
		req2 := httptest.NewRequest(http.MethodGet, "/", nil)
		req2.RemoteAddr = "10.0.1.5:8080"
		req2.Header.Set("X-Forwarded-For", "9.9.9.9, 198.51.100.77, 10.0.0.2")
		h.ServeHTTP(httptest.NewRecorder(), req2)
		assert.Equal(t, "198.51.100.77", seenRemoteAddr)
	})

	t.Run("applies stricter PublicOrderRateLimitRPM on POST /api/v1/public/orders", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:                  "development",
			RateLimitRPM:            100,
			PublicOrderRateLimitRPM: 2,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/public/orders", strings.NewReader("{bad"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "idem-rate-limit-12345")
			req.RemoteAddr = "198.51.100.88:44321"
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		}

		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/orders", strings.NewReader("{bad"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "idem-rate-limit-12345")
		req.RemoteAddr = "198.51.100.88:44321"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	})

	t.Run("enforces RBAC on Phase 5 order endpoints via full router", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		cozinhaToken, _, tokErr := jwtManager.GenerateAccessToken(domain.User{
			ID:    uuid.New(),
			Email: "cozinha@doceria.com",
			Role:  domain.RoleCozinha,
		})
		require.NoError(t, tokErr)

		entregadorToken, _, tokErr := jwtManager.GenerateAccessToken(domain.User{
			ID:    uuid.New(),
			Email: "entregador@doceria.com",
			Role:  domain.RoleEntregador,
		})
		require.NoError(t, tokErr)

		// Unauthenticated admin orders stream -> 401
		reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders/stream", nil)
		recUnauth := httptest.NewRecorder()
		router.ServeHTTP(recUnauth, reqUnauth)
		assert.Equal(t, http.StatusUnauthorized, recUnauth.Code)

		// Cozinha cannot create or cancel admin orders -> 403
		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{method: http.MethodPost, path: "/api/v1/admin/orders", body: `{"origin":"balcao","type":"retirada","customer_name":"A","payment_method":"pagamento_retirada","items":[{"product_variant_id":"` + uuid.NewString() + `","quantity":1}]}`},
			{method: http.MethodPost, path: "/api/v1/admin/orders/" + uuid.NewString() + "/cancel", body: `{}`},
		} {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+cozinhaToken)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusForbidden, rec.Code)
		}

		// Entregador cannot transition an order to confirmado -> 403
		reqStatus := httptest.NewRequest(
			http.MethodPatch,
			"/api/v1/admin/orders/"+uuid.NewString()+"/status",
			strings.NewReader(`{"status":"confirmado"}`),
		)
		reqStatus.Header.Set("Authorization", "Bearer "+entregadorToken)
		reqStatus.Header.Set("Content-Type", "application/json")
		recStatus := httptest.NewRecorder()
		router.ServeHTTP(recStatus, reqStatus)
		assert.Equal(t, http.StatusForbidden, recStatus.Code)
	})

	t.Run("enforces RBAC on Phase 6 endpoints and rejects missing webhook signature with 401", func(t *testing.T) {
		cfg := &config.Config{
			AppEnv:       "development",
			RateLimitRPM: 100,
		}
		router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{JWTManager: jwtManager})

		atendenteToken, _, tokErr := jwtManager.GenerateAccessToken(domain.User{
			ID:    uuid.New(),
			Email: "atendente@doceria.com",
			Role:  domain.RoleAtendente,
		})
		require.NoError(t, tokErr)

		cozinhaToken, _, tokErr := jwtManager.GenerateAccessToken(domain.User{
			ID:    uuid.New(),
			Email: "cozinha@doceria.com",
			Role:  domain.RoleCozinha,
		})
		require.NoError(t, tokErr)

		entregadorToken, _, tokErr := jwtManager.GenerateAccessToken(domain.User{
			ID:    uuid.New(),
			Email: "entregador@doceria.com",
			Role:  domain.RoleEntregador,
		})
		require.NoError(t, tokErr)

		// Missing X-Webhook-Signature -> 401 INVALID_WEBHOOK_SIGNATURE
		whReq := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", strings.NewReader(`{"txid":"ART1","status":"paid","amount_cents":100}`))
		whReq.Header.Set("Content-Type", "application/json")
		whRec := httptest.NewRecorder()
		router.ServeHTTP(whRec, whReq)
		assert.Equal(t, http.StatusUnauthorized, whRec.Code)
		var whErr oapi.ErrorResponse
		require.NoError(t, json.Unmarshal(whRec.Body.Bytes(), &whErr))
		require.NotNil(t, whErr.Error.Details)
		assert.Equal(t, "INVALID_WEBHOOK_SIGNATURE", (*whErr.Error.Details)["reason"])

		forbiddenCases := []struct {
			name   string
			token  string
			method string
			path   string
			body   string
		}{
			{name: "atendente cannot create delivery zone", token: atendenteToken, method: http.MethodPost, path: "/api/v1/admin/delivery-zones", body: `{"neighborhood":"Centro","fee_cents":500,"estimated_minutes":30}`},
			{name: "atendente cannot anonymize customer", token: atendenteToken, method: http.MethodPost, path: "/api/v1/admin/customers/" + uuid.NewString() + "/anonymize", body: `{}`},
			{name: "atendente cannot access sales report", token: atendenteToken, method: http.MethodGet, path: "/api/v1/admin/reports/sales"},
			{name: "atendente cannot access stock report", token: atendenteToken, method: http.MethodGet, path: "/api/v1/admin/reports/stock"},
			{name: "cozinha cannot access deliveries", token: cozinhaToken, method: http.MethodGet, path: "/api/v1/admin/deliveries"},
			{name: "cozinha cannot access customers", token: cozinhaToken, method: http.MethodGet, path: "/api/v1/admin/customers"},
			{name: "cozinha cannot access margins report", token: cozinhaToken, method: http.MethodGet, path: "/api/v1/admin/reports/margins"},
			{name: "entregador cannot assign driver", token: entregadorToken, method: http.MethodPost, path: "/api/v1/admin/deliveries/" + uuid.NewString() + "/assign", body: `{"driver_id":"` + uuid.NewString() + `"}`},
			{name: "entregador cannot access order payments", token: entregadorToken, method: http.MethodGet, path: "/api/v1/admin/orders/" + uuid.NewString() + "/payments"},
		}

		for _, tc := range forbiddenCases {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Authorization", "Bearer "+tc.token)
				if tc.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				assert.Equal(t, http.StatusForbidden, rec.Code)
			})
		}
	})
}
