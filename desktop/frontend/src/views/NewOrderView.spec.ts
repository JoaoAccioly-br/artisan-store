import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import {
  setDesktopBridge,
  type DesktopBridge,
  type OrderResponse,
  type ProductResponse,
} from '@/api/bridge'
import NewOrderView from '@/views/NewOrderView.vue'

function makeTestRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', redirect: '/orders/new' },
      { path: '/orders/new', component: { template: '<div />' } },
      { path: '/orders', component: { template: '<div />' } },
    ],
  })
}

function makeProduct(): ProductResponse {
  return {
    id: 'prod-1',
    category_id: 'cat-1',
    name: 'Brigadeiro Belga',
    slug: 'brigadeiro-belga',
    description: 'Chocolate meio amargo',
    service_type: 'pronta_entrega',
    prep_time_minutes: 0,
    active: true,
    available_online: true,
    featured: false,
    sort_order: 1,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    variants: [
      {
        id: 'var-1',
        product_id: 'prod-1',
        name: 'Caixa com 6',
        sku: 'BRIG-6',
        price_cents: 2990,
        current_stock: 10,
        reserved_stock: 0,
        available_stock: 5,
        min_stock: 2,
        sort_order: 1,
        active: true,
        created_at: '2026-11-29T10:00:00Z',
        updated_at: '2026-11-29T10:00:00Z',
      },
    ],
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
    listCategories: vi.fn<DesktopBridge['listCategories']>().mockResolvedValue({
      data: [
        {
          id: 'cat-1',
          name: 'Brigadeiros',
          slug: 'brigadeiros',
          sort_order: 1,
          active: true,
          created_at: '2026-11-29T10:00:00Z',
          updated_at: '2026-11-29T10:00:00Z',
        },
      ],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    }),
    createCategory: vi.fn<DesktopBridge['createCategory']>(),
    updateCategory: vi.fn<DesktopBridge['updateCategory']>(),
    deleteCategory: vi.fn<DesktopBridge['deleteCategory']>(),
    listProducts: vi.fn<DesktopBridge['listProducts']>().mockResolvedValue({
      data: [makeProduct()],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    }),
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
    quoteDelivery: vi.fn<DesktopBridge['quoteDelivery']>().mockResolvedValue({
      zone_id: 'zone-1',
      neighborhood: 'Centro',
      fee_cents: 800,
      estimated_minutes: 35,
    }),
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

describe('NewOrderView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('adds variants, quotes delivery, computes integer cents totals/change, validates change >= total, and submits', async () => {
    const bridge = createBridgeMock()
    const createdOrder: OrderResponse = {
      id: 'ord-created',
      order_number: 777,
      public_token: 'tok-777',
      origin: 'balcao',
      type: 'entrega',
      status: 'novo',
      payment_method: 'dinheiro_entrega',
      payment_status: 'pendente',
      subtotal_cents: 5980,
      delivery_fee_cents: 800,
      discount_cents: 500,
      total_cents: 6280,
      change_for_cents: 10000,
      customer_name: 'Maria',
      customer_phone: '',
      customer_email: '',
      notes: '',
      cancellation_reason: '',
      items: [],
      low_stock_alerts: [],
      created_at: '2026-11-29T15:00:00Z',
      updated_at: '2026-11-29T15:00:00Z',
    }
    vi.mocked(bridge.createOrder).mockResolvedValue(createdOrder)
    setDesktopBridge(bridge)

    const router = makeTestRouter()
    const pushSpy = vi.spyOn(router, 'push')
    const wrapper = mount(NewOrderView, {
      global: { plugins: [router] },
    })
    await flushPromises()

    // Add variant twice -> 2 x 2990 = 5980 (R$ 59,80)
    const variantBtn = wrapper.find('[data-variant-id="var-1"]')
    await variantBtn.trigger('click')
    await variantBtn.trigger('click')
    expect(wrapper.text()).toContain('R$ 59,80')

    // Switch order type to Entrega
    await wrapper
      .findAll('button')
      .find((b) => b.text().trim() === 'Entrega')!
      .trigger('click')

    // Fill delivery address fields and quote delivery fee (800 cents = R$ 8,00)
    const inputs = wrapper.findAll('input')
    const setByPlaceholder = async (placeholder: string, val: string) => {
      const inp = inputs.find((i) => i.attributes('placeholder') === placeholder)
      expect(inp).toBeDefined()
      await inp!.setValue(val)
    }

    await setByPlaceholder('Rua das Flores', 'Rua Paulista')
    await setByPlaceholder('123', '500')
    await setByPlaceholder('Centro', 'Centro')
    await setByPlaceholder('01001-000', '01001-000')

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Calcular Frete'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.quoteDelivery).toHaveBeenCalledWith({
      zip_code: '01001-000',
      neighborhood: 'Centro',
    })
    expect(wrapper.text()).toContain('Zona: Centro')

    // Apply R$ 5,00 discount -> 5980 + 800 - 500 = 6280 (R$ 62,80)
    await wrapper.find('#discount-input').setValue('500')
    expect(wrapper.text()).toContain('R$ 62,80')

    // Select Dinheiro na Entrega and enter invalid change < total (5000 < 6280)
    const selects = wrapper.findAll('select')
    await selects[1]!.setValue('dinheiro_entrega')
    await wrapper.find('#change-for-input').setValue('5000')

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Finalizar Pedido'))!
      .trigger('click')
    await flushPromises()

    expect(wrapper.find('[role="alert"]').text()).toContain(
      'O valor para troco deve ser maior ou igual ao total do pedido.',
    )
    expect(bridge.createOrder).not.toHaveBeenCalled()

    // Enter valid change R$ 100,00 -> troco R$ 37,20
    await wrapper.find('#change-for-input').setValue('10000')
    expect(wrapper.text()).toContain('Troco a devolver: R$ 37,20')

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Finalizar Pedido'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.createOrder).toHaveBeenCalledWith(
      expect.objectContaining({
        origin: 'balcao',
        type: 'entrega',
        payment_method: 'dinheiro_entrega',
        change_for_cents: 10000,
        delivery_fee_cents: 800,
        discount_cents: 500,
        items: [{ product_variant_id: 'var-1', quantity: 2, notes: undefined }],
      }),
    )
    expect(pushSpy).toHaveBeenCalledWith('/orders')
  })
})
