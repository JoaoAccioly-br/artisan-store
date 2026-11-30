import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type DesktopEventMap,
  type OrderResponse,
} from '@/api/bridge'
import { useOrdersStore } from '@/stores/orders'
import { useRealtimeStore } from '@/stores/realtime'
import { useUIStore } from '@/stores/ui'
import * as soundModule from '@/utils/sound'

function makeOrder(overrides: Partial<OrderResponse> = {}): OrderResponse {
  return {
    id: 'order-1',
    order_number: 101,
    public_token: 'tok-1',
    origin: 'web',
    type: 'entrega',
    status: 'novo',
    payment_method: 'pix_online',
    payment_status: 'pendente',
    subtotal_cents: 3000,
    delivery_fee_cents: 500,
    discount_cents: 0,
    total_cents: 3500,
    customer_name: 'Ana Silva',
    customer_phone: '11999998888',
    customer_email: 'ana@exemplo.com',
    notes: '',
    cancellation_reason: '',
    items: [],
    low_stock_alerts: [],
    created_at: '2026-11-29T15:00:00Z',
    updated_at: '2026-11-29T15:00:00Z',
    ...overrides,
  }
}

function createRealtimeBridgeMock() {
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
    reconnectSSE: vi.fn<DesktopBridge['reconnectSSE']>().mockResolvedValue(undefined),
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

async function flushMicrotasks(): Promise<void> {
  await Promise.resolve()
  await Promise.resolve()
}

describe('useRealtimeStore', () => {
  beforeEach(() => {
    window.localStorage.clear()
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('tracks SSE status transitions and forwards reconnect', async () => {
    const { bridge, emit } = createRealtimeBridgeMock()
    setDesktopBridge(bridge)

    const realtime = useRealtimeStore()
    realtime.start()
    await flushMicrotasks()

    expect(realtime.status).toBe('connected')

    emit('sse:status', { status: 'reconnecting', attempt: 2, error: 'eof' })
    expect(realtime.status).toBe('reconnecting')
    expect(realtime.attempt).toBe(2)
    expect(realtime.lastError).toBe('eof')

    await realtime.reconnect()
    expect(bridge.reconnectSSE).toHaveBeenCalledOnce()

    realtime.stop()
  })

  it('handles order:created, order:updated, order:expired, stock:low and respects mute flag', async () => {
    const { bridge, emit } = createRealtimeBridgeMock()
    const createdOrder = makeOrder({ id: 'order-200', order_number: 200, status: 'novo' })
    vi.mocked(bridge.getOrder).mockResolvedValue(createdOrder)
    setDesktopBridge(bridge)

    const chimeSpy = vi.spyOn(soundModule, 'playNewOrderChime').mockImplementation(() => {})

    const realtime = useRealtimeStore()
    const ordersStore = useOrdersStore()
    const ui = useUIStore()

    realtime.start()
    await flushMicrotasks()

    // Unmuted -> chime plays on order:created
    emit('order:created', {
      order_id: 'order-200',
      order_number: 200,
      origin: 'web',
      type: 'entrega',
      status: 'novo',
      payment_method: 'pix_online',
      payment_status: 'pendente',
      total_cents: 3500,
      customer_name: 'Ana Silva',
      items_count: 1,
      created_at: '2026-11-29T15:00:00Z',
    })
    await flushMicrotasks()

    expect(ordersStore.orders).toHaveLength(1)
    expect(ordersStore.orders[0]?.order_number).toBe(200)
    expect(chimeSpy).toHaveBeenCalledTimes(1)

    // Muted -> chime does NOT play
    ui.muted = true
    emit('order:created', {
      order_id: 'order-200',
      order_number: 200,
      origin: 'web',
      type: 'entrega',
      status: 'novo',
      payment_method: 'pix_online',
      payment_status: 'pendente',
      total_cents: 3500,
      customer_name: 'Ana Silva',
      items_count: 1,
      created_at: '2026-11-29T15:00:00Z',
    })
    await flushMicrotasks()
    expect(chimeSpy).toHaveBeenCalledTimes(1)

    // order:updated mutates existing order status & payment_status
    emit('order:updated', {
      order_id: 'order-200',
      order_number: 200,
      previous_status: 'novo',
      status: 'confirmado',
      payment_status: 'pago',
      updated_at: '2026-11-29T15:02:00Z',
    })
    await flushMicrotasks()
    expect(ordersStore.orders[0]?.status).toBe('confirmado')
    expect(ordersStore.orders[0]?.payment_status).toBe('pago')

    // order:expired cancels order and drops it from activeKanbanOrders
    emit('order:expired', {
      order_id: 'order-200',
      order_number: 200,
      status: 'cancelado',
      payment_status: 'expirado',
      expired_at: '2026-11-29T15:15:00Z',
    })
    expect(ordersStore.orders[0]?.status).toBe('cancelado')
    expect(ordersStore.activeKanbanOrders).toHaveLength(0)

    // stock:low deduplicates alerts by target_type + target_id
    emit('stock:low', {
      alerts: [
        {
          target_type: 'material',
          target_id: 'mat-1',
          name: 'Chocolate Belga',
          unit: 'g',
          available: 100,
          min_stock: 500,
        },
      ],
    })
    emit('stock:low', {
      alerts: [
        {
          target_type: 'material',
          target_id: 'mat-1',
          name: 'Chocolate Belga',
          unit: 'g',
          available: 50,
          min_stock: 500,
        },
      ],
    })
    expect(realtime.lowStockCount).toBe(1)
    expect(realtime.lowStockAlerts[0]?.available).toBe(50)

    realtime.clearAlerts()
    expect(realtime.lowStockCount).toBe(0)
  })
})
