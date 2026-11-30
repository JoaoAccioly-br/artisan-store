package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/joao-accioly/artisan-store/desktop/internal/apiclient"
	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
	"github.com/joao-accioly/artisan-store/desktop/internal/notifier"
	"github.com/joao-accioly/artisan-store/desktop/internal/printer"
	"github.com/joao-accioly/artisan-store/desktop/internal/sse"
)

// OrderListParams define os filtros aceitos pela listagem administrativa de pedidos no bridge Wails.
type OrderListParams struct {
	Page          int    `json:"page,omitempty"`
	PageSize      int    `json:"page_size,omitempty"`
	Status        string `json:"status,omitempty"`
	Origin        string `json:"origin,omitempty"`
	PaymentMethod string `json:"payment_method,omitempty"`
	PaymentStatus string `json:"payment_status,omitempty"`
	From          string `json:"from,omitempty"`
	To            string `json:"to,omitempty"`
}

// DeliveryListParams define os filtros aceitos pela listagem de entregas no bridge Wails.
type DeliveryListParams struct {
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"page_size,omitempty"`
	Status   string `json:"status,omitempty"`
	DriverID string `json:"driver_id,omitempty"`
}

// SupplierListParams define os filtros aceitos pela listagem de fornecedores no bridge Wails.
type SupplierListParams struct {
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"page_size,omitempty"`
	Active   *bool  `json:"active,omitempty"`
	Search   string `json:"search,omitempty"`
}

// MaterialListParams define os filtros aceitos pela listagem de insumos no bridge Wails.
type MaterialListParams struct {
	Page         int    `json:"page,omitempty"`
	PageSize     int    `json:"page_size,omitempty"`
	Active       *bool  `json:"active,omitempty"`
	SupplierID   string `json:"supplier_id,omitempty"`
	LowStockOnly *bool  `json:"low_stock_only,omitempty"`
	Search       string `json:"search,omitempty"`
}

// ProductionBatchListParams define os filtros aceitos pela listagem de lotes de produção no bridge Wails.
type ProductionBatchListParams struct {
	Page             int    `json:"page,omitempty"`
	PageSize         int    `json:"page_size,omitempty"`
	ProductVariantID string `json:"product_variant_id,omitempty"`
}

// StockMovementListParams define os filtros aceitos pela listagem de movimentações de estoque no bridge Wails.
type StockMovementListParams struct {
	Page         int    `json:"page,omitempty"`
	PageSize     int    `json:"page_size,omitempty"`
	TargetType   string `json:"target_type,omitempty"`
	TargetID     string `json:"target_id,omitempty"`
	MovementType string `json:"movement_type,omitempty"`
}

// SalesReportParams define os parâmetros do relatório de vendas.
type SalesReportParams struct {
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
	Granularity string `json:"granularity,omitempty"`
}

// ReportRangeParams define o intervalo de datas e limite para relatórios de ranking e margens.
type ReportRangeParams struct {
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// App expõe métodos tipados para o frontend Vue via bindings do Wails v2.
type App struct {
	mu       sync.RWMutex
	ctx      context.Context
	store    keyring.Store
	client   *apiclient.SessionClient
	sse      *sse.Bridge
	notifier notifier.Notifier
}

type wailsEmitter struct {
	app *App
}

func (e wailsEmitter) Emit(eventName string, data ...any) {
	ctx := e.app.runtimeContext()
	if ctx == nil {
		return
	}
	wailsRuntime.EventsEmit(ctx, eventName, data...)
}

// NewApp constrói o controlador desktop conectando keyring, cliente OpenAPI, ponte SSE e notificador.
func NewApp(store keyring.Store, notify notifier.Notifier) (*App, error) {
	if store == nil {
		store = keyring.NewOSStore(keyring.DefaultServiceName)
	}
	if notify == nil {
		notify = notifier.NewOSNotifier()
	}

	app := &App{
		store:    store,
		notifier: notify,
	}

	emitter := wailsEmitter{app: app}

	client, err := apiclient.NewSessionClient(
		store,
		apiclient.WithOnSessionExpired(func() {
			emitter.Emit("session:expired")
			if app.sse != nil {
				go app.sse.Stop()
			}
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("init session client: %w", err)
	}
	app.client = client

	app.sse = sse.NewBridge(client, emitter, sse.Config{
		OnEvent: func(wailsEvent string, payload any) {
			app.handleSSEEvent(wailsEvent, payload)
		},
	})

	return app, nil
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
}

func (a *App) shutdown(_ context.Context) {
	if a.sse != nil {
		a.sse.Stop()
	}
}

func (a *App) runtimeContext() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ctx
}

func (a *App) callContext() context.Context {
	if ctx := a.runtimeContext(); ctx != nil {
		return ctx
	}
	return context.Background()
}

func (a *App) handleSSEEvent(wailsEvent string, payload any) {
	if wailsEvent != "order:created" || a.notifier == nil {
		return
	}

	title := "Novo pedido recebido"
	body := "Um novo pedido entrou na fila de atendimento."
	if m, ok := payload.(map[string]any); ok {
		if num, hasNum := m["order_number"]; hasNum {
			if customer, hasCustomer := m["customer_name"].(string); hasCustomer && strings.TrimSpace(customer) != "" {
				body = fmt.Sprintf("Pedido #%v - %s", num, customer)
			} else {
				body = fmt.Sprintf("Pedido #%v", num)
			}
		}
	}

	go func(ctx context.Context) {
		notifyCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := a.notifier.Notify(notifyCtx, title, body); err != nil {
			return
		}
	}(a.callContext())
}

// Login autentica o funcionário na API, salva os tokens no keyring e inicia o stream SSE.
func (a *App) Login(email, password string) (*apiclient.LoginResponse, error) {
	resp, err := a.client.Login(a.callContext(), email, password)
	if err != nil {
		return nil, err
	}
	a.sse.Start(a.callContext())
	return resp, nil
}

// Logout encerra a sessão atual, para a ponte SSE e remove tokens do keyring.
func (a *App) Logout() error {
	a.sse.Stop()
	return a.client.Logout(a.callContext())
}

// RestoreSession tenta restaurar a sessão salva no keyring e inicia o stream SSE quando válida.
func (a *App) RestoreSession() (*apiclient.UserResponse, error) {
	user, err := a.client.RestoreSession(a.callContext())
	if err != nil {
		if errors.Is(err, apiclient.ErrNoSession) {
			return nil, nil
		}
		return nil, err
	}
	a.sse.Start(a.callContext())
	return user, nil
}

// GetAPIBaseURL retorna a URL base da API configurada localmente.
func (a *App) GetAPIBaseURL() (string, error) {
	return a.store.GetAPIBaseURL()
}

// SetAPIBaseURL atualiza a URL base da API e reinicia a conexão SSE se autenticada.
func (a *App) SetAPIBaseURL(baseURL string) error {
	if err := a.client.SetAPIBaseURL(baseURL); err != nil {
		return err
	}
	if strings.TrimSpace(a.client.CurrentAccessToken()) != "" {
		a.sse.Reconnect()
	}
	return nil
}

// GetPrinterConfig retorna a configuração local de impressão de comandas.
func (a *App) GetPrinterConfig() (keyring.PrinterConfig, error) {
	return a.store.GetPrinterConfig()
}

// SavePrinterConfig salva a configuração local de impressão de comandas.
func (a *App) SavePrinterConfig(cfg keyring.PrinterConfig) error {
	return a.store.SavePrinterConfig(cfg)
}

// ListOrders lista pedidos administrativos aplicando paginação e filtros opcionais.
func (a *App) ListOrders(params OrderListParams) (*apiclient.PaginatedOrdersResponse, error) {
	apiParams := &apiclient.AdminListOrdersParams{}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if s := strings.TrimSpace(params.Status); s != "" {
		st := apiclient.OrderStatus(s)
		apiParams.Status = &st
	}
	if o := strings.TrimSpace(params.Origin); o != "" {
		or := apiclient.OrderOrigin(o)
		apiParams.Origin = &or
	}
	if pm := strings.TrimSpace(params.PaymentMethod); pm != "" {
		m := apiclient.PaymentMethod(pm)
		apiParams.PaymentMethod = &m
	}
	if ps := strings.TrimSpace(params.PaymentStatus); ps != "" {
		p := apiclient.PaymentStatus(ps)
		apiParams.PaymentStatus = &p
	}
	if fromStr := strings.TrimSpace(params.From); fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return nil, fmt.Errorf("data inicial inválida: %w", err)
		}
		apiParams.From = &t
	}
	if toStr := strings.TrimSpace(params.To); toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			return nil, fmt.Errorf("data final inválida: %w", err)
		}
		apiParams.To = &t
	}

	return a.client.ListOrders(a.callContext(), apiParams)
}

// GetOrder retorna os detalhes administrativos de um pedido pelo UUID.
func (a *App) GetOrder(id string) (*apiclient.OrderResponse, error) {
	orderID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("id de pedido inválido: %w", err)
	}
	return a.client.GetOrder(a.callContext(), orderID)
}

// CreateOrder cria um novo pedido interno via balcão, telefone ou WhatsApp.
func (a *App) CreateOrder(req apiclient.CreateAdminOrderRequest) (*apiclient.OrderResponse, error) {
	return a.client.CreateAdminOrder(a.callContext(), req)
}

// UpdateOrderStatus avança o status de um pedido conforme a máquina de estados da API.
func (a *App) UpdateOrderStatus(id string, req apiclient.UpdateOrderStatusRequest) (*apiclient.OrderResponse, error) {
	orderID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("id de pedido inválido: %w", err)
	}
	return a.client.UpdateOrderStatus(a.callContext(), orderID, req)
}

// CancelOrder cancela um pedido aplicando restock ou loss conforme o estado atual.
func (a *App) CancelOrder(id string, req apiclient.CancelOrderRequest) (*apiclient.OrderResponse, error) {
	orderID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("id de pedido inválido: %w", err)
	}
	return a.client.CancelOrder(a.callContext(), orderID, req)
}

// GetStoreSettings retorna as configurações atuais da loja na API.
func (a *App) GetStoreSettings() (*apiclient.StoreSettingsResponse, error) {
	return a.client.GetStoreSettings(a.callContext())
}

// ListCategories lista categorias de produtos com paginação e filtro opcional de ativo.
func (a *App) ListCategories(page, pageSize int, activeOnly *bool) (*apiclient.PaginatedCategoriesResponse, error) {
	params := &apiclient.AdminListCategoriesParams{
		Active: activeOnly,
	}
	if page > 0 {
		p := page
		params.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		params.PageSize = &ps
	}
	return a.client.ListCategories(a.callContext(), params)
}

// ListProducts lista produtos administrativos com opções e estoque disponível.
func (a *App) ListProducts(page, pageSize int, search string, activeOnly *bool) (*apiclient.PaginatedProductsResponse, error) {
	params := &apiclient.AdminListProductsParams{
		Active: activeOnly,
	}
	if page > 0 {
		p := page
		params.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		params.PageSize = &ps
	}
	if s := strings.TrimSpace(search); s != "" {
		params.Search = &s
	}
	return a.client.ListProducts(a.callContext(), params)
}

// ListCustomers lista cadastros de compradores com paginação e busca textual.
func (a *App) ListCustomers(page, pageSize int, search string) (*apiclient.PaginatedCustomersResponse, error) {
	params := &apiclient.AdminListCustomersParams{}
	if page > 0 {
		p := page
		params.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		params.PageSize = &ps
	}
	if s := strings.TrimSpace(search); s != "" {
		params.Search = &s
	}
	return a.client.ListCustomers(a.callContext(), params)
}

// QuoteDelivery consulta a cotação de taxa de entrega por CEP e/ou bairro.
func (a *App) QuoteDelivery(req apiclient.DeliveryQuoteRequest) (*apiclient.DeliveryQuoteResponse, error) {
	return a.client.QuoteDelivery(a.callContext(), req)
}

// ListDeliveryZones lista as zonas de entrega cadastradas na loja.
func (a *App) ListDeliveryZones(page, pageSize int, activeOnly *bool) (*apiclient.PaginatedDeliveryZonesResponse, error) {
	params := &apiclient.AdminListDeliveryZonesParams{
		Active: activeOnly,
	}
	if page > 0 {
		p := page
		params.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		params.PageSize = &ps
	}
	return a.client.ListDeliveryZones(a.callContext(), params)
}

// RenderOrderReceiptHTML gera o HTML de comanda 80mm pronto para visualização e impressão.
func (a *App) RenderOrderReceiptHTML(orderID string) (string, error) {
	order, err := a.GetOrder(orderID)
	if err != nil {
		return "", err
	}
	storeName := a.resolveStoreName()
	receipt := printer.BuildReceiptData(order, storeName)
	return printer.RenderHTML(receipt)
}

// PrintOrderESCPOS envia a comanda 80mm diretamente via TCP (porta 9100) para impressora térmica.
func (a *App) PrintOrderESCPOS(orderID string) error {
	cfg, err := a.store.GetPrinterConfig()
	if err != nil {
		return fmt.Errorf("load printer config: %w", err)
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return errors.New("endereço IP/host da impressora ESC/POS não configurado")
	}

	order, err := a.GetOrder(orderID)
	if err != nil {
		return err
	}

	storeName := strings.TrimSpace(cfg.StoreName)
	if storeName == "" {
		storeName = a.resolveStoreName()
	}

	receipt := printer.BuildReceiptData(order, storeName)
	payload := printer.BuildESCPOS(receipt)
	return printer.SendTCP(a.callContext(), cfg.Host, cfg.Port, payload)
}

// TestPrintESCPOS envia uma comanda de teste 80mm para a impressora térmica TCP configurada.
func (a *App) TestPrintESCPOS() error {
	cfg, err := a.store.GetPrinterConfig()
	if err != nil {
		return fmt.Errorf("load printer config: %w", err)
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return errors.New("endereço IP/host da impressora ESC/POS não configurado")
	}

	storeName := strings.TrimSpace(cfg.StoreName)
	if storeName == "" {
		storeName = a.resolveStoreName()
	}

	receipt := printer.BuildTestReceiptData(storeName)
	payload := printer.BuildESCPOS(receipt)
	return printer.SendTCP(a.callContext(), cfg.Host, cfg.Port, payload)
}

// ListDeliveries lista entregas administrativas com paginação e filtros opcionais.
func (a *App) ListDeliveries(params DeliveryListParams) (*apiclient.PaginatedDeliveriesResponse, error) {
	apiParams := &apiclient.AdminListDeliveriesParams{}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if s := strings.TrimSpace(params.Status); s != "" {
		st := apiclient.DeliveryStatus(s)
		apiParams.Status = &st
	}
	if d := strings.TrimSpace(params.DriverID); d != "" {
		driverID, err := parseUUID(d, "entregador")
		if err != nil {
			return nil, err
		}
		apiParams.DriverId = &driverID
	}
	return a.client.ListDeliveries(a.callContext(), apiParams)
}

// GetDelivery busca os detalhes completos de uma entrega pelo UUID.
func (a *App) GetDelivery(id string) (*apiclient.DeliveryResponse, error) {
	deliveryID, err := parseUUID(id, "entrega")
	if err != nil {
		return nil, err
	}
	return a.client.GetDelivery(a.callContext(), deliveryID)
}

// AssignDeliveryDriver atribui ou reatribui um entregador a uma entrega.
func (a *App) AssignDeliveryDriver(id string, req apiclient.AssignDeliveryDriverRequest) (*apiclient.DeliveryResponse, error) {
	deliveryID, err := parseUUID(id, "entrega")
	if err != nil {
		return nil, err
	}
	return a.client.AssignDeliveryDriver(a.callContext(), deliveryID, req)
}

// UpdateDeliveryStatus atualiza a situação da entrega.
func (a *App) UpdateDeliveryStatus(id string, req apiclient.UpdateDeliveryStatusRequest) (*apiclient.DeliveryResponse, error) {
	deliveryID, err := parseUUID(id, "entrega")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateDeliveryStatus(a.callContext(), deliveryID, req)
}

// CreateDeliveryZone cadastra uma nova zona de entrega.
func (a *App) CreateDeliveryZone(req apiclient.CreateDeliveryZoneRequest) (*apiclient.DeliveryZoneResponse, error) {
	return a.client.CreateDeliveryZone(a.callContext(), req)
}

// UpdateDeliveryZone atualiza os dados de uma zona de entrega existente.
func (a *App) UpdateDeliveryZone(id string, req apiclient.UpdateDeliveryZoneRequest) (*apiclient.DeliveryZoneResponse, error) {
	zoneID, err := parseUUID(id, "zona de entrega")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateDeliveryZone(a.callContext(), zoneID, req)
}

// DeleteDeliveryZone remove uma zona de entrega sem entregas vinculadas.
func (a *App) DeleteDeliveryZone(id string) error {
	zoneID, err := parseUUID(id, "zona de entrega")
	if err != nil {
		return err
	}
	return a.client.DeleteDeliveryZone(a.callContext(), zoneID)
}

// CreateCategory cadastra uma nova categoria de produtos.
func (a *App) CreateCategory(req apiclient.CreateCategoryRequest) (*apiclient.CategoryResponse, error) {
	return a.client.CreateCategory(a.callContext(), req)
}

// UpdateCategory atualiza uma categoria de produtos existente.
func (a *App) UpdateCategory(id string, req apiclient.UpdateCategoryRequest) (*apiclient.CategoryResponse, error) {
	categoryID, err := parseUUID(id, "categoria")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateCategory(a.callContext(), categoryID, req)
}

// DeleteCategory remove uma categoria sem produtos vinculados.
func (a *App) DeleteCategory(id string) error {
	categoryID, err := parseUUID(id, "categoria")
	if err != nil {
		return err
	}
	return a.client.DeleteCategory(a.callContext(), categoryID)
}

// CreateProduct cadastra um novo produto com opções iniciais.
func (a *App) CreateProduct(req apiclient.CreateProductRequest) (*apiclient.ProductResponse, error) {
	return a.client.CreateProduct(a.callContext(), req)
}

// UpdateProduct atualiza dados cadastrais de um produto.
func (a *App) UpdateProduct(id string, req apiclient.UpdateProductRequest) (*apiclient.ProductResponse, error) {
	productID, err := parseUUID(id, "produto")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateProduct(a.callContext(), productID, req)
}

// DeleteProduct remove um produto e suas opções.
func (a *App) DeleteProduct(id string) error {
	productID, err := parseUUID(id, "produto")
	if err != nil {
		return err
	}
	return a.client.DeleteProduct(a.callContext(), productID)
}

// UploadProductImage decodifica a imagem em base64 enviada pelo frontend e faz upload multipart na API.
func (a *App) UploadProductImage(productID, filename, base64Data string) (*apiclient.ProductResponse, error) {
	parsedID, err := parseUUID(productID, "produto")
	if err != nil {
		return nil, err
	}

	raw := strings.TrimSpace(base64Data)
	if idx := strings.Index(raw, ";base64,"); idx != -1 {
		raw = raw[idx+len(";base64,"):]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("imagem base64 inválida: %w", err)
	}

	return a.client.UploadProductImage(a.callContext(), parsedID, filename, data)
}

// CreateProductVariant adiciona uma nova variante a um produto existente.
func (a *App) CreateProductVariant(productID string, req apiclient.CreateVariantRequest) (*apiclient.ProductVariantResponse, error) {
	parsedProductID, err := parseUUID(productID, "produto")
	if err != nil {
		return nil, err
	}
	return a.client.CreateProductVariant(a.callContext(), parsedProductID, req)
}

// UpdateProductVariant atualiza os dados de uma variante de produto.
func (a *App) UpdateProductVariant(productID, variantID string, req apiclient.UpdateVariantRequest) (*apiclient.ProductVariantResponse, error) {
	parsedProductID, err := parseUUID(productID, "produto")
	if err != nil {
		return nil, err
	}
	parsedVariantID, err := parseUUID(variantID, "variante")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateProductVariant(a.callContext(), parsedProductID, parsedVariantID, req)
}

// DeleteProductVariant remove uma variante de produto.
func (a *App) DeleteProductVariant(productID, variantID string) error {
	parsedProductID, err := parseUUID(productID, "produto")
	if err != nil {
		return err
	}
	parsedVariantID, err := parseUUID(variantID, "variante")
	if err != nil {
		return err
	}
	return a.client.DeleteProductVariant(a.callContext(), parsedProductID, parsedVariantID)
}

// ListSuppliers lista fornecedores com paginação e filtros opcionais.
func (a *App) ListSuppliers(params SupplierListParams) (*apiclient.PaginatedSuppliersResponse, error) {
	apiParams := &apiclient.AdminListSuppliersParams{
		Active: params.Active,
	}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if s := strings.TrimSpace(params.Search); s != "" {
		apiParams.Search = &s
	}
	return a.client.ListSuppliers(a.callContext(), apiParams)
}

// CreateSupplier cadastra um novo fornecedor.
func (a *App) CreateSupplier(req apiclient.CreateSupplierRequest) (*apiclient.SupplierResponse, error) {
	return a.client.CreateSupplier(a.callContext(), req)
}

// UpdateSupplier atualiza os dados de um fornecedor existente.
func (a *App) UpdateSupplier(id string, req apiclient.UpdateSupplierRequest) (*apiclient.SupplierResponse, error) {
	supplierID, err := parseUUID(id, "fornecedor")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateSupplier(a.callContext(), supplierID, req)
}

// DeleteSupplier remove um fornecedor sem insumos vinculados.
func (a *App) DeleteSupplier(id string) error {
	supplierID, err := parseUUID(id, "fornecedor")
	if err != nil {
		return err
	}
	return a.client.DeleteSupplier(a.callContext(), supplierID)
}

// ListMaterials lista insumos cadastrados com paginação e filtros opcionais.
func (a *App) ListMaterials(params MaterialListParams) (*apiclient.PaginatedMaterialsResponse, error) {
	apiParams := &apiclient.AdminListMaterialsParams{
		Active:       params.Active,
		LowStockOnly: params.LowStockOnly,
	}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if sup := strings.TrimSpace(params.SupplierID); sup != "" {
		supplierID, err := parseUUID(sup, "fornecedor")
		if err != nil {
			return nil, err
		}
		apiParams.SupplierId = &supplierID
	}
	if s := strings.TrimSpace(params.Search); s != "" {
		apiParams.Search = &s
	}
	return a.client.ListMaterials(a.callContext(), apiParams)
}

// CreateMaterial cadastra um novo insumo em unidade base.
func (a *App) CreateMaterial(req apiclient.CreateMaterialRequest) (*apiclient.MaterialResponse, error) {
	return a.client.CreateMaterial(a.callContext(), req)
}

// UpdateMaterial atualiza dados cadastrais e estoque mínimo de um insumo.
func (a *App) UpdateMaterial(id string, req apiclient.UpdateMaterialRequest) (*apiclient.MaterialResponse, error) {
	materialID, err := parseUUID(id, "insumo")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateMaterial(a.callContext(), materialID, req)
}

// DeleteMaterial remove um insumo sem vínculos ativos.
func (a *App) DeleteMaterial(id string) error {
	materialID, err := parseUUID(id, "insumo")
	if err != nil {
		return err
	}
	return a.client.DeleteMaterial(a.callContext(), materialID)
}

// ListRecipes lista fichas técnicas cadastradas com cálculo opcional de margem alvo.
func (a *App) ListRecipes(page, pageSize int, targetMarginBps *int) (*apiclient.PaginatedRecipesResponse, error) {
	apiParams := &apiclient.AdminListRecipesParams{
		TargetMarginBps: targetMarginBps,
	}
	if page > 0 {
		p := page
		apiParams.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		apiParams.PageSize = &ps
	}
	return a.client.ListRecipes(a.callContext(), apiParams)
}

// GetRecipe consulta a ficha técnica de uma variante.
func (a *App) GetRecipe(variantID string, targetMarginBps *int) (*apiclient.RecipeResponse, error) {
	parsedVariantID, err := parseUUID(variantID, "variante")
	if err != nil {
		return nil, err
	}
	return a.client.GetRecipe(a.callContext(), parsedVariantID, &apiclient.AdminGetRecipeParams{
		TargetMarginBps: targetMarginBps,
	})
}

// UpsertRecipe cria ou substitui completamente a ficha técnica de uma variante.
func (a *App) UpsertRecipe(variantID string, req apiclient.UpsertRecipeRequest) (*apiclient.RecipeResponse, error) {
	parsedVariantID, err := parseUUID(variantID, "variante")
	if err != nil {
		return nil, err
	}
	return a.client.UpsertRecipe(a.callContext(), parsedVariantID, req)
}

// DeleteRecipe remove a ficha técnica de uma variante.
func (a *App) DeleteRecipe(variantID string) error {
	parsedVariantID, err := parseUUID(variantID, "variante")
	if err != nil {
		return err
	}
	return a.client.DeleteRecipe(a.callContext(), parsedVariantID)
}

// ListProductionBatches lista lotes de produção registrados.
func (a *App) ListProductionBatches(params ProductionBatchListParams) (*apiclient.PaginatedProductionBatchesResponse, error) {
	apiParams := &apiclient.AdminListProductionBatchesParams{}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if v := strings.TrimSpace(params.ProductVariantID); v != "" {
		variantID, err := parseUUID(v, "variante")
		if err != nil {
			return nil, err
		}
		apiParams.ProductVariantId = &variantID
	}
	return a.client.ListProductionBatches(a.callContext(), apiParams)
}

// CreateProductionBatch registra um lote de produção consumindo os insumos da ficha técnica.
func (a *App) CreateProductionBatch(req apiclient.CreateProductionBatchRequest) (*apiclient.ProductionBatchResponse, error) {
	return a.client.CreateProductionBatch(a.callContext(), req)
}

// ListStockMovements lista movimentações de estoque com filtros opcionais.
func (a *App) ListStockMovements(params StockMovementListParams) (*apiclient.PaginatedStockMovementsResponse, error) {
	apiParams := &apiclient.AdminListStockMovementsParams{}
	if params.Page > 0 {
		p := params.Page
		apiParams.Page = &p
	}
	if params.PageSize > 0 {
		ps := params.PageSize
		apiParams.PageSize = &ps
	}
	if tt := strings.TrimSpace(params.TargetType); tt != "" {
		t := apiclient.StockTargetType(tt)
		apiParams.TargetType = &t
	}
	if tid := strings.TrimSpace(params.TargetID); tid != "" {
		parsedID, err := parseUUID(tid, "alvo")
		if err != nil {
			return nil, err
		}
		apiParams.TargetId = &parsedID
	}
	if mt := strings.TrimSpace(params.MovementType); mt != "" {
		m := apiclient.StockMovementType(mt)
		apiParams.MovementType = &m
	}
	return a.client.ListStockMovements(a.callContext(), apiParams)
}

// CreateStockMovement registra uma movimentação manual de estoque (compra, ajuste ou perda).
func (a *App) CreateStockMovement(req apiclient.CreateStockMovementRequest) (*apiclient.CreateStockMovementResponse, error) {
	return a.client.CreateStockMovement(a.callContext(), req)
}

// ListStockAlerts retorna os insumos e itens abaixo do estoque mínimo.
func (a *App) ListStockAlerts() (*apiclient.StockAlertsResponse, error) {
	return a.client.ListStockAlerts(a.callContext())
}

// GetCustomer busca os detalhes e endereços de um cliente pelo UUID.
func (a *App) GetCustomer(id string) (*apiclient.CustomerDetailResponse, error) {
	customerID, err := parseUUID(id, "cliente")
	if err != nil {
		return nil, err
	}
	return a.client.GetCustomer(a.callContext(), customerID)
}

// CreateCustomer cadastra um novo cliente.
func (a *App) CreateCustomer(req apiclient.CreateCustomerRequest) (*apiclient.CustomerResponse, error) {
	return a.client.CreateCustomer(a.callContext(), req)
}

// UpdateCustomer atualiza os dados cadastrais de um cliente.
func (a *App) UpdateCustomer(id string, req apiclient.UpdateCustomerRequest) (*apiclient.CustomerResponse, error) {
	customerID, err := parseUUID(id, "cliente")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateCustomer(a.callContext(), customerID, req)
}

// ListCustomerOrders lista o histórico paginado de pedidos de um cliente.
func (a *App) ListCustomerOrders(id string, page, pageSize int) (*apiclient.PaginatedOrdersResponse, error) {
	customerID, err := parseUUID(id, "cliente")
	if err != nil {
		return nil, err
	}
	apiParams := &apiclient.AdminListCustomerOrdersParams{}
	if page > 0 {
		p := page
		apiParams.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		apiParams.PageSize = &ps
	}
	return a.client.ListCustomerOrders(a.callContext(), customerID, apiParams)
}

// AnonymizeCustomer anonimiza os dados pessoais de um cliente em conformidade com a LGPD.
func (a *App) AnonymizeCustomer(id string) (*apiclient.CustomerResponse, error) {
	customerID, err := parseUUID(id, "cliente")
	if err != nil {
		return nil, err
	}
	return a.client.AnonymizeCustomer(a.callContext(), customerID)
}

// ListCustomerAddresses lista os endereços cadastrados de um cliente.
func (a *App) ListCustomerAddresses(id string) (*apiclient.CustomerAddressListResponse, error) {
	customerID, err := parseUUID(id, "cliente")
	if err != nil {
		return nil, err
	}
	return a.client.ListCustomerAddresses(a.callContext(), customerID)
}

// CreateCustomerAddress adiciona um novo endereço ao cadastro de um cliente.
func (a *App) CreateCustomerAddress(customerID string, req apiclient.CreateCustomerAddressRequest) (*apiclient.CustomerAddressResponse, error) {
	parsedCustomerID, err := parseUUID(customerID, "cliente")
	if err != nil {
		return nil, err
	}
	return a.client.CreateCustomerAddress(a.callContext(), parsedCustomerID, req)
}

// UpdateCustomerAddress atualiza um endereço existente de um cliente.
func (a *App) UpdateCustomerAddress(customerID, addressID string, req apiclient.UpdateCustomerAddressRequest) (*apiclient.CustomerAddressResponse, error) {
	parsedCustomerID, err := parseUUID(customerID, "cliente")
	if err != nil {
		return nil, err
	}
	parsedAddressID, err := parseUUID(addressID, "endereço")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateCustomerAddress(a.callContext(), parsedCustomerID, parsedAddressID, req)
}

// DeleteCustomerAddress remove um endereço de um cliente.
func (a *App) DeleteCustomerAddress(customerID, addressID string) error {
	parsedCustomerID, err := parseUUID(customerID, "cliente")
	if err != nil {
		return err
	}
	parsedAddressID, err := parseUUID(addressID, "endereço")
	if err != nil {
		return err
	}
	return a.client.DeleteCustomerAddress(a.callContext(), parsedCustomerID, parsedAddressID)
}

// GetSalesReport consulta o relatório de vendas para o período e granularidade informados.
func (a *App) GetSalesReport(params SalesReportParams) (*apiclient.SalesReportResponse, error) {
	apiParams := &apiclient.AdminGetSalesReportParams{}
	if f := strings.TrimSpace(params.From); f != "" {
		apiParams.From = &f
	}
	if t := strings.TrimSpace(params.To); t != "" {
		apiParams.To = &t
	}
	if g := strings.TrimSpace(params.Granularity); g != "" {
		gran := apiclient.ReportGranularity(g)
		apiParams.Granularity = &gran
	}
	return a.client.GetSalesReport(a.callContext(), apiParams)
}

// GetTopProductsReport consulta o ranking de produtos mais vendidos no período.
func (a *App) GetTopProductsReport(params ReportRangeParams) (*apiclient.TopProductsReportResponse, error) {
	apiParams := &apiclient.AdminGetTopProductsReportParams{}
	if f := strings.TrimSpace(params.From); f != "" {
		apiParams.From = &f
	}
	if t := strings.TrimSpace(params.To); t != "" {
		apiParams.To = &t
	}
	if params.Limit > 0 {
		lim := params.Limit
		apiParams.Limit = &lim
	}
	return a.client.GetTopProductsReport(a.callContext(), apiParams)
}

// GetMarginsReport consulta o relatório de margens reais sobre snapshots de custo.
func (a *App) GetMarginsReport(params ReportRangeParams) (*apiclient.MarginsReportResponse, error) {
	apiParams := &apiclient.AdminGetMarginsReportParams{}
	if f := strings.TrimSpace(params.From); f != "" {
		apiParams.From = &f
	}
	if t := strings.TrimSpace(params.To); t != "" {
		apiParams.To = &t
	}
	if params.Limit > 0 {
		lim := params.Limit
		apiParams.Limit = &lim
	}
	return a.client.GetMarginsReport(a.callContext(), apiParams)
}

// GetStockReport consulta a posição e valoração de estoque no período.
func (a *App) GetStockReport(from, to string) (*apiclient.StockReportResponse, error) {
	apiParams := &apiclient.AdminGetStockReportParams{}
	if f := strings.TrimSpace(from); f != "" {
		apiParams.From = &f
	}
	if t := strings.TrimSpace(to); t != "" {
		apiParams.To = &t
	}
	return a.client.GetStockReport(a.callContext(), apiParams)
}

// UpdateStoreSettings atualiza as configurações operacionais da loja.
func (a *App) UpdateStoreSettings(req apiclient.UpdateStoreSettingsRequest) (*apiclient.StoreSettingsResponse, error) {
	return a.client.UpdateStoreSettings(a.callContext(), req)
}

// ListUsers lista funcionários cadastrados com paginação e filtro opcional por papel.
func (a *App) ListUsers(page, pageSize int, role string) (*apiclient.PaginatedUsersResponse, error) {
	apiParams := &apiclient.AdminListUsersParams{}
	if page > 0 {
		p := page
		apiParams.Page = &p
	}
	if pageSize > 0 {
		ps := pageSize
		apiParams.PageSize = &ps
	}
	if r := strings.TrimSpace(role); r != "" {
		userRole := apiclient.UserRole(r)
		apiParams.Role = &userRole
	}
	return a.client.ListUsers(a.callContext(), apiParams)
}

// CreateUser cadastra um novo funcionário.
func (a *App) CreateUser(req apiclient.CreateUserRequest) (*apiclient.UserResponse, error) {
	return a.client.CreateUser(a.callContext(), req)
}

// UpdateUser atualiza dados, papel, status ou senha de um funcionário.
func (a *App) UpdateUser(id string, req apiclient.UpdateUserRequest) (*apiclient.UserResponse, error) {
	userID, err := parseUUID(id, "usuário")
	if err != nil {
		return nil, err
	}
	return a.client.UpdateUser(a.callContext(), userID, req)
}

// ReconnectSSE força a reconexão imediata do stream SSE de pedidos.
func (a *App) ReconnectSSE() error {
	if strings.TrimSpace(a.client.CurrentAccessToken()) == "" {
		return apiclient.ErrNoSession
	}
	if !a.sse.IsRunning() {
		a.sse.Start(a.callContext())
		return nil
	}
	a.sse.Reconnect()
	return nil
}

// GetSSEStatus retorna o estado atual da conexão SSE.
func (a *App) GetSSEStatus() sse.StatusPayload {
	return a.sse.Status()
}

func parseUUID(raw, label string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("id de %s inválido: %w", label, err)
	}
	return parsed, nil
}

func (a *App) resolveStoreName() string {
	settings, err := a.GetStoreSettings()
	if err == nil && settings != nil && strings.TrimSpace(settings.StoreName) != "" {
		return settings.StoreName
	}
	cfg, cfgErr := a.store.GetPrinterConfig()
	if cfgErr == nil && strings.TrimSpace(cfg.StoreName) != "" {
		return cfg.StoreName
	}
	return "Artisan Store"
}
