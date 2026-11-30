import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setDesktopBridge, type DesktopBridge, type OrderResponse } from '@/api/bridge'
import KitchenKDSView from '@/views/KitchenKDSView.vue'

function makeOrder(overrides: Partial<OrderResponse> = {}): OrderResponse {
  return {
    id: 'ord-1',
    order_number: 801,
    public_token: 'tok-801',
    origin: 'web',
    type: 'entrega',
    status: 'confirmado',
    payment_method: 'pix_online',
    payment_status: 'pago',
    subtotal_cents: 5500,
    delivery_fee_cents: 0,
    discount_cents: 0,
    total_cents: 5500,
    customer_name: 'Lucas Mendes',
    customer_phone: '11977776666',
    customer_email: 'lucas@exemplo.com',
    notes: 'Entregar sem tocar campainha',
    cancellation_reason: '',
    items: [
      {
        id: 'it-1',
        product_id: 'prod-1',
        product_variant_id: 'var-1',
        product_name: 'Bolo Red Velvet',
        variant_name: 'Aro 20cm',
        service_type: 'sob_encomenda',
        price_cents: 5500,
        unit_cost_snapshot_cents: 2200,
        quantity: 1,
        line_total_cents: 5500,
        notes: 'Sem nozes',
      },
    ],
    low_stock_alerts: [],
    created_at: '2026-11-29T14:00:00Z',
    updated_at: '2026-11-29T14:00:00Z',
    ...overrides,
  }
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
    subscribe: vi.fn<DesktopBridge['subscribe']>().mockReturnValue(() => {}),
  }
}

describe('KitchenKDSView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('filters to confirmado/em_preparo, highlights variants & notes, and advances via 1-click actions', async () => {
    const novoOrder = makeOrder({ id: 'ord-novo', order_number: 800, status: 'novo' })
    const confirmadoOrder = makeOrder({ id: 'ord-conf', order_number: 801, status: 'confirmado' })
    const prepOrder = makeOrder({
      id: 'ord-prep',
      order_number: 802,
      status: 'em_preparo',
      customer_name: 'Carla Dias',
      notes: '',
      items: [
        {
          id: 'it-2',
          product_id: 'prod-2',
          product_variant_id: 'var-2',
          product_name: 'Torta Holandesa',
          variant_name: 'Fatia Grande',
          service_type: 'pronta_entrega',
          price_cents: 1800,
          unit_cost_snapshot_cents: 600,
          quantity: 2,
          line_total_cents: 3600,
          notes: '',
        },
      ],
    })
    const prontoOrder = makeOrder({ id: 'ord-pronto', order_number: 803, status: 'pronto' })

    const bridge = createBridgeMock()
    vi.mocked(bridge.listOrders).mockResolvedValue({
      data: [novoOrder, confirmadoOrder, prepOrder, prontoOrder],
      meta: { page: 1, page_size: 100, total_items: 4, total_pages: 1 },
    })
    vi.mocked(bridge.updateOrderStatus)
      .mockResolvedValueOnce({ ...confirmadoOrder, status: 'em_preparo' })
      .mockResolvedValueOnce({ ...prepOrder, status: 'pronto' })
    setDesktopBridge(bridge)

    const wrapper = mount(KitchenKDSView)
    await flushPromises()

    // Only confirmado (#801) and em_preparo (#802) appear in KDS
    expect(wrapper.find('[data-kds-order-id="ord-novo"]').exists()).toBe(false)
    expect(wrapper.find('[data-kds-order-id="ord-pronto"]').exists()).toBe(false)

    const confCard = wrapper.find('[data-kds-order-id="ord-conf"]')
    expect(confCard.exists()).toBe(true)
    expect(confCard.text()).toContain('Bolo Red Velvet')
    expect(confCard.text()).toContain('(Aro 20cm)')
    expect(confCard.text()).toContain('OBS: Sem nozes')
    expect(confCard.text()).toContain('OBS DO PEDIDO: Entregar sem tocar campainha')

    // 1-click "Iniciar Preparo" on confirmado -> em_preparo
    await confCard.find('button').trigger('click')
    await flushPromises()
    expect(bridge.updateOrderStatus).toHaveBeenCalledWith('ord-conf', {
      status: 'em_preparo',
      mark_paid: undefined,
    })

    // 1-click "Marcar Pronto" on em_preparo -> pronto (removes card from KDS)
    const prepCard = wrapper.find('[data-kds-order-id="ord-prep"]')
    await prepCard.find('button').trigger('click')
    await flushPromises()
    expect(bridge.updateOrderStatus).toHaveBeenCalledWith('ord-prep', {
      status: 'pronto',
      mark_paid: undefined,
    })
    expect(wrapper.find('[data-kds-order-id="ord-prep"]').exists()).toBe(false)
  })
})
