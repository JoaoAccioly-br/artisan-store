import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type DesktopEventMap,
  type MaterialResponse,
  type ProductionBatchResponse,
  type ProductResponse,
  type RecipeResponse,
  type StockAlertsResponse,
  type StockMovementResponse,
  type SupplierResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import InventoryView from '@/views/InventoryView.vue'

function makeSupplier(overrides: Partial<SupplierResponse> = {}): SupplierResponse {
  return {
    id: 'sup-1',
    name: 'Cacau Sul Ltda',
    contact_name: 'Marcos',
    phone: '11999990000',
    email: 'vendas@cacausul.com',
    notes: '',
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeMaterial(overrides: Partial<MaterialResponse> = {}): MaterialResponse {
  return {
    id: 'mat-1',
    supplier_id: 'sup-1',
    name: 'Chocolate 70%',
    base_unit: 'g',
    current_stock_milli: 5000000,
    reserved_stock_milli: 0,
    available_stock_milli: 5000000,
    min_stock_milli: 1000000,
    avg_unit_cost_cents: 8,
    avg_unit_cost_micro_cents: 8000,
    low_stock: false,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeReadyProduct(overrides: Partial<ProductResponse> = {}): ProductResponse {
  return {
    id: 'prod-1',
    category_id: 'cat-1',
    name: 'Brigadeiro Tradicional',
    slug: 'brigadeiro-tradicional',
    description: '',
    image_url: null,
    service_type: 'pronta_entrega',
    prep_time_minutes: 0,
    active: true,
    available_online: true,
    featured: false,
    sort_order: 1,
    variants: [
      {
        id: 'var-1',
        product_id: 'prod-1',
        name: 'Caixa c/ 6',
        sku: 'BRIG-6',
        price_cents: 3200,
        current_stock: 10,
        reserved_stock: 0,
        available_stock: 10,
        min_stock: 5,
        sort_order: 0,
        active: true,
        created_at: '2026-11-29T10:00:00Z',
        updated_at: '2026-11-29T10:00:00Z',
      },
    ],
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeRecipe(overrides: Partial<RecipeResponse> = {}): RecipeResponse {
  return {
    id: 'rec-1',
    product_id: 'prod-1',
    product_name: 'Brigadeiro Tradicional',
    product_variant_id: 'var-1',
    variant_name: 'Caixa c/ 6',
    variant_price_cents: 3200,
    yield_units: 2,
    notes: '',
    batch_cost_cents: 1600,
    unit_cost_cents: 800,
    estimated_margin_cents: 2400,
    estimated_margin_bps: 7500,
    suggested_price_cents: null,
    items: [
      {
        id: 'ritem-1',
        material_id: 'mat-1',
        material_name: 'Chocolate 70%',
        base_unit: 'g',
        quantity_milli: 200000,
        avg_unit_cost_micro_cents: 8000,
        item_cost_cents: 1600,
        sort_order: 0,
      },
    ],
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function createBridgeMock() {
  const listeners = new Map<keyof DesktopEventMap, Set<(payload: unknown) => void>>()

  const bridge: DesktopBridge = {
    login: vi.fn<DesktopBridge['login']>(),
    logout: vi.fn<DesktopBridge['logout']>(),
    restoreSession: vi.fn<DesktopBridge['restoreSession']>(),
    getAPIBaseURL: vi.fn<DesktopBridge['getAPIBaseURL']>(),
    setAPIBaseURL: vi.fn<DesktopBridge['setAPIBaseURL']>(),
    getPrinterConfig: vi.fn<DesktopBridge['getPrinterConfig']>(),
    savePrinterConfig: vi.fn<DesktopBridge['savePrinterConfig']>(),
    testPrintESCPOS: vi.fn<DesktopBridge['testPrintESCPOS']>(),
    listOrders: vi.fn<DesktopBridge['listOrders']>(),
    getOrder: vi.fn<DesktopBridge['getOrder']>(),
    createOrder: vi.fn<DesktopBridge['createOrder']>(),
    updateOrderStatus: vi.fn<DesktopBridge['updateOrderStatus']>(),
    cancelOrder: vi.fn<DesktopBridge['cancelOrder']>(),
    getStoreSettings: vi.fn<DesktopBridge['getStoreSettings']>(),
    updateStoreSettings: vi.fn<DesktopBridge['updateStoreSettings']>(),
    listUsers: vi.fn<DesktopBridge['listUsers']>(),
    createUser: vi.fn<DesktopBridge['createUser']>(),
    updateUser: vi.fn<DesktopBridge['updateUser']>(),
    listCategories: vi.fn<DesktopBridge['listCategories']>(),
    createCategory: vi.fn<DesktopBridge['createCategory']>(),
    updateCategory: vi.fn<DesktopBridge['updateCategory']>(),
    deleteCategory: vi.fn<DesktopBridge['deleteCategory']>(),
    listProducts: vi.fn<DesktopBridge['listProducts']>(),
    createProduct: vi.fn<DesktopBridge['createProduct']>(),
    updateProduct: vi.fn<DesktopBridge['updateProduct']>(),
    deleteProduct: vi.fn<DesktopBridge['deleteProduct']>(),
    uploadProductImage: vi.fn<DesktopBridge['uploadProductImage']>(),
    createProductVariant: vi.fn<DesktopBridge['createProductVariant']>(),
    updateProductVariant: vi.fn<DesktopBridge['updateProductVariant']>(),
    deleteProductVariant: vi.fn<DesktopBridge['deleteProductVariant']>(),
    listSuppliers: vi.fn<DesktopBridge['listSuppliers']>(),
    createSupplier: vi.fn<DesktopBridge['createSupplier']>(),
    updateSupplier: vi.fn<DesktopBridge['updateSupplier']>(),
    deleteSupplier: vi.fn<DesktopBridge['deleteSupplier']>(),
    listMaterials: vi.fn<DesktopBridge['listMaterials']>(),
    createMaterial: vi.fn<DesktopBridge['createMaterial']>(),
    updateMaterial: vi.fn<DesktopBridge['updateMaterial']>(),
    deleteMaterial: vi.fn<DesktopBridge['deleteMaterial']>(),
    listRecipes: vi.fn<DesktopBridge['listRecipes']>(),
    getRecipe: vi.fn<DesktopBridge['getRecipe']>(),
    upsertRecipe: vi.fn<DesktopBridge['upsertRecipe']>(),
    deleteRecipe: vi.fn<DesktopBridge['deleteRecipe']>(),
    listProductionBatches: vi.fn<DesktopBridge['listProductionBatches']>(),
    createProductionBatch: vi.fn<DesktopBridge['createProductionBatch']>(),
    listStockMovements: vi.fn<DesktopBridge['listStockMovements']>(),
    createStockMovement: vi.fn<DesktopBridge['createStockMovement']>(),
    listStockAlerts: vi.fn<DesktopBridge['listStockAlerts']>(),
    listCustomers: vi.fn<DesktopBridge['listCustomers']>(),
    getCustomer: vi.fn<DesktopBridge['getCustomer']>(),
    createCustomer: vi.fn<DesktopBridge['createCustomer']>(),
    updateCustomer: vi.fn<DesktopBridge['updateCustomer']>(),
    listCustomerOrders: vi.fn<DesktopBridge['listCustomerOrders']>(),
    anonymizeCustomer: vi.fn<DesktopBridge['anonymizeCustomer']>(),
    listCustomerAddresses: vi.fn<DesktopBridge['listCustomerAddresses']>(),
    createCustomerAddress: vi.fn<DesktopBridge['createCustomerAddress']>(),
    updateCustomerAddress: vi.fn<DesktopBridge['updateCustomerAddress']>(),
    deleteCustomerAddress: vi.fn<DesktopBridge['deleteCustomerAddress']>(),
    listDeliveries: vi.fn<DesktopBridge['listDeliveries']>(),
    getDelivery: vi.fn<DesktopBridge['getDelivery']>(),
    assignDeliveryDriver: vi.fn<DesktopBridge['assignDeliveryDriver']>(),
    updateDeliveryStatus: vi.fn<DesktopBridge['updateDeliveryStatus']>(),
    quoteDelivery: vi.fn<DesktopBridge['quoteDelivery']>(),
    listDeliveryZones: vi.fn<DesktopBridge['listDeliveryZones']>(),
    createDeliveryZone: vi.fn<DesktopBridge['createDeliveryZone']>(),
    updateDeliveryZone: vi.fn<DesktopBridge['updateDeliveryZone']>(),
    deleteDeliveryZone: vi.fn<DesktopBridge['deleteDeliveryZone']>(),
    getSalesReport: vi.fn<DesktopBridge['getSalesReport']>(),
    getTopProductsReport: vi.fn<DesktopBridge['getTopProductsReport']>(),
    getMarginsReport: vi.fn<DesktopBridge['getMarginsReport']>(),
    getStockReport: vi.fn<DesktopBridge['getStockReport']>(),
    renderOrderReceiptHTML: vi.fn<DesktopBridge['renderOrderReceiptHTML']>(),
    printOrderESCPOS: vi.fn<DesktopBridge['printOrderESCPOS']>(),
    reconnectSSE: vi.fn<DesktopBridge['reconnectSSE']>(),
    getSSEStatus: vi.fn<DesktopBridge['getSSEStatus']>(),
    subscribe: (eventName, handler) => {
      const set = listeners.get(eventName) ?? new Set()
      const fn = handler as (payload: unknown) => void
      set.add(fn)
      listeners.set(eventName, set)
      return () => {
        set.delete(fn)
      }
    },
  }

  return { bridge }
}

function setupDefaultInventoryMocks(
  bridge: DesktopBridge,
  options: {
    alerts?: StockAlertsResponse
    materials?: MaterialResponse[]
    suppliers?: SupplierResponse[]
    movements?: StockMovementResponse[]
    batches?: ProductionBatchResponse[]
    products?: ProductResponse[]
  } = {},
): void {
  vi.mocked(bridge.listStockAlerts).mockResolvedValue(
    options.alerts ?? { materials: [], variants: [] },
  )
  vi.mocked(bridge.listMaterials).mockResolvedValue({
    data: options.materials ?? [makeMaterial()],
    meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
  })
  vi.mocked(bridge.listSuppliers).mockResolvedValue({
    data: options.suppliers ?? [makeSupplier()],
    meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
  })
  vi.mocked(bridge.listStockMovements).mockResolvedValue({
    data: options.movements ?? [],
    meta: { page: 1, page_size: 100, total_items: 0, total_pages: 1 },
  })
  vi.mocked(bridge.listProductionBatches).mockResolvedValue({
    data: options.batches ?? [],
    meta: { page: 1, page_size: 50, total_items: 0, total_pages: 1 },
  })
  vi.mocked(bridge.listProducts).mockResolvedValue({
    data: options.products ?? [makeReadyProduct()],
    meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
  })
}

function findFieldByLabel(
  container: VueWrapper | DOMWrapper<Element>,
  labelText: string,
  selector: 'input' | 'select',
): DOMWrapper<HTMLInputElement | HTMLSelectElement> {
  const fields = container.findAll(selector)
  const field = fields.find((el) => {
    const label = el.element.parentElement?.querySelector('label')
    const text = label?.textContent?.trim() ?? ''
    return text === labelText
  })
  if (!field) {
    throw new Error(`${selector} for label "${labelText}" not found`)
  }
  return field
}

function setAdminAuth(): void {
  const auth = useAuthStore()
  auth.user = {
    id: 'u-1',
    name: 'Admin',
    email: 'admin@doceria.com',
    role: 'admin',
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
  }
}

describe('InventoryView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('renders persistent low-stock alerts banner for materials and variants', async () => {
    const { bridge } = createBridgeMock()
    setupDefaultInventoryMocks(bridge, {
      alerts: {
        materials: [
          {
            target_type: 'material',
            target_id: 'mat-low',
            name: 'Manteiga Extra',
            unit: 'g',
            available: 500000,
            min_stock: 1000000,
          },
        ],
        variants: [
          {
            target_type: 'product_variant',
            target_id: 'var-low',
            name: 'Brigadeiro — Caixa c/ 6',
            unit: 'un',
            available: 2,
            min_stock: 5,
          },
        ],
      },
    })
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(InventoryView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('2 item(ns) com estoque abaixo ou igual ao mínimo')
    expect(wrapper.text()).toContain('Manteiga Extra: 500 g (mín. 1 kg)')
    expect(wrapper.text()).toContain('Brigadeiro — Caixa c/ 6: 2 un (mín. 5)')
    expect(bridge.listMaterials).toHaveBeenCalledWith({ page: 1, page_size: 100 })
    expect(bridge.listSuppliers).toHaveBeenCalledWith({ page: 1, page_size: 100 })
    expect(bridge.listProducts).toHaveBeenCalledWith(1, 100, '', true)
  })

  it('converts kg and L inputs to milli units when creating materials', async () => {
    const { bridge } = createBridgeMock()
    setupDefaultInventoryMocks(bridge)
    vi.mocked(bridge.createMaterial).mockResolvedValue(makeMaterial({ id: 'mat-2' }))
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(InventoryView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    // Create material in kg -> milli units
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Novo Material'))!
      .trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome do insumo', 'input').setValue('Açúcar Refinado')
    await findFieldByLabel(wrapper, 'Unidade', 'select').setValue('kg')
    await findFieldByLabel(wrapper, 'Estoque mínimo (kg)', 'input').setValue('1,5')
    await findFieldByLabel(wrapper, 'Saldo inicial (kg)', 'input').setValue('2.25')
    await findFieldByLabel(wrapper, 'Custo total inicial', 'input').setValue('R$ 15,00')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createMaterial).toHaveBeenCalledWith({
      name: 'Açúcar Refinado',
      supplier_id: null,
      unit: 'kg',
      min_stock_milli: 1500,
      initial_stock_milli: 2250,
      initial_total_cost_cents: 1500,
      active: true,
    })

    // Create material in L -> milli units
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Novo Material'))!
      .trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome do insumo', 'input').setValue('Creme de Leite Fresco')
    await findFieldByLabel(wrapper, 'Unidade', 'select').setValue('l')
    await findFieldByLabel(wrapper, 'Estoque mínimo (l)', 'input').setValue('0,75')
    await findFieldByLabel(wrapper, 'Saldo inicial (l)', 'input').setValue('3')
    await findFieldByLabel(wrapper, 'Custo total inicial', 'input').setValue('8400')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createMaterial).toHaveBeenLastCalledWith({
      name: 'Creme de Leite Fresco',
      supplier_id: null,
      unit: 'l',
      min_stock_milli: 750,
      initial_stock_milli: 3000,
      initial_total_cost_cents: 8400,
      active: true,
    })
  })

  it('submits entrada_compra stock movement with unit conversion to milli units', async () => {
    const { bridge } = createBridgeMock()
    const cream = makeMaterial({ id: 'mat-2', name: 'Creme de Leite', base_unit: 'ml' })
    setupDefaultInventoryMocks(bridge, {
      materials: [makeMaterial(), cream],
    })
    vi.mocked(bridge.createStockMovement).mockResolvedValue({
      movement: {
        id: 'mov-1',
        target_type: 'material',
        target_id: 'mat-2',
        movement_type: 'entrada_compra',
        quantity_delta: 3500000,
        balance_after: 8500000,
        unit_cost_cents: 25,
        total_cost_cents: 8900,
        reason: 'NF 9876',
        order_id: null,
        production_batch_id: null,
        created_by: 'u-1',
        created_by_name: 'Admin',
        created_at: '2026-11-29T15:00:00Z',
      },
      low_stock_alerts: [],
    })
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(InventoryView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Movimentações'))!
      .trigger('click')
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Registrar Movimentação'))!
      .trigger('click')
    await flushPromises()

    // Select liquid material -> updates unit options to L / ml and defaults unit to 'l'
    await findFieldByLabel(wrapper, 'Insumo', 'select').setValue('mat-2')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Quantidade (l)', 'input').setValue('3,5')
    await findFieldByLabel(wrapper, 'Valor total da compra', 'input').setValue('R$ 89,00')
    await findFieldByLabel(wrapper, 'Motivo / Nota fiscal', 'input').setValue('NF 9876')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createStockMovement).toHaveBeenCalledWith({
      target_type: 'material',
      target_id: 'mat-2',
      movement_type: 'entrada_compra',
      adjustment_direction: undefined,
      quantity: 3500,
      unit: 'l',
      total_cost_cents: 8900,
      reason: 'NF 9876',
    })
  })

  it('loads recipe preview and submits production batch via createProductionBatch', async () => {
    const { bridge } = createBridgeMock()
    setupDefaultInventoryMocks(bridge)
    vi.mocked(bridge.getRecipe).mockResolvedValue(makeRecipe())
    vi.mocked(bridge.createProductionBatch).mockResolvedValue({
      id: 'batch-1',
      product_id: 'prod-1',
      product_name: 'Brigadeiro Tradicional',
      product_variant_id: 'var-1',
      variant_name: 'Caixa c/ 6',
      quantity_produced: 10,
      total_material_cost_cents: 8000,
      notes: 'Fornada da manhã',
      produced_by: 'u-1',
      produced_by_name: 'Admin',
      low_stock_alerts: [],
      created_at: '2026-11-29T15:30:00Z',
    })
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(InventoryView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Lotes de Produção'))!
      .trigger('click')
    await flushPromises()

    const confirmBtnBefore = wrapper
      .findAll('button')
      .find((b) => b.text().includes('Confirmar Produção'))!
    expect((confirmBtnBefore.element as HTMLButtonElement).disabled).toBe(true)

    await findFieldByLabel(wrapper, 'Produto / Variante (Pronta Entrega)', 'select').setValue(
      'var-1',
    )
    await flushPromises()

    expect(bridge.getRecipe).toHaveBeenCalledWith('var-1', null)
    expect(wrapper.text()).toContain('Prévia de Consumo de Insumos')
    expect(wrapper.text()).toContain('Chocolate 70%')

    await findFieldByLabel(wrapper, 'Quantidade produzida (unidades)', 'input').setValue('10')
    await findFieldByLabel(wrapper, 'Observações (opcional)', 'input').setValue('Fornada da manhã')
    await flushPromises()

    // 200 g for 2 units -> 1000 g = 1 kg required for 10 units
    expect(wrapper.text()).toContain('1 kg / disp. 5 kg')

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.createProductionBatch).toHaveBeenCalledWith({
      product_variant_id: 'var-1',
      quantity_produced: 10,
      notes: 'Fornada da manhã',
    })
  })
})
