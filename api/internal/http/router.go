package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
	"github.com/joao-accioly/artisan-store/api/internal/platform/metrics"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/security"
)

// RouterDeps agrupa as dependências necessárias para montar o roteador HTTP.
type RouterDeps struct {
	DB                   handler.DBPinger
	JWTManager           *security.JWTManager
	UserStatusChecker    middleware.UserStatusChecker
	Auth                 handler.AuthUseCase
	Users                handler.UserUseCase
	Catalog              handler.CatalogUseCase
	Inventory            handler.InventoryUseCase
	Orders               handler.OrderUseCase
	Customers            handler.CustomerUseCase
	Deliveries           handler.DeliveryUseCase
	Payments             handler.PaymentUseCase
	Reports              handler.ReportUseCase
	Realtime             realtime.Subscriber
	SSEHeartbeatInterval time.Duration
	MaxUploadBytes       int64
	UploadHandler        http.Handler
	IsReady              func() bool
	Metrics              *metrics.Registry
}

// NewRouter monta o roteador principal chi com middlewares globais, tratamento de erros
// padronizado, autenticação/RBAC e handlers gerados a partir do contrato OpenAPI.
func NewRouter(cfg *config.Config, log *slog.Logger, deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.TrustedProxyRealIP(cfg.TrustedProxies))
	r.Use(middleware.SecurityHeaders(cfg.IsProduction()))
	r.Use(middleware.Logger(log))
	if deps.Metrics != nil {
		r.Use(middleware.Metrics(deps.Metrics))
	}
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.RateLimitForPaths(cfg.RateLimitRPM, log, isRateLimitedAPIRoute))
	r.Use(middleware.RateLimitForPaths(cfg.AuthRateLimitRPM, log, isAuthRateLimitedRoute))
	r.Use(middleware.RateLimitForPaths(cfg.PublicOrderRateLimitRPM, log, middleware.IsPublicOrderRateLimitedRoute))
	r.Use(middleware.BodyLimit(middleware.DefaultMaxBodyBytes, deps.MaxUploadBytes))
	r.Use(middleware.CaptureRawBodyForPaths(middleware.DefaultMaxBodyBytes, log, middleware.IsPixWebhookRoute))
	r.Use(middleware.AdminAuthPreCheck(deps.JWTManager, log))

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		response.Error(w, log, domain.NewNotFoundError("Rota não encontrada"))
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		response.Error(w, log, &domain.Error{
			Code:    domain.CodeMethodNotAllowed,
			Message: "Método HTTP não permitido para esta rota",
		})
	})

	if deps.UploadHandler != nil {
		r.Handle("/uploads/*", deps.UploadHandler)
	}

	if deps.Metrics != nil && cfg.MetricsEnabled {
		r.With(middleware.MetricsBearerAuth(cfg.MetricsAuthToken, log)).Get("/metrics", deps.Metrics.Handler().ServeHTTP)
	}

	var webhookMetrics handler.WebhookMetrics
	if deps.Metrics != nil {
		webhookMetrics = deps.Metrics
	}

	srv := handler.NewServer(handler.ServerDeps{
		DB:                   deps.DB,
		Auth:                 deps.Auth,
		Users:                deps.Users,
		Catalog:              deps.Catalog,
		Inventory:            deps.Inventory,
		Orders:               deps.Orders,
		Customers:            deps.Customers,
		Deliveries:           deps.Deliveries,
		Payments:             deps.Payments,
		Reports:              deps.Reports,
		Realtime:             deps.Realtime,
		SSEHeartbeatInterval: deps.SSEHeartbeatInterval,
		MaxUploadBytes:       deps.MaxUploadBytes,
		Log:                  log,
		IsReady:              deps.IsReady,
		Metrics:              webhookMetrics,
	})

	strictMiddlewares := []oapi.StrictMiddlewareFunc{
		middleware.NewStrictAuthMiddleware(
			deps.JWTManager,
			middleware.DefaultOperationPolicies(),
			middleware.WithUserStatusChecker(deps.UserStatusChecker),
			middleware.WithAuthLogger(log),
		),
	}

	strictHandler := oapi.NewStrictHandlerWithOptions(srv, strictMiddlewares, oapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			handleRequestBindError(w, r, log, err)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			response.Error(w, log, err)
		},
	})

	return oapi.HandlerWithOptions(strictHandler, oapi.ChiServerOptions{
		BaseRouter: r,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			handleRequestBindError(w, r, log, err)
		},
	})
}

func isRateLimitedAPIRoute(r *http.Request) bool {
	if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || r.URL.Path == "/metrics" {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/uploads/") {
		return false
	}
	return true
}

func isAuthRateLimitedRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	return r.URL.Path == "/api/v1/admin/auth/login" || r.URL.Path == "/api/v1/admin/auth/refresh"
}

func handleRequestBindError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		response.Error(w, log, domain.NewPayloadTooLargeError("Corpo da requisição excede o limite máximo permitido"))
		return
	}

	var reqHeaderErr *oapi.RequiredHeaderError
	if errors.As(err, &reqHeaderErr) && strings.EqualFold(reqHeaderErr.ParamName, "X-Webhook-Signature") {
		response.Error(w, log, domain.NewInvalidWebhookSignatureError("Cabeçalho X-Webhook-Signature ausente"))
		return
	}

	if log != nil {
		log.Warn("request binding error",
			slog.String("request_id", middleware.GetRequestID(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("error", err.Error()),
		)
	}

	if strings.Contains(err.Error(), "decode JSON body") {
		response.Error(w, log, domain.NewInvalidJSONError(err))
		return
	}

	response.Error(w, log, domain.NewValidationError("Parâmetros da requisição inválidos", nil))
}
