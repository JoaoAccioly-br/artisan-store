package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

const (
	defaultMaxUploadBytes       int64 = 5 * 1024 * 1024
	defaultSSEHeartbeatInterval       = 15 * time.Second
)

// DBPinger abstrai a verificação de conectividade com o banco de dados.
type DBPinger interface {
	Ping(ctx context.Context) error
}

// WebhookMetrics define o contrato de métricas de webhook Pix consumido pelos handlers.
type WebhookMetrics interface {
	IncPixWebhook(result string)
}

// AuthUseCase define as operações de autenticação consumidas pelos handlers HTTP.
type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (*service.AuthTokens, *domain.User, error)
	Refresh(ctx context.Context, rawRefreshToken string) (*service.AuthTokens, error)
	Logout(ctx context.Context, userID uuid.UUID, rawRefreshToken string) error
	Me(ctx context.Context, userID uuid.UUID) (*domain.User, error)
}

// UserUseCase define as operações administrativas de usuários consumidas pelos handlers HTTP.
type UserUseCase interface {
	List(ctx context.Context, role *domain.Role, page, pageSize int) ([]domain.User, domain.PaginationMeta, error)
	Create(ctx context.Context, input service.CreateUserInput) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	Update(ctx context.Context, actorID, targetID uuid.UUID, input service.UpdateUserInput) (*domain.User, error)
}

// CatalogUseCase define as operações públicas e administrativas de catálogo e loja.
type CatalogUseCase interface {
	GetSettings(ctx context.Context) (*domain.StoreSettings, error)
	GetPublicStore(ctx context.Context) (*domain.StoreSettings, bool, error)
	UpdateSettings(ctx context.Context, input service.UpdateStoreSettingsInput) (*domain.StoreSettings, error)
	ListCategories(ctx context.Context, active *bool, page, pageSize int) ([]domain.Category, domain.PaginationMeta, error)
	GetCategory(ctx context.Context, id uuid.UUID) (*domain.Category, error)
	CreateCategory(ctx context.Context, input service.CreateCategoryInput) (*domain.Category, error)
	UpdateCategory(ctx context.Context, id uuid.UUID, input service.UpdateCategoryInput) (*domain.Category, error)
	DeleteCategory(ctx context.Context, id uuid.UUID) error
	ListProducts(ctx context.Context, filter service.ProductListFilter, page, pageSize int) ([]domain.Product, domain.PaginationMeta, error)
	GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	CreateProduct(ctx context.Context, input service.CreateProductInput) (*domain.Product, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, input service.UpdateProductInput) (*domain.Product, error)
	DeleteProduct(ctx context.Context, id uuid.UUID) error
	UploadProductImage(ctx context.Context, productID uuid.UUID, data []byte) (*domain.Product, error)
	CreateVariant(ctx context.Context, productID uuid.UUID, input service.CreateVariantInput) (*domain.ProductVariant, error)
	UpdateVariant(ctx context.Context, productID, variantID uuid.UUID, input service.UpdateVariantInput) (*domain.ProductVariant, error)
	DeleteVariant(ctx context.Context, productID, variantID uuid.UUID) error
	GetPublicMenu(ctx context.Context, filter service.PublicMenuFilter) ([]domain.PublicMenuCategory, error)
	GetPublicProduct(ctx context.Context, slugOrID string) (*domain.PublicProduct, error)
}

// InventoryUseCase define as operações de fornecedores, materiais, receitas, produção e estoque.
type InventoryUseCase interface {
	ListSuppliers(ctx context.Context, active *bool, search *string, page, pageSize int) ([]domain.Supplier, domain.PaginationMeta, error)
	CreateSupplier(ctx context.Context, input service.CreateSupplierInput) (*domain.Supplier, error)
	GetSupplier(ctx context.Context, id uuid.UUID) (*domain.Supplier, error)
	UpdateSupplier(ctx context.Context, id uuid.UUID, input service.UpdateSupplierInput) (*domain.Supplier, error)
	DeleteSupplier(ctx context.Context, id uuid.UUID) error
	ListMaterials(ctx context.Context, filter service.MaterialListFilter, page, pageSize int) ([]domain.Material, domain.PaginationMeta, error)
	CreateMaterial(ctx context.Context, actorID uuid.UUID, input service.CreateMaterialInput) (*domain.Material, error)
	GetMaterial(ctx context.Context, id uuid.UUID) (*domain.Material, error)
	UpdateMaterial(ctx context.Context, id uuid.UUID, input service.UpdateMaterialInput) (*domain.Material, error)
	DeleteMaterial(ctx context.Context, id uuid.UUID) error
	ListRecipes(ctx context.Context, targetMarginBps *int64, page, pageSize int) ([]domain.Recipe, domain.PaginationMeta, error)
	GetRecipe(ctx context.Context, variantID uuid.UUID, targetMarginBps *int64) (*domain.Recipe, error)
	UpsertRecipe(ctx context.Context, variantID uuid.UUID, input service.UpsertRecipeInput) (*domain.Recipe, error)
	DeleteRecipe(ctx context.Context, variantID uuid.UUID) error
	ListProductionBatches(ctx context.Context, variantID *uuid.UUID, page, pageSize int) ([]domain.ProductionBatch, domain.PaginationMeta, error)
	GetProductionBatch(ctx context.Context, id uuid.UUID) (*domain.ProductionBatch, error)
	CreateProductionBatch(ctx context.Context, actorID uuid.UUID, input service.CreateProductionBatchInput) (*domain.ProductionBatch, error)
	ListStockMovements(ctx context.Context, filter service.StockMovementFilter, page, pageSize int) ([]domain.StockMovement, domain.PaginationMeta, error)
	CreateStockMovement(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, input service.CreateStockMovementInput) (*domain.StockMovement, []domain.StockAlert, error)
	ListStockAlerts(ctx context.Context) (materials []domain.StockAlert, variants []domain.StockAlert, err error)
}

// OrderUseCase define as operações públicas e administrativas de pedidos.
type OrderUseCase interface {
	CreatePublicOrder(ctx context.Context, idempotencyKey string, input service.CreatePublicOrderInput) (*domain.Order, bool, error)
	GetPublicOrder(ctx context.Context, orderID uuid.UUID, token string) (*domain.Order, error)
	CancelPublicOrder(ctx context.Context, orderID uuid.UUID, token, reason string) (*domain.Order, error)
	ListOrders(ctx context.Context, filter service.OrderListFilter, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error)
	CreateAdminOrder(ctx context.Context, actorID uuid.UUID, input service.CreateAdminOrderInput) (*domain.Order, error)
	GetOrder(ctx context.Context, orderID uuid.UUID) (*domain.Order, error)
	UpdateOrderStatus(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.UpdateOrderStatusInput) (*domain.Order, error)
	CancelOrder(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.CancelOrderInput) (*domain.Order, error)
}

// CustomerUseCase define as operações administrativas de cadastro de cliente, endereços, histórico e anonimização LGPD.
type CustomerUseCase interface {
	ListCustomers(ctx context.Context, search *string, includeAnonymized bool, page, pageSize int) ([]domain.Customer, domain.PaginationMeta, error)
	CreateCustomer(ctx context.Context, input service.CreateCustomerInput) (*domain.Customer, error)
	GetCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error)
	UpdateCustomer(ctx context.Context, customerID uuid.UUID, input service.UpdateCustomerInput) (*domain.Customer, error)
	ListCustomerOrders(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error)
	AnonymizeCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error)
	ListCustomerAddresses(ctx context.Context, customerID uuid.UUID) ([]domain.CustomerAddress, error)
	CreateCustomerAddress(ctx context.Context, customerID uuid.UUID, input service.CreateCustomerAddressInput) (*domain.CustomerAddress, error)
	UpdateCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID, input service.UpdateCustomerAddressInput) (*domain.CustomerAddress, error)
	DeleteCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID) error
}

// DeliveryUseCase define as operações públicas e administrativas de zonas de entrega e entregas.
type DeliveryUseCase interface {
	QuoteDelivery(ctx context.Context, zipCode, neighborhood string) (*domain.DeliveryQuote, error)
	ListDeliveryZones(ctx context.Context, active *bool, page, pageSize int) ([]domain.DeliveryZone, domain.PaginationMeta, error)
	GetDeliveryZone(ctx context.Context, zoneID uuid.UUID) (*domain.DeliveryZone, error)
	CreateDeliveryZone(ctx context.Context, input service.CreateDeliveryZoneInput) (*domain.DeliveryZone, error)
	UpdateDeliveryZone(ctx context.Context, zoneID uuid.UUID, input service.UpdateDeliveryZoneInput) (*domain.DeliveryZone, error)
	DeleteDeliveryZone(ctx context.Context, zoneID uuid.UUID) error
	ListDeliveries(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, filter service.DeliveryListFilter, page, pageSize int) ([]domain.Delivery, domain.PaginationMeta, error)
	GetDelivery(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID) (*domain.Delivery, error)
	AssignDeliveryDriver(ctx context.Context, deliveryID, driverID uuid.UUID) (*domain.Delivery, error)
	UpdateDeliveryStatus(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID, input service.UpdateDeliveryStatusInput) (*domain.Delivery, error)
}

// PaymentUseCase define as operações de consulta de pagamentos e processamento de webhooks Pix.
type PaymentUseCase interface {
	ListOrderPayments(ctx context.Context, orderID uuid.UUID) ([]domain.Payment, error)
	HandlePixWebhook(ctx context.Context, headers http.Header, rawBody []byte) (string, error)
}

// ReportUseCase define as operações gerenciais de relatórios.
type ReportUseCase interface {
	GetSalesReport(ctx context.Context, fromRaw, toRaw, granularityRaw *string) (*domain.SalesReport, error)
	GetTopProductsReport(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.TopProductsReport, error)
	GetMarginsReport(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.MarginsReport, error)
	GetStockReport(ctx context.Context, fromRaw, toRaw *string) (*domain.StockReport, error)
}

// ServerDeps agrupa as dependências dos handlers da API.
type ServerDeps struct {
	DB                   DBPinger
	Auth                 AuthUseCase
	Users                UserUseCase
	Catalog              CatalogUseCase
	Inventory            InventoryUseCase
	Orders               OrderUseCase
	Customers            CustomerUseCase
	Deliveries           DeliveryUseCase
	Payments             PaymentUseCase
	Reports              ReportUseCase
	Realtime             realtime.Subscriber
	SSEHeartbeatInterval time.Duration
	MaxUploadBytes       int64
	Log                  *slog.Logger
	IsReady              func() bool
	Metrics              WebhookMetrics
}

// Server implementa o contrato oapi.StrictServerInterface da API.
type Server struct {
	db                   DBPinger
	auth                 AuthUseCase
	users                UserUseCase
	catalog              CatalogUseCase
	inventory            InventoryUseCase
	orders               OrderUseCase
	customers            CustomerUseCase
	deliveries           DeliveryUseCase
	payments             PaymentUseCase
	reports              ReportUseCase
	realtime             realtime.Subscriber
	sseHeartbeatInterval time.Duration
	maxUploadBytes       int64
	log                  *slog.Logger
	isReady              func() bool
	metrics              WebhookMetrics
}

// NewServer constrói o servidor HTTP com as dependências necessárias.
func NewServer(deps ServerDeps) *Server {
	maxBytes := deps.MaxUploadBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxUploadBytes
	}
	heartbeatInterval := deps.SSEHeartbeatInterval
	if heartbeatInterval <= 0 {
		heartbeatInterval = defaultSSEHeartbeatInterval
	}

	return &Server{
		db:                   deps.DB,
		auth:                 deps.Auth,
		users:                deps.Users,
		catalog:              deps.Catalog,
		inventory:            deps.Inventory,
		orders:               deps.Orders,
		customers:            deps.Customers,
		deliveries:           deps.Deliveries,
		payments:             deps.Payments,
		reports:              deps.Reports,
		realtime:             deps.Realtime,
		sseHeartbeatInterval: heartbeatInterval,
		maxUploadBytes:       maxBytes,
		log:                  deps.Log,
		isReady:              deps.IsReady,
		metrics:              deps.Metrics,
	}
}
