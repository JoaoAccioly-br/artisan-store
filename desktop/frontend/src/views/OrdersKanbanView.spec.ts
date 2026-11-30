import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type DesktopEventMap,
  type OrderResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useRealtimeStore } from '@/stores/realtime'
import OrdersKanbanView from '@/views/OrdersKanbanView.vue'

function makeOrder(overrides: Partial<OrderResponse> = {}): OrderResponse {
  return {
    id: 'ord-1',
    order_number: 501,
    public_token: 'tok-501',
    origin: 'web',
    type: 'entrega',
    status: 'novo',
    payment_method: 'pix_online',
    payment_status: 'pago',
    subtotal_cents: 4000,
    delivery_fee_cents: 800,
    discount_cents: 0,
    total_cents: 4800,
    customer_name: 'Beatriz Lima',
    customer_phone: '11988887777',
    customer_email: 'bia@exemplo.com',
    notes: 'Sem cobertura extra',
    cancellation_reason: '',
    items: [
      {
        id: 'item-1',
        product_id: 'prod-1',
        product_variant_id: 'var-1',
        product_name: 'Torta de Limão',
        variant_name: 'Inteira',
        service_type: 'pronta_entrega',
        price_cents: 4000,
        unit_cost_snapshot_cents: 1500,
        quantity: 1,
        line_total_cents: 4000,
        notes: '',
      },
    ],
    low_stock_alerts: [],
    created_at: '2026-11-29T15:00:00Z',
    updated_at: '2026-11-29T15:00:00Z',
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
    getPrinterConfig: vi.fn<DesktopBridge['getPrinterConfig']>().mockResolvedValue({
      mode: 'html',
      host: '192.168.0.50',
      port: 9100,
      paper_width: 80,
      store_name: 'Artisan Store',
    }),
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
    renderOrderReceiptHTML: vi
      .fn<DesktopBridge['renderOrderReceiptHTML']>()
      .mockResolvedValue('<html><body>PEDIDO #501</body></html>'),
    printOrderESCPOS: vi.fn<DesktopBridge['printOrderESCPOS']>().mockResolvedValue(undefined),
    reconnectSSE: vi.fn<DesktopBridge['reconnectSSE']>(),
    getSSEStatus: vi
      .fn<DesktopBridge['getSSEStatus']>()
      .mockResolvedValue({ status: 'connected', attempt: 0 }),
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

  function emit<K extends keyof DesktopEventMap>(eventName: K, payload: DesktopEventMap[K]): void {
    const set = listeners.get(eventName)
    if (!set) return
    for (const fn of set) {
      fn(payload)
    }
  }

  return { bridge, emit }
}

describe('OrdersKanbanView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('renders all 5 columns, reacts live to SSE events, opens drawer, and advances status', async () => {
    const order1 = makeOrder({ id: 'ord-1', order_number: 501, status: 'novo' })
    const order2 = makeOrder({
      id: 'ord-2',
      order_number: 502,
      status: 'confirmado',
      customer_name: 'Pedro Alves',
    })

    const { bridge, emit } = createBridgeMock()
    vi.mocked(bridge.listOrders).mockResolvedValue({
      data: [order1],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.getOrder).mockImplementation(async (id) => (id === 'ord-2' ? order2 : order1))
    vi.mocked(bridge.updateOrderStatus).mockResolvedValue({
      ...order1,
      status: 'confirmado',
    })
    setDesktopBridge(bridge)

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
    const realtime = useRealtimeStore()
    realtime.start()

    const wrapper = mount(OrdersKanbanView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-column="novo"]').text()).toContain('#501')
    expect(wrapper.find('[data-column="confirmado"]').exists()).toBe(true)
    expect(wrapper.find('[data-column="em_preparo"]').exists()).toBe(true)
    expect(wrapper.find('[data-column="pronto"]').exists()).toBe(true)
    expect(wrapper.find('[data-column="saiu_para_entrega"]').exists()).toBe(true)

    // Live SSE order:created adds #502 to Confirmado column
    emit('order:created', {
      order_id: 'ord-2',
      order_number: 502,
      origin: 'balcao',
      type: 'retirada',
      status: 'confirmado',
      payment_method: 'pagamento_retirada',
      payment_status: 'pendente',
      total_cents: 4800,
      customer_name: 'Pedro Alves',
      items_count: 1,
      created_at: '2026-11-29T15:05:00Z',
    })
    await flushPromises()
    expect(wrapper.find('[data-column="confirmado"]').text()).toContain('#502')

    // Click card #501 to open drawer and advance status to confirmado
    await wrapper.find('[data-order-id="ord-1"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Confirmar Pedido')

    const confirmBtn = wrapper.findAll('button').find((b) => b.text().includes('Confirmar Pedido'))
    await confirmBtn!.trigger('click')
    await flushPromises()

    expect(bridge.updateOrderStatus).toHaveBeenCalledWith('ord-1', {
      status: 'confirmado',
      mark_paid: undefined,
    })
    expect(wrapper.find('[data-column="confirmado"]').text()).toContain('#501')

    realtime.stop()
  })

  it('enforces restock/loss cancel rules and opens 80mm receipt print modal', async () => {
    const novoOrder = makeOrder({ id: 'ord-novo', order_number: 601, status: 'novo' })
    const confirmadoOrder = makeOrder({
      id: 'ord-conf',
      order_number: 602,
      status: 'confirmado',
    })
    const prepOrder = makeOrder({ id: 'ord-prep', order_number: 603, status: 'em_preparo' })

    const { bridge } = createBridgeMock()
    vi.mocked(bridge.listOrders).mockResolvedValue({
      data: [novoOrder, confirmadoOrder, prepOrder],
      meta: { page: 1, page_size: 100, total_items: 3, total_pages: 1 },
    })
    vi.mocked(bridge.getOrder).mockImplementation(async (id) => {
      if (id === 'ord-conf') return confirmadoOrder
      if (id === 'ord-prep') return prepOrder
      return novoOrder
    })
    vi.mocked(bridge.cancelOrder).mockImplementation(async (id) => ({
      ...(id === 'ord-prep' ? prepOrder : confirmadoOrder),
      status: 'cancelado',
    }))
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    auth.user = {
      id: 'u-1',
      name: 'Atendente',
      email: 'atendente@doceria.com',
      role: 'atendente',
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    }

    const wrapper = mount(OrdersKanbanView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    // 1. Open 80mm receipt print modal directly from card button
    const printBtn = wrapper.find(
      '[data-order-id="ord-novo"] button[aria-label="Imprimir comanda"]',
    )
    await printBtn.trigger('click')
    await flushPromises()

    expect(bridge.renderOrderReceiptHTML).toHaveBeenCalledWith('ord-novo')
    expect(wrapper.text()).toContain('Comanda 80mm — Pedido #601')

    // Close modal
    const closeModalBtn = wrapper.find('button[aria-label="Fechar"]')
    await closeModalBtn.trigger('click')
    await flushPromises()

    // 2. Confirmado order: restock allowed, loss radio disabled
    await wrapper.find('[data-order-id="ord-conf"]').trigger('click')
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Cancelar'))!
      .trigger('click')
    await flushPromises()

    const lossRadioConf = wrapper.find('input[type="radio"][value="loss"]')
    expect((lossRadioConf.element as HTMLInputElement).disabled).toBe(true)

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Confirmar cancelamento'))!
      .trigger('click')
    await flushPromises()
    expect(bridge.cancelOrder).toHaveBeenCalledWith('ord-conf', {
      reason: undefined,
      stock_action: 'restock',
    })

    // 3. Em Preparo order: loss radio enabled and selectable
    await wrapper.find('[data-order-id="ord-prep"]').trigger('click')
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Cancelar'))!
      .trigger('click')
    await flushPromises()

    const lossRadioPrep = wrapper.find('input[type="radio"][value="loss"]')
    expect((lossRadioPrep.element as HTMLInputElement).disabled).toBe(false)
    await lossRadioPrep.setValue(true)
    await wrapper.find('textarea').setValue('Bolo queimou')
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Confirmar cancelamento'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.cancelOrder).toHaveBeenCalledWith('ord-prep', {
      reason: 'Bolo queimou',
      stock_action: 'loss',
    })
  })
})
