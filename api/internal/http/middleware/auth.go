package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
	"github.com/joao-accioly/artisan-store/api/internal/security"
)

type contextKey string

const authUserContextKey contextKey = "authenticated_user"

// AuthenticatedUser representa a identidade autenticada extraída do JWT no contexto da requisição.
type AuthenticatedUser struct {
	ID    uuid.UUID
	Email string
	Role  domain.Role
}

// OperationPolicy define se uma operação OpenAPI é pública ou quais papéis têm acesso.
type OperationPolicy struct {
	Public       bool
	AllowedRoles []domain.Role
}

// UserStatusChecker consulta o estado atual (papel e se ativo) de um usuário autenticado.
// Quando configurado, revoga imediatamente o acesso de usuários desativados ou rebaixados
// mesmo antes da expiração do access token JWT.
type UserStatusChecker func(ctx context.Context, userID uuid.UUID) (role domain.Role, active bool, err error)

type authMiddlewareConfig struct {
	userStatusChecker UserStatusChecker
	log               *slog.Logger
}

// AuthOption configura comportamentos opcionais de NewStrictAuthMiddleware.
type AuthOption func(*authMiddlewareConfig)

// WithUserStatusChecker configura a verificação em tempo real de status e papel do usuário.
func WithUserStatusChecker(fn UserStatusChecker) AuthOption {
	return func(cfg *authMiddlewareConfig) {
		cfg.userStatusChecker = fn
	}
}

// WithAuthLogger configura o logger estruturado usado para registrar negações de autorização.
func WithAuthLogger(log *slog.Logger) AuthOption {
	return func(cfg *authMiddlewareConfig) {
		cfg.log = log
	}
}

// DefaultOperationPolicies mapeia explicitamente a política de acesso por operationID do OpenAPI.
// Operações não cadastradas falham fechadas (negam acesso por padrão).
func DefaultOperationPolicies() map[string]OperationPolicy {
	adminOnly := []domain.Role{domain.RoleAdmin}
	adminAndKitchen := []domain.Role{domain.RoleAdmin, domain.RoleCozinha}
	adminAndAttendant := []domain.Role{domain.RoleAdmin, domain.RoleAtendente}
	adminAttendantDriver := []domain.Role{domain.RoleAdmin, domain.RoleAtendente, domain.RoleEntregador}

	return map[string]OperationPolicy{
		// System & Public
		"getHealthz":          {Public: true},
		"getReadyz":           {Public: true},
		"publicGetStore":      {Public: true},
		"publicGetMenu":       {Public: true},
		"publicGetProduct":    {Public: true},
		"publicCreateOrder":   {Public: true},
		"publicGetOrder":      {Public: true},
		"publicCancelOrder":   {Public: true},
		"publicQuoteDelivery": {Public: true},
		"publicPixWebhook":    {Public: true},

		// Auth
		"adminLogin":        {Public: true},
		"adminRefreshToken": {Public: true},
		"adminLogout":       {AllowedRoles: domain.AllRoles},
		"adminGetMe":        {AllowedRoles: domain.AllRoles},

		// Users
		"adminListUsers":  {AllowedRoles: adminOnly},
		"adminCreateUser": {AllowedRoles: adminOnly},
		"adminGetUser":    {AllowedRoles: adminOnly},
		"adminUpdateUser": {AllowedRoles: adminOnly},

		// Settings
		"adminGetSettings":    {AllowedRoles: domain.AllRoles},
		"adminUpdateSettings": {AllowedRoles: adminOnly},

		// Catalog
		"adminListCategories":       {AllowedRoles: domain.AllRoles},
		"adminGetCategory":          {AllowedRoles: domain.AllRoles},
		"adminCreateCategory":       {AllowedRoles: adminOnly},
		"adminUpdateCategory":       {AllowedRoles: adminOnly},
		"adminDeleteCategory":       {AllowedRoles: adminOnly},
		"adminListProducts":         {AllowedRoles: domain.AllRoles},
		"adminGetProduct":           {AllowedRoles: domain.AllRoles},
		"adminCreateProduct":        {AllowedRoles: adminOnly},
		"adminUpdateProduct":        {AllowedRoles: adminOnly},
		"adminDeleteProduct":        {AllowedRoles: adminOnly},
		"adminUploadProductImage":   {AllowedRoles: adminOnly},
		"adminCreateProductVariant": {AllowedRoles: adminOnly},
		"adminUpdateProductVariant": {AllowedRoles: adminOnly},
		"adminDeleteProductVariant": {AllowedRoles: adminOnly},

		// Suppliers (cadastro e compras)
		"adminListSuppliers":  {AllowedRoles: adminOnly},
		"adminGetSupplier":    {AllowedRoles: adminOnly},
		"adminCreateSupplier": {AllowedRoles: adminOnly},
		"adminUpdateSupplier": {AllowedRoles: adminOnly},
		"adminDeleteSupplier": {AllowedRoles: adminOnly},

		// Materials
		"adminListMaterials":  {AllowedRoles: adminAndKitchen},
		"adminGetMaterial":    {AllowedRoles: adminAndKitchen},
		"adminCreateMaterial": {AllowedRoles: adminOnly},
		"adminUpdateMaterial": {AllowedRoles: adminOnly},
		"adminDeleteMaterial": {AllowedRoles: adminOnly},

		// Recipes
		"adminListRecipes":  {AllowedRoles: adminAndKitchen},
		"adminGetRecipe":    {AllowedRoles: adminAndKitchen},
		"adminUpsertRecipe": {AllowedRoles: adminOnly},
		"adminDeleteRecipe": {AllowedRoles: adminOnly},

		// Production & Stock (cozinha pode produzir lotes e registrar perdas)
		"adminListProductionBatches": {AllowedRoles: adminAndKitchen},
		"adminGetProductionBatch":    {AllowedRoles: adminAndKitchen},
		"adminCreateProductionBatch": {AllowedRoles: adminAndKitchen},
		"adminListStockMovements":    {AllowedRoles: adminAndKitchen},
		"adminCreateStockMovement":   {AllowedRoles: adminAndKitchen},
		"adminListStockAlerts":       {AllowedRoles: adminAndKitchen},

		// Orders & Realtime SSE
		"adminListOrders":        {AllowedRoles: domain.AllRoles},
		"adminGetOrder":          {AllowedRoles: domain.AllRoles},
		"adminStreamOrders":      {AllowedRoles: domain.AllRoles},
		"adminCreateOrder":       {AllowedRoles: adminAndAttendant},
		"adminCancelOrder":       {AllowedRoles: adminAndAttendant},
		"adminUpdateOrderStatus": {AllowedRoles: domain.AllRoles},

		// Delivery Zones
		"adminListDeliveryZones":  {AllowedRoles: domain.AllRoles},
		"adminGetDeliveryZone":    {AllowedRoles: domain.AllRoles},
		"adminCreateDeliveryZone": {AllowedRoles: adminOnly},
		"adminUpdateDeliveryZone": {AllowedRoles: adminOnly},
		"adminDeleteDeliveryZone": {AllowedRoles: adminOnly},

		// Deliveries
		"adminListDeliveries":       {AllowedRoles: adminAttendantDriver},
		"adminGetDelivery":          {AllowedRoles: adminAttendantDriver},
		"adminAssignDeliveryDriver": {AllowedRoles: adminAndAttendant},
		"adminUpdateDeliveryStatus": {AllowedRoles: adminAttendantDriver},

		// Customers & Addresses
		"adminListCustomers":         {AllowedRoles: adminAndAttendant},
		"adminCreateCustomer":        {AllowedRoles: adminAndAttendant},
		"adminGetCustomer":           {AllowedRoles: adminAndAttendant},
		"adminUpdateCustomer":        {AllowedRoles: adminAndAttendant},
		"adminListCustomerOrders":    {AllowedRoles: adminAndAttendant},
		"adminAnonymizeCustomer":     {AllowedRoles: adminOnly},
		"adminListCustomerAddresses": {AllowedRoles: adminAndAttendant},
		"adminCreateCustomerAddress": {AllowedRoles: adminAndAttendant},
		"adminUpdateCustomerAddress": {AllowedRoles: adminAndAttendant},
		"adminDeleteCustomerAddress": {AllowedRoles: adminAndAttendant},

		// Payments
		"adminListOrderPayments": {AllowedRoles: adminAndAttendant},

		// Reports
		"adminGetSalesReport":       {AllowedRoles: adminOnly},
		"adminGetTopProductsReport": {AllowedRoles: adminOnly},
		"adminGetMarginsReport":     {AllowedRoles: adminOnly},
		"adminGetStockReport":       {AllowedRoles: adminAndKitchen},
	}
}

// ContextWithAuthenticatedUser injeta um AuthenticatedUser no contexto (útil também em testes).
func ContextWithAuthenticatedUser(ctx context.Context, user AuthenticatedUser) context.Context {
	return context.WithValue(ctx, authUserContextKey, user)
}

// GetAuthenticatedUser retorna o usuário autenticado do contexto, se presente.
func GetAuthenticatedUser(ctx context.Context) (AuthenticatedUser, bool) {
	u, ok := ctx.Value(authUserContextKey).(AuthenticatedUser)
	return u, ok
}

// NewStrictAuthMiddleware aplica autenticação JWT e autorização RBAC por operationID (fail-closed).
func NewStrictAuthMiddleware(
	jwtManager *security.JWTManager,
	policies map[string]OperationPolicy,
	opts ...AuthOption,
) oapi.StrictMiddlewareFunc {
	cfg := authMiddlewareConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	// Normaliza as chaves uma única vez para busca O(1) insensível a maiúsculas/minúsculas
	// (oapi-codegen passa operationIDs em PascalCase nos wrappers, ex.: "AdminListUsers").
	normalizedPolicies := make(map[string]OperationPolicy, len(policies))
	for key, policy := range policies {
		normalizedPolicies[strings.ToLower(key)] = policy
	}

	return func(next oapi.StrictHandlerFunc, operationID string) oapi.StrictHandlerFunc {
		policy, exists := normalizedPolicies[strings.ToLower(operationID)]

		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
			if !exists {
				if cfg.log != nil {
					cfg.log.Warn("authorization denied: missing policy",
						slog.String("request_id", GetRequestID(ctx)),
						slog.String("operation_id", operationID),
						slog.String("path", r.URL.Path),
					)
				}
				return nil, domain.NewForbiddenError("Operação sem política de autorização configurada")
			}

			if policy.Public {
				return next(ctx, w, r, request)
			}

			if len(policy.AllowedRoles) == 0 {
				if cfg.log != nil {
					cfg.log.Warn("authorization denied: empty allowed roles",
						slog.String("request_id", GetRequestID(ctx)),
						slog.String("operation_id", operationID),
						slog.String("path", r.URL.Path),
					)
				}
				return nil, domain.NewForbiddenError("Operação sem papéis autorizados configurados")
			}

			if jwtManager == nil {
				return nil, domain.NewInternalError("Gerenciador JWT não configurado", nil)
			}

			token, err := extractBearerToken(r.Header.Get("Authorization"))
			if err != nil {
				return nil, err
			}

			claims, err := jwtManager.ParseAccessToken(token)
			if err != nil {
				return nil, err
			}

			effectiveRole := claims.Role
			if cfg.userStatusChecker != nil {
				liveRole, active, checkErr := cfg.userStatusChecker(ctx, claims.UserID)
				if checkErr != nil {
					return nil, checkErr
				}
				if !active {
					if cfg.log != nil {
						cfg.log.Warn("authentication rejected: inactive user",
							slog.String("request_id", GetRequestID(ctx)),
							slog.String("user_id", claims.UserID.String()),
							slog.String("operation_id", operationID),
						)
					}
					return nil, domain.NewUnauthorizedError("Usuário inativo")
				}
				effectiveRole = liveRole
			}

			if !slices.Contains(policy.AllowedRoles, effectiveRole) {
				if cfg.log != nil {
					cfg.log.Warn("authorization denied: insufficient role",
						slog.String("request_id", GetRequestID(ctx)),
						slog.String("user_id", claims.UserID.String()),
						slog.String("role", string(effectiveRole)),
						slog.String("operation_id", operationID),
						slog.String("path", r.URL.Path),
					)
				}
				return nil, domain.NewForbiddenError("Permissão insuficiente para executar esta operação")
			}

			authCtx := ContextWithAuthenticatedUser(ctx, AuthenticatedUser{
				ID:    claims.UserID,
				Email: claims.Email,
				Role:  effectiveRole,
			})
			return next(authCtx, w, r, request)
		}
	}
}

// AdminAuthPreCheck valida o Bearer JWT em rotas administrativas protegidas antes que os
// wrappers gerados pelo oapi-codegen leiam e decodifiquem o corpo JSON/multipart da requisição.
func AdminAuthPreCheck(jwtManager *security.JWTManager, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if jwtManager == nil {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions || !requiresAdminPreAuth(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			token, err := extractBearerToken(r.Header.Get("Authorization"))
			if err != nil {
				response.Error(w, log, err)
				return
			}

			if _, err := jwtManager.ParseAccessToken(token); err != nil {
				response.Error(w, log, err)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func requiresAdminPreAuth(path string) bool {
	if !strings.HasPrefix(path, "/api/v1/admin/") {
		return false
	}
	return path != "/api/v1/admin/auth/login" && path != "/api/v1/admin/auth/refresh"
}

func extractBearerToken(header string) (string, error) {
	if strings.TrimSpace(header) == "" {
		return "", domain.NewUnauthorizedError("Cabeçalho Authorization não informado")
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", domain.NewUnauthorizedError("Formato de token Authorization inválido; use Bearer <token>")
	}

	return strings.TrimSpace(parts[1]), nil
}
