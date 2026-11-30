import type { components } from '@/types/api'

export type UserResponse = components['schemas']['UserResponse']
export type UserRole = components['schemas']['UserRole']
export type CreateUserRequest = components['schemas']['CreateUserRequest']
export type UpdateUserRequest = components['schemas']['UpdateUserRequest']
export type PaginatedUsersResponse = components['schemas']['PaginatedUsersResponse']
export type LoginResponse = components['schemas']['LoginResponse']
export type OrderResponse = components['schemas']['OrderResponse']
export type OrderItemResponse = components['schemas']['OrderItemResponse']
export type OrderStatus = components['schemas']['OrderStatus']
export type OrderTransitionTargetStatus = components['schemas']['OrderTransitionTargetStatus']
export type OrderOrigin = components['schemas']['OrderOrigin']
export type AdminOrderOrigin = components['schemas']['AdminOrderOrigin']
export type OrderType = components['schemas']['OrderType']
export type PaymentMethod = components['schemas']['PaymentMethod']
export type PaymentStatus = components['schemas']['PaymentStatus']
export type OrderDeliveryAddress = components['schemas']['OrderDeliveryAddress']
export type CreateAdminOrderRequest = components['schemas']['CreateAdminOrderRequest']
export type CreateOrderItemRequest = components['schemas']['CreateOrderItemRequest']
export type UpdateOrderStatusRequest = components['schemas']['UpdateOrderStatusRequest']
export type CancelOrderRequest = components['schemas']['CancelOrderRequest']
export type CancelStockAction = components['schemas']['CancelStockAction']
export type StoreSettingsResponse = components['schemas']['StoreSettingsResponse']
export type UpdateStoreSettingsRequest = components['schemas']['UpdateStoreSettingsRequest']
export type StoreManualStatus = components['schemas']['StoreManualStatus']
export type OpeningHours = components['schemas']['OpeningHours']
export type DaySchedule = components['schemas']['DaySchedule']
export type CategoryResponse = components['schemas']['CategoryResponse']
export type CreateCategoryRequest = components['schemas']['CreateCategoryRequest']
export type UpdateCategoryRequest = components['schemas']['UpdateCategoryRequest']
export type ServiceType = components['schemas']['ServiceType']
export type ProductResponse = components['schemas']['ProductResponse']
export type CreateProductRequest = components['schemas']['CreateProductRequest']
export type UpdateProductRequest = components['schemas']['UpdateProductRequest']
export type ProductVariantResponse = components['schemas']['ProductVariantResponse']
export type CreateVariantRequest = components['schemas']['CreateVariantRequest']
export type UpdateVariantRequest = components['schemas']['UpdateVariantRequest']
export type CustomerResponse = components['schemas']['CustomerResponse']
export type CustomerDetailResponse = components['schemas']['CustomerDetailResponse']
export type CustomerAddressResponse = components['schemas']['CustomerAddressResponse']
export type CustomerAddressListResponse = components['schemas']['CustomerAddressListResponse']
export type CreateCustomerRequest = components['schemas']['CreateCustomerRequest']
export type UpdateCustomerRequest = components['schemas']['UpdateCustomerRequest']
export type CreateCustomerAddressRequest = components['schemas']['CreateCustomerAddressRequest']
export type UpdateCustomerAddressRequest = components['schemas']['UpdateCustomerAddressRequest']
export type DeliveryStatus = components['schemas']['DeliveryStatus']
export type DeliveryResponse = components['schemas']['DeliveryResponse']
export type PaginatedDeliveriesResponse = components['schemas']['PaginatedDeliveriesResponse']
export type AssignDeliveryDriverRequest = components['schemas']['AssignDeliveryDriverRequest']
export type UpdateDeliveryStatusRequest = components['schemas']['UpdateDeliveryStatusRequest']
export type DeliveryQuoteRequest = components['schemas']['DeliveryQuoteRequest']
export type DeliveryQuoteResponse = components['schemas']['DeliveryQuoteResponse']
export type DeliveryZoneResponse = components['schemas']['DeliveryZoneResponse']
export type CreateDeliveryZoneRequest = components['schemas']['CreateDeliveryZoneRequest']
export type UpdateDeliveryZoneRequest = components['schemas']['UpdateDeliveryZoneRequest']
export type SupplierResponse = components['schemas']['SupplierResponse']
export type CreateSupplierRequest = components['schemas']['CreateSupplierRequest']
export type UpdateSupplierRequest = components['schemas']['UpdateSupplierRequest']
export type PaginatedSuppliersResponse = components['schemas']['PaginatedSuppliersResponse']
export type MaterialBaseUnit = components['schemas']['MaterialBaseUnit']
export type MaterialInputUnit = components['schemas']['MaterialInputUnit']
export type MaterialResponse = components['schemas']['MaterialResponse']
export type CreateMaterialRequest = components['schemas']['CreateMaterialRequest']
export type UpdateMaterialRequest = components['schemas']['UpdateMaterialRequest']
export type PaginatedMaterialsResponse = components['schemas']['PaginatedMaterialsResponse']
export type RecipeItemInput = components['schemas']['RecipeItemInput']
export type UpsertRecipeRequest = components['schemas']['UpsertRecipeRequest']
export type RecipeItemResponse = components['schemas']['RecipeItemResponse']
export type RecipeResponse = components['schemas']['RecipeResponse']
export type PaginatedRecipesResponse = components['schemas']['PaginatedRecipesResponse']
export type ProductionBatchResponse = components['schemas']['ProductionBatchResponse']
export type CreateProductionBatchRequest = components['schemas']['CreateProductionBatchRequest']
export type PaginatedProductionBatchesResponse =
  components['schemas']['PaginatedProductionBatchesResponse']
export type StockTargetType = components['schemas']['StockTargetType']
export type StockMovementType = components['schemas']['StockMovementType']
export type ManualStockMovementType = components['schemas']['ManualStockMovementType']
export type AdjustmentDirection = components['schemas']['AdjustmentDirection']
export type StockMovementResponse = components['schemas']['StockMovementResponse']
export type CreateStockMovementRequest = components['schemas']['CreateStockMovementRequest']
export type CreateStockMovementResponse = components['schemas']['CreateStockMovementResponse']
export type PaginatedStockMovementsResponse =
  components['schemas']['PaginatedStockMovementsResponse']
export type StockAlertItem = components['schemas']['StockAlertItem']
export type StockAlertsResponse = components['schemas']['StockAlertsResponse']
export type ReportGranularity = components['schemas']['ReportGranularity']
export type SalesReportResponse = components['schemas']['SalesReportResponse']
export type TopProductsReportResponse = components['schemas']['TopProductsReportResponse']
export type MarginsReportResponse = components['schemas']['MarginsReportResponse']
export type StockReportResponse = components['schemas']['StockReportResponse']
export type PaginatedOrdersResponse = components['schemas']['PaginatedOrdersResponse']
export type PaginatedCategoriesResponse = components['schemas']['PaginatedCategoriesResponse']
export type PaginatedProductsResponse = components['schemas']['PaginatedProductsResponse']
export type PaginatedCustomersResponse = components['schemas']['PaginatedCustomersResponse']
export type PaginatedDeliveryZonesResponse = components['schemas']['PaginatedDeliveryZonesResponse']

export interface PrinterConfig {
  mode: 'html' | 'escpos'
  host: string
  port: number
  paper_width: number
  store_name: string
}

export interface OrderListParams {
  page?: number
  page_size?: number
  status?: OrderStatus | ''
  origin?: OrderOrigin | ''
  payment_method?: PaymentMethod | ''
  payment_status?: PaymentStatus | ''
  from?: string
  to?: string
}

export interface DeliveryListParams {
  page?: number
  page_size?: number
  status?: DeliveryStatus | ''
  driver_id?: string
}

export interface SupplierListParams {
  page?: number
  page_size?: number
  active?: boolean | null
  search?: string
}

export interface MaterialListParams {
  page?: number
  page_size?: number
  active?: boolean | null
  supplier_id?: string
  low_stock_only?: boolean | null
  search?: string
}

export interface ProductionBatchListParams {
  page?: number
  page_size?: number
  product_variant_id?: string
}

export interface StockMovementListParams {
  page?: number
  page_size?: number
  target_type?: StockTargetType | ''
  target_id?: string
  movement_type?: StockMovementType | ''
}

export interface SalesReportParams {
  from?: string
  to?: string
  granularity?: ReportGranularity
}

export interface ReportRangeParams {
  from?: string
  to?: string
  limit?: number
}

export type SSEConnectionStatus = 'connected' | 'reconnecting' | 'disconnected'

export interface SSEStatusPayload {
  status: SSEConnectionStatus
  attempt: number
  error?: string
}

export interface OrderCreatedEvent {
  order_id: string
  order_number: number
  origin: OrderOrigin
  type: OrderType
  status: OrderStatus
  payment_method: PaymentMethod
  payment_status: PaymentStatus
  total_cents: number
  customer_name: string
  items_count: number
  scheduled_for?: string
  created_at: string
}

export interface OrderUpdatedEvent {
  order_id: string
  order_number: number
  previous_status: OrderStatus
  status: OrderStatus
  payment_status: PaymentStatus
  updated_at: string
}

export interface OrderExpiredEvent {
  order_id: string
  order_number: number
  status: OrderStatus
  payment_status: PaymentStatus
  expired_at: string
}

export interface StockLowEvent {
  order_id?: string
  alerts: StockAlertItem[]
}

export type DesktopEventMap = {
  'sse:status': SSEStatusPayload
  'order:created': OrderCreatedEvent
  'order:updated': OrderUpdatedEvent
  'order:expired': OrderExpiredEvent
  'stock:low': StockLowEvent
  'session:expired': undefined
}

export interface DesktopBridge {
  login(email: string, password: string): Promise<LoginResponse>
  logout(): Promise<void>
  restoreSession(): Promise<UserResponse | null>
  getAPIBaseURL(): Promise<string>
  setAPIBaseURL(baseURL: string): Promise<void>
  getPrinterConfig(): Promise<PrinterConfig>
  savePrinterConfig(cfg: PrinterConfig): Promise<void>
  testPrintESCPOS(): Promise<void>
  listOrders(params?: OrderListParams): Promise<PaginatedOrdersResponse>
  getOrder(id: string): Promise<OrderResponse>
  createOrder(req: CreateAdminOrderRequest): Promise<OrderResponse>
  updateOrderStatus(id: string, req: UpdateOrderStatusRequest): Promise<OrderResponse>
  cancelOrder(id: string, req: CancelOrderRequest): Promise<OrderResponse>
  getStoreSettings(): Promise<StoreSettingsResponse>
  updateStoreSettings(req: UpdateStoreSettingsRequest): Promise<StoreSettingsResponse>
  listUsers(page?: number, pageSize?: number, role?: string): Promise<PaginatedUsersResponse>
  createUser(req: CreateUserRequest): Promise<UserResponse>
  updateUser(id: string, req: UpdateUserRequest): Promise<UserResponse>
  listCategories(
    page?: number,
    pageSize?: number,
    activeOnly?: boolean | null,
  ): Promise<PaginatedCategoriesResponse>
  createCategory(req: CreateCategoryRequest): Promise<CategoryResponse>
  updateCategory(id: string, req: UpdateCategoryRequest): Promise<CategoryResponse>
  deleteCategory(id: string): Promise<void>
  listProducts(
    page?: number,
    pageSize?: number,
    search?: string,
    activeOnly?: boolean | null,
  ): Promise<PaginatedProductsResponse>
  createProduct(req: CreateProductRequest): Promise<ProductResponse>
  updateProduct(id: string, req: UpdateProductRequest): Promise<ProductResponse>
  deleteProduct(id: string): Promise<void>
  uploadProductImage(
    productId: string,
    filename: string,
    base64Data: string,
  ): Promise<ProductResponse>
  createProductVariant(
    productId: string,
    req: CreateVariantRequest,
  ): Promise<ProductVariantResponse>
  updateProductVariant(
    productId: string,
    variantId: string,
    req: UpdateVariantRequest,
  ): Promise<ProductVariantResponse>
  deleteProductVariant(productId: string, variantId: string): Promise<void>
  listSuppliers(params?: SupplierListParams): Promise<PaginatedSuppliersResponse>
  createSupplier(req: CreateSupplierRequest): Promise<SupplierResponse>
  updateSupplier(id: string, req: UpdateSupplierRequest): Promise<SupplierResponse>
  deleteSupplier(id: string): Promise<void>
  listMaterials(params?: MaterialListParams): Promise<PaginatedMaterialsResponse>
  createMaterial(req: CreateMaterialRequest): Promise<MaterialResponse>
  updateMaterial(id: string, req: UpdateMaterialRequest): Promise<MaterialResponse>
  deleteMaterial(id: string): Promise<void>
  listRecipes(
    page?: number,
    pageSize?: number,
    targetMarginBps?: number | null,
  ): Promise<PaginatedRecipesResponse>
  getRecipe(variantId: string, targetMarginBps?: number | null): Promise<RecipeResponse>
  upsertRecipe(variantId: string, req: UpsertRecipeRequest): Promise<RecipeResponse>
  deleteRecipe(variantId: string): Promise<void>
  listProductionBatches(
    params?: ProductionBatchListParams,
  ): Promise<PaginatedProductionBatchesResponse>
  createProductionBatch(req: CreateProductionBatchRequest): Promise<ProductionBatchResponse>
  listStockMovements(params?: StockMovementListParams): Promise<PaginatedStockMovementsResponse>
  createStockMovement(req: CreateStockMovementRequest): Promise<CreateStockMovementResponse>
  listStockAlerts(): Promise<StockAlertsResponse>
  listCustomers(
    page?: number,
    pageSize?: number,
    search?: string,
  ): Promise<PaginatedCustomersResponse>
  getCustomer(id: string): Promise<CustomerDetailResponse>
  createCustomer(req: CreateCustomerRequest): Promise<CustomerResponse>
  updateCustomer(id: string, req: UpdateCustomerRequest): Promise<CustomerResponse>
  listCustomerOrders(id: string, page?: number, pageSize?: number): Promise<PaginatedOrdersResponse>
  anonymizeCustomer(id: string): Promise<CustomerResponse>
  listCustomerAddresses(id: string): Promise<CustomerAddressListResponse>
  createCustomerAddress(
    customerId: string,
    req: CreateCustomerAddressRequest,
  ): Promise<CustomerAddressResponse>
  updateCustomerAddress(
    customerId: string,
    addressId: string,
    req: UpdateCustomerAddressRequest,
  ): Promise<CustomerAddressResponse>
  deleteCustomerAddress(customerId: string, addressId: string): Promise<void>
  listDeliveries(params?: DeliveryListParams): Promise<PaginatedDeliveriesResponse>
  getDelivery(id: string): Promise<DeliveryResponse>
  assignDeliveryDriver(id: string, req: AssignDeliveryDriverRequest): Promise<DeliveryResponse>
  updateDeliveryStatus(id: string, req: UpdateDeliveryStatusRequest): Promise<DeliveryResponse>
  quoteDelivery(req: DeliveryQuoteRequest): Promise<DeliveryQuoteResponse>
  listDeliveryZones(
    page?: number,
    pageSize?: number,
    activeOnly?: boolean | null,
  ): Promise<PaginatedDeliveryZonesResponse>
  createDeliveryZone(req: CreateDeliveryZoneRequest): Promise<DeliveryZoneResponse>
  updateDeliveryZone(id: string, req: UpdateDeliveryZoneRequest): Promise<DeliveryZoneResponse>
  deleteDeliveryZone(id: string): Promise<void>
  getSalesReport(params?: SalesReportParams): Promise<SalesReportResponse>
  getTopProductsReport(params?: ReportRangeParams): Promise<TopProductsReportResponse>
  getMarginsReport(params?: ReportRangeParams): Promise<MarginsReportResponse>
  getStockReport(from?: string, to?: string): Promise<StockReportResponse>
  renderOrderReceiptHTML(orderId: string): Promise<string>
  printOrderESCPOS(orderId: string): Promise<void>
  reconnectSSE(): Promise<void>
  getSSEStatus(): Promise<SSEStatusPayload>
  subscribe<K extends keyof DesktopEventMap>(
    eventName: K,
    handler: (payload: DesktopEventMap[K]) => void,
  ): () => void
}

interface WailsGoApp {
  Login(email: string, password: string): Promise<LoginResponse>
  Logout(): Promise<void>
  RestoreSession(): Promise<UserResponse | null>
  GetAPIBaseURL(): Promise<string>
  SetAPIBaseURL(baseURL: string): Promise<void>
  GetPrinterConfig(): Promise<PrinterConfig>
  SavePrinterConfig(cfg: PrinterConfig): Promise<void>
  TestPrintESCPOS(): Promise<void>
  ListOrders(params: OrderListParams): Promise<PaginatedOrdersResponse>
  GetOrder(id: string): Promise<OrderResponse>
  CreateOrder(req: CreateAdminOrderRequest): Promise<OrderResponse>
  UpdateOrderStatus(id: string, req: UpdateOrderStatusRequest): Promise<OrderResponse>
  CancelOrder(id: string, req: CancelOrderRequest): Promise<OrderResponse>
  GetStoreSettings(): Promise<StoreSettingsResponse>
  UpdateStoreSettings(req: UpdateStoreSettingsRequest): Promise<StoreSettingsResponse>
  ListUsers(page: number, pageSize: number, role: string): Promise<PaginatedUsersResponse>
  CreateUser(req: CreateUserRequest): Promise<UserResponse>
  UpdateUser(id: string, req: UpdateUserRequest): Promise<UserResponse>
  ListCategories(
    page: number,
    pageSize: number,
    activeOnly: boolean | null,
  ): Promise<PaginatedCategoriesResponse>
  CreateCategory(req: CreateCategoryRequest): Promise<CategoryResponse>
  UpdateCategory(id: string, req: UpdateCategoryRequest): Promise<CategoryResponse>
  DeleteCategory(id: string): Promise<void>
  ListProducts(
    page: number,
    pageSize: number,
    search: string,
    activeOnly: boolean | null,
  ): Promise<PaginatedProductsResponse>
  CreateProduct(req: CreateProductRequest): Promise<ProductResponse>
  UpdateProduct(id: string, req: UpdateProductRequest): Promise<ProductResponse>
  DeleteProduct(id: string): Promise<void>
  UploadProductImage(
    productId: string,
    filename: string,
    base64Data: string,
  ): Promise<ProductResponse>
  CreateProductVariant(
    productId: string,
    req: CreateVariantRequest,
  ): Promise<ProductVariantResponse>
  UpdateProductVariant(
    productId: string,
    variantId: string,
    req: UpdateVariantRequest,
  ): Promise<ProductVariantResponse>
  DeleteProductVariant(productId: string, variantId: string): Promise<void>
  ListSuppliers(params: SupplierListParams): Promise<PaginatedSuppliersResponse>
  CreateSupplier(req: CreateSupplierRequest): Promise<SupplierResponse>
  UpdateSupplier(id: string, req: UpdateSupplierRequest): Promise<SupplierResponse>
  DeleteSupplier(id: string): Promise<void>
  ListMaterials(params: MaterialListParams): Promise<PaginatedMaterialsResponse>
  CreateMaterial(req: CreateMaterialRequest): Promise<MaterialResponse>
  UpdateMaterial(id: string, req: UpdateMaterialRequest): Promise<MaterialResponse>
  DeleteMaterial(id: string): Promise<void>
  ListRecipes(
    page: number,
    pageSize: number,
    targetMarginBps: number | null,
  ): Promise<PaginatedRecipesResponse>
  GetRecipe(variantId: string, targetMarginBps: number | null): Promise<RecipeResponse>
  UpsertRecipe(variantId: string, req: UpsertRecipeRequest): Promise<RecipeResponse>
  DeleteRecipe(variantId: string): Promise<void>
  ListProductionBatches(
    params: ProductionBatchListParams,
  ): Promise<PaginatedProductionBatchesResponse>
  CreateProductionBatch(req: CreateProductionBatchRequest): Promise<ProductionBatchResponse>
  ListStockMovements(params: StockMovementListParams): Promise<PaginatedStockMovementsResponse>
  CreateStockMovement(req: CreateStockMovementRequest): Promise<CreateStockMovementResponse>
  ListStockAlerts(): Promise<StockAlertsResponse>
  ListCustomers(page: number, pageSize: number, search: string): Promise<PaginatedCustomersResponse>
  GetCustomer(id: string): Promise<CustomerDetailResponse>
  CreateCustomer(req: CreateCustomerRequest): Promise<CustomerResponse>
  UpdateCustomer(id: string, req: UpdateCustomerRequest): Promise<CustomerResponse>
  ListCustomerOrders(id: string, page: number, pageSize: number): Promise<PaginatedOrdersResponse>
  AnonymizeCustomer(id: string): Promise<CustomerResponse>
  ListCustomerAddresses(id: string): Promise<CustomerAddressListResponse>
  CreateCustomerAddress(
    customerId: string,
    req: CreateCustomerAddressRequest,
  ): Promise<CustomerAddressResponse>
  UpdateCustomerAddress(
    customerId: string,
    addressId: string,
    req: UpdateCustomerAddressRequest,
  ): Promise<CustomerAddressResponse>
  DeleteCustomerAddress(customerId: string, addressId: string): Promise<void>
  ListDeliveries(params: DeliveryListParams): Promise<PaginatedDeliveriesResponse>
  GetDelivery(id: string): Promise<DeliveryResponse>
  AssignDeliveryDriver(id: string, req: AssignDeliveryDriverRequest): Promise<DeliveryResponse>
  UpdateDeliveryStatus(id: string, req: UpdateDeliveryStatusRequest): Promise<DeliveryResponse>
  QuoteDelivery(req: DeliveryQuoteRequest): Promise<DeliveryQuoteResponse>
  ListDeliveryZones(
    page: number,
    pageSize: number,
    activeOnly: boolean | null,
  ): Promise<PaginatedDeliveryZonesResponse>
  CreateDeliveryZone(req: CreateDeliveryZoneRequest): Promise<DeliveryZoneResponse>
  UpdateDeliveryZone(id: string, req: UpdateDeliveryZoneRequest): Promise<DeliveryZoneResponse>
  DeleteDeliveryZone(id: string): Promise<void>
  GetSalesReport(params: SalesReportParams): Promise<SalesReportResponse>
  GetTopProductsReport(params: ReportRangeParams): Promise<TopProductsReportResponse>
  GetMarginsReport(params: ReportRangeParams): Promise<MarginsReportResponse>
  GetStockReport(from: string, to: string): Promise<StockReportResponse>
  RenderOrderReceiptHTML(orderId: string): Promise<string>
  PrintOrderESCPOS(orderId: string): Promise<void>
  ReconnectSSE(): Promise<void>
  GetSSEStatus(): Promise<SSEStatusPayload>
}

interface WailsRuntime {
  EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void
}

interface WailsWindow extends Window {
  go?: {
    main?: {
      App?: WailsGoApp
    }
  }
  runtime?: WailsRuntime
}

function getWailsApp(): WailsGoApp {
  const win = window as WailsWindow
  const app = win.go?.main?.App
  if (!app) {
    throw new Error(
      'Ponte nativa do Wails indisponível. Execute o aplicativo pelo runtime desktop (`wails dev` ou binário compilado).',
    )
  }
  return app
}

const wailsBridge: DesktopBridge = {
  login: (email, password) => getWailsApp().Login(email, password),
  logout: () => getWailsApp().Logout(),
  restoreSession: () => getWailsApp().RestoreSession(),
  getAPIBaseURL: () => getWailsApp().GetAPIBaseURL(),
  setAPIBaseURL: (baseURL) => getWailsApp().SetAPIBaseURL(baseURL),
  getPrinterConfig: () => getWailsApp().GetPrinterConfig(),
  savePrinterConfig: (cfg) => getWailsApp().SavePrinterConfig(cfg),
  testPrintESCPOS: () => getWailsApp().TestPrintESCPOS(),
  listOrders: (params = {}) => getWailsApp().ListOrders(params),
  getOrder: (id) => getWailsApp().GetOrder(id),
  createOrder: (req) => getWailsApp().CreateOrder(req),
  updateOrderStatus: (id, req) => getWailsApp().UpdateOrderStatus(id, req),
  cancelOrder: (id, req) => getWailsApp().CancelOrder(id, req),
  getStoreSettings: () => getWailsApp().GetStoreSettings(),
  updateStoreSettings: (req) => getWailsApp().UpdateStoreSettings(req),
  listUsers: (page = 1, pageSize = 50, role = '') => getWailsApp().ListUsers(page, pageSize, role),
  createUser: (req) => getWailsApp().CreateUser(req),
  updateUser: (id, req) => getWailsApp().UpdateUser(id, req),
  listCategories: (page = 1, pageSize = 100, activeOnly = null) =>
    getWailsApp().ListCategories(page, pageSize, activeOnly),
  createCategory: (req) => getWailsApp().CreateCategory(req),
  updateCategory: (id, req) => getWailsApp().UpdateCategory(id, req),
  deleteCategory: (id) => getWailsApp().DeleteCategory(id),
  listProducts: (page = 1, pageSize = 100, search = '', activeOnly = null) =>
    getWailsApp().ListProducts(page, pageSize, search, activeOnly),
  createProduct: (req) => getWailsApp().CreateProduct(req),
  updateProduct: (id, req) => getWailsApp().UpdateProduct(id, req),
  deleteProduct: (id) => getWailsApp().DeleteProduct(id),
  uploadProductImage: (productId, filename, base64Data) =>
    getWailsApp().UploadProductImage(productId, filename, base64Data),
  createProductVariant: (productId, req) => getWailsApp().CreateProductVariant(productId, req),
  updateProductVariant: (productId, variantId, req) =>
    getWailsApp().UpdateProductVariant(productId, variantId, req),
  deleteProductVariant: (productId, variantId) =>
    getWailsApp().DeleteProductVariant(productId, variantId),
  listSuppliers: (params = {}) => getWailsApp().ListSuppliers(params),
  createSupplier: (req) => getWailsApp().CreateSupplier(req),
  updateSupplier: (id, req) => getWailsApp().UpdateSupplier(id, req),
  deleteSupplier: (id) => getWailsApp().DeleteSupplier(id),
  listMaterials: (params = {}) => getWailsApp().ListMaterials(params),
  createMaterial: (req) => getWailsApp().CreateMaterial(req),
  updateMaterial: (id, req) => getWailsApp().UpdateMaterial(id, req),
  deleteMaterial: (id) => getWailsApp().DeleteMaterial(id),
  listRecipes: (page = 1, pageSize = 100, targetMarginBps = null) =>
    getWailsApp().ListRecipes(page, pageSize, targetMarginBps),
  getRecipe: (variantId, targetMarginBps = null) =>
    getWailsApp().GetRecipe(variantId, targetMarginBps),
  upsertRecipe: (variantId, req) => getWailsApp().UpsertRecipe(variantId, req),
  deleteRecipe: (variantId) => getWailsApp().DeleteRecipe(variantId),
  listProductionBatches: (params = {}) => getWailsApp().ListProductionBatches(params),
  createProductionBatch: (req) => getWailsApp().CreateProductionBatch(req),
  listStockMovements: (params = {}) => getWailsApp().ListStockMovements(params),
  createStockMovement: (req) => getWailsApp().CreateStockMovement(req),
  listStockAlerts: () => getWailsApp().ListStockAlerts(),
  listCustomers: (page = 1, pageSize = 20, search = '') =>
    getWailsApp().ListCustomers(page, pageSize, search),
  getCustomer: (id) => getWailsApp().GetCustomer(id),
  createCustomer: (req) => getWailsApp().CreateCustomer(req),
  updateCustomer: (id, req) => getWailsApp().UpdateCustomer(id, req),
  listCustomerOrders: (id, page = 1, pageSize = 10) =>
    getWailsApp().ListCustomerOrders(id, page, pageSize),
  anonymizeCustomer: (id) => getWailsApp().AnonymizeCustomer(id),
  listCustomerAddresses: (id) => getWailsApp().ListCustomerAddresses(id),
  createCustomerAddress: (customerId, req) => getWailsApp().CreateCustomerAddress(customerId, req),
  updateCustomerAddress: (customerId, addressId, req) =>
    getWailsApp().UpdateCustomerAddress(customerId, addressId, req),
  deleteCustomerAddress: (customerId, addressId) =>
    getWailsApp().DeleteCustomerAddress(customerId, addressId),
  listDeliveries: (params = {}) => getWailsApp().ListDeliveries(params),
  getDelivery: (id) => getWailsApp().GetDelivery(id),
  assignDeliveryDriver: (id, req) => getWailsApp().AssignDeliveryDriver(id, req),
  updateDeliveryStatus: (id, req) => getWailsApp().UpdateDeliveryStatus(id, req),
  quoteDelivery: (req) => getWailsApp().QuoteDelivery(req),
  listDeliveryZones: (page = 1, pageSize = 100, activeOnly = null) =>
    getWailsApp().ListDeliveryZones(page, pageSize, activeOnly),
  createDeliveryZone: (req) => getWailsApp().CreateDeliveryZone(req),
  updateDeliveryZone: (id, req) => getWailsApp().UpdateDeliveryZone(id, req),
  deleteDeliveryZone: (id) => getWailsApp().DeleteDeliveryZone(id),
  getSalesReport: (params = {}) => getWailsApp().GetSalesReport(params),
  getTopProductsReport: (params = {}) => getWailsApp().GetTopProductsReport(params),
  getMarginsReport: (params = {}) => getWailsApp().GetMarginsReport(params),
  getStockReport: (from = '', to = '') => getWailsApp().GetStockReport(from, to),
  renderOrderReceiptHTML: (orderId) => getWailsApp().RenderOrderReceiptHTML(orderId),
  printOrderESCPOS: (orderId) => getWailsApp().PrintOrderESCPOS(orderId),
  reconnectSSE: () => getWailsApp().ReconnectSSE(),
  getSSEStatus: () => getWailsApp().GetSSEStatus(),
  subscribe: (eventName, handler) => {
    const win = window as WailsWindow
    const eventsOn = win.runtime?.EventsOn
    if (!eventsOn) {
      return () => {}
    }
    return eventsOn(eventName, (payload: unknown) => {
      handler(payload as DesktopEventMap[typeof eventName])
    })
  },
}

let activeBridge: DesktopBridge = wailsBridge

/**
 * Retorna a instância ativa do bridge desktop (Wails nativo ou mock em testes).
 */
export function getDesktopBridge(): DesktopBridge {
  return activeBridge
}

/**
 * Permite injetar um bridge mockado em testes unitários/Vitest ou restaurar o padrão passando null.
 */
export function setDesktopBridge(customBridge: DesktopBridge | null): void {
  activeBridge = customBridge ?? wailsBridge
}
