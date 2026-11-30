import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type MarginsReportResponse,
  type SalesReportResponse,
  type StockReportResponse,
  type TopProductsReportResponse,
} from '@/api/bridge'
import { formatBRL, formatDateBR } from '@/utils/format'
import ReportsView from '@/views/ReportsView.vue'

function mustAt<T>(items: T[], index: number): T {
  const item = items[index]
  if (item === undefined) {
    throw new Error(`Expected element at index ${index}, got length ${items.length}`)
  }
  return item
}

function createBridgeMock(): DesktopBridge {
  return {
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
    subscribe: () => () => {},
  }
}

function makeSalesReport(overrides: Partial<SalesReportResponse> = {}): SalesReportResponse {
  return {
    period: { from: '2026-10-31', to: '2026-11-29', timezone: 'America/Sao_Paulo' },
    granularity: 'day',
    total_revenue_cents: 150000,
    subtotal_cents: 142000,
    delivery_fee_cents: 12000,
    discount_cents: 4000,
    order_count: 15,
    avg_ticket_cents: 10000,
    cancelled_count: 2,
    cancelled_total_cents: 9500,
    by_payment_method: [
      { payment_method: 'pix_online', order_count: 10, total_cents: 100000 },
      { payment_method: 'dinheiro_entrega', order_count: 5, total_cents: 50000 },
    ],
    by_origin: [
      { origin: 'web', order_count: 9, total_cents: 90000 },
      { origin: 'balcao', order_count: 6, total_cents: 60000 },
    ],
    series: [
      { date: '2026-11-28', order_count: 5, revenue_cents: 50000 },
      { date: '2026-11-29', order_count: 10, revenue_cents: 100000 },
    ],
    ...overrides,
  }
}

function makeTopProductsReport(): TopProductsReportResponse {
  return {
    period: { from: '2026-10-31', to: '2026-11-29', timezone: 'America/Sao_Paulo' },
    items: [
      {
        product_id: 'prod-1',
        product_variant_id: 'var-1',
        product_name: 'Torta de Limão',
        variant_name: 'Inteira',
        quantity_sold: 12,
        order_count: 10,
        revenue_cents: 96000,
      },
      {
        product_id: 'prod-2',
        product_variant_id: 'var-2',
        product_name: 'Brigadeiro Gourmet',
        variant_name: 'Caixa 12un',
        quantity_sold: 18,
        order_count: 9,
        revenue_cents: 54000,
      },
    ],
  }
}

function makeMarginsReport(): MarginsReportResponse {
  return {
    period: { from: '2026-10-31', to: '2026-11-29', timezone: 'America/Sao_Paulo' },
    revenue_cents: 142000,
    cost_cents: 81650,
    gross_profit_cents: 60350,
    margin_bps: 4250,
    margin_percent: '42.50',
    items: [
      {
        product_id: 'prod-1',
        product_variant_id: 'var-1',
        product_name: 'Torta de Limão',
        variant_name: 'Inteira',
        quantity_sold: 12,
        revenue_cents: 96000,
        cost_cents: 48000,
        gross_profit_cents: 48000,
        margin_bps: 5000,
        margin_percent: '50.00',
      },
    ],
  }
}

function makeStockReport(): StockReportResponse {
  return {
    period: { from: '2026-10-31', to: '2026-11-29', timezone: 'America/Sao_Paulo' },
    total_active_materials: 2,
    low_stock_materials_count: 1,
    total_material_valuation_cents: 45500,
    materials: [
      {
        id: 'mat-1',
        name: 'Farinha de Trigo',
        base_unit: 'g',
        current_milli: 2_500_000,
        reserved_milli: 0,
        available_milli: 2_500_000,
        min_milli: 1_000_000,
        valuation_cents: 15500,
        low_stock: false,
      },
      {
        id: 'mat-2',
        name: 'Baunilha Madagascar',
        base_unit: 'ml',
        current_milli: 150_000,
        reserved_milli: 0,
        available_milli: 150_000,
        min_milli: 300_000,
        valuation_cents: 30000,
        low_stock: true,
      },
    ],
    total_active_ready_variants: 4,
    low_stock_variants_count: 2,
    variants: [],
    purchase_spend_cents: 72000,
    loss_cost_cents: 3500,
    production_batches_count: 6,
    production_units_produced: 48,
    production_material_cost_cents: 29000,
  }
}

describe('ReportsView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-11-29T15:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('loads reports on mount and re-fetches with updated date range, granularity, and presets', async () => {
    const bridge = createBridgeMock()
    vi.mocked(bridge.getSalesReport).mockResolvedValue(makeSalesReport())
    vi.mocked(bridge.getTopProductsReport).mockResolvedValue(makeTopProductsReport())
    vi.mocked(bridge.getMarginsReport).mockResolvedValue(makeMarginsReport())
    vi.mocked(bridge.getStockReport).mockResolvedValue(makeStockReport())
    setDesktopBridge(bridge)

    const wrapper = mount(ReportsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.getSalesReport).toHaveBeenLastCalledWith({
      from: '2026-10-31',
      to: '2026-11-29',
      granularity: 'day',
    })
    expect(bridge.getTopProductsReport).toHaveBeenLastCalledWith({
      from: '2026-10-31',
      to: '2026-11-29',
      limit: 20,
    })
    expect(bridge.getMarginsReport).toHaveBeenLastCalledWith({
      from: '2026-10-31',
      to: '2026-11-29',
      limit: 20,
    })
    expect(bridge.getStockReport).toHaveBeenLastCalledWith('2026-10-31', '2026-11-29')

    // Change granularity to week
    await wrapper.find('select').setValue('week')
    await flushPromises()
    expect(bridge.getSalesReport).toHaveBeenLastCalledWith({
      from: '2026-10-31',
      to: '2026-11-29',
      granularity: 'week',
    })

    // Change date range inputs
    const dateInputs = wrapper.findAll('input[type="date"]')
    await mustAt(dateInputs, 0).setValue('2026-11-01')
    await flushPromises()
    await mustAt(dateInputs, 1).setValue('2026-11-15')
    await flushPromises()

    expect(bridge.getSalesReport).toHaveBeenLastCalledWith({
      from: '2026-11-01',
      to: '2026-11-15',
      granularity: 'week',
    })
    expect(bridge.getTopProductsReport).toHaveBeenLastCalledWith({
      from: '2026-11-01',
      to: '2026-11-15',
      limit: 20,
    })
    expect(bridge.getMarginsReport).toHaveBeenLastCalledWith({
      from: '2026-11-01',
      to: '2026-11-15',
      limit: 20,
    })
    expect(bridge.getStockReport).toHaveBeenLastCalledWith('2026-11-01', '2026-11-15')

    // Click 7 dias preset
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('7 dias'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.getSalesReport).toHaveBeenLastCalledWith({
      from: '2026-11-23',
      to: '2026-11-29',
      granularity: 'week',
    })
    expect(bridge.getStockReport).toHaveBeenLastCalledWith('2026-11-23', '2026-11-29')
  })

  it('renders KPI cards, sales chart bars, breakdowns, top products, basis-point margins, and stock valuation tabs', async () => {
    const bridge = createBridgeMock()
    vi.mocked(bridge.getSalesReport).mockResolvedValue(makeSalesReport())
    vi.mocked(bridge.getTopProductsReport).mockResolvedValue(makeTopProductsReport())
    vi.mocked(bridge.getMarginsReport).mockResolvedValue(makeMarginsReport())
    vi.mocked(bridge.getStockReport).mockResolvedValue(makeStockReport())
    setDesktopBridge(bridge)

    const wrapper = mount(ReportsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    // Sales KPI cards
    const salesText = wrapper.text()
    expect(salesText).toContain(formatBRL(150000))
    expect(salesText).toContain(formatBRL(12000))
    expect(salesText).toContain(formatBRL(4000))
    expect(salesText).toContain(formatBRL(10000))
    expect(salesText).toContain('15')
    expect(salesText).toContain(formatBRL(9500))

    // Sales chart bars & breakdown labels
    const bar1 = wrapper.find(`[title*="${formatDateBR('2026-11-28')}"]`)
    const bar2 = wrapper.find(`[title*="${formatDateBR('2026-11-29')}"]`)
    expect(bar1.exists()).toBe(true)
    expect(bar2.exists()).toBe(true)
    expect((bar1.element as HTMLElement).style.height).toBe('50%')
    expect((bar2.element as HTMLElement).style.height).toBe('100%')
    expect(salesText).toContain('Pix Online (10)')
    expect(salesText).toContain('Dinheiro na Entrega (5)')
    expect(salesText).toContain('Loja Online (9)')
    expect(salesText).toContain('Balcão (6)')

    // Top Produtos tab
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Top Produtos'))!
      .trigger('click')
    await flushPromises()

    const topText = wrapper.text()
    expect(topText).toContain('Torta de Limão')
    expect(topText).toContain('Inteira')
    expect(topText).toContain('12')
    expect(topText).toContain(formatBRL(96000))
    expect(topText).toContain('Brigadeiro Gourmet')
    expect(topText).toContain(formatBRL(54000))

    // Margens Reais tab (basis points formatted as pt-BR percentage)
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Margens Reais'))!
      .trigger('click')
    await flushPromises()

    const marginsText = wrapper.text()
    expect(marginsText).toContain(formatBRL(142000))
    expect(marginsText).toContain(formatBRL(81650))
    expect(marginsText).toContain(formatBRL(60350))
    expect(marginsText).toContain('42,50%')
    expect(marginsText).toContain('50.00%')

    // Estoque tab (stock valuation, alerts, production & material positions)
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Estoque'))!
      .trigger('click')
    await flushPromises()

    const stockText = wrapper.text()
    expect(stockText).toContain(formatBRL(45500))
    expect(stockText).toContain('1 / 2')
    expect(stockText).toContain(formatBRL(72000))
    expect(stockText).toContain(formatBRL(3500))
    expect(stockText).toContain('6 lotes (48')
    expect(stockText).toContain(formatBRL(29000))
    expect(stockText).toContain('Farinha de Trigo')
    expect(stockText).toContain('2,5 kg')
    expect(stockText).toContain('1 kg')
    expect(stockText).toContain('OK')
    expect(stockText).toContain('Baunilha Madagascar')
    expect(stockText).toContain('150 ml')
    expect(stockText).toContain('Baixo')
  })

  it('shows empty chart message when sales series is empty', async () => {
    const bridge = createBridgeMock()
    vi.mocked(bridge.getSalesReport).mockResolvedValue(makeSalesReport({ series: [] }))
    vi.mocked(bridge.getTopProductsReport).mockResolvedValue(makeTopProductsReport())
    vi.mocked(bridge.getMarginsReport).mockResolvedValue(makeMarginsReport())
    vi.mocked(bridge.getStockReport).mockResolvedValue(makeStockReport())
    setDesktopBridge(bridge)

    const wrapper = mount(ReportsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Sem vendas registradas neste período.')
  })
})
