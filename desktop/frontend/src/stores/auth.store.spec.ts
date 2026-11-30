import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type DesktopEventMap,
  type LoginResponse,
  type UserResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'

function makeUser(role: UserRole = 'admin'): UserResponse {
  return {
    id: '0193309a-9e84-7654-8fe4-99dc0f612345',
    name: 'Maria Confeiteira',
    email: 'maria@doceria.com',
    role,
    active: true,
    created_at: '2026-11-29T12:00:00Z',
    updated_at: '2026-11-29T12:00:00Z',
  }
}

function createBridgeMock() {
  const listeners = new Map<keyof DesktopEventMap, Set<(payload: unknown) => void>>()

  const bridge: DesktopBridge = {
    login: vi.fn<DesktopBridge['login']>(),
    logout: vi.fn<DesktopBridge['logout']>().mockResolvedValue(undefined),
    restoreSession: vi.fn<DesktopBridge['restoreSession']>().mockResolvedValue(null),
    getAPIBaseURL: vi
      .fn<DesktopBridge['getAPIBaseURL']>()
      .mockResolvedValue('http://localhost:8080'),
    setAPIBaseURL: vi.fn<DesktopBridge['setAPIBaseURL']>().mockResolvedValue(undefined),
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

  function emit<K extends keyof DesktopEventMap>(eventName: K, payload: DesktopEventMap[K]): void {
    const set = listeners.get(eventName)
    if (!set) return
    for (const fn of set) {
      fn(payload)
    }
  }

  return { bridge, emit }
}

describe('useAuthStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('logs in, updates user state, and logs out cleanly', async () => {
    const { bridge } = createBridgeMock()
    const user = makeUser('atendente')
    const loginResp: LoginResponse = {
      access_token: 'acc',
      refresh_token: 'ref',
      token_type: 'Bearer',
      expires_in: 900,
      user,
    }
    vi.mocked(bridge.login).mockResolvedValue(loginResp)
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    const logged = await auth.login('maria@doceria.com', 'SenhaForte#123')

    expect(logged).toEqual(user)
    expect(auth.isAuthenticated).toBe(true)
    expect(auth.role).toBe('atendente')
    expect(auth.initialized).toBe(true)

    await auth.logout()
    expect(bridge.logout).toHaveBeenCalledOnce()
    expect(auth.isAuthenticated).toBe(false)
    expect(auth.user).toBeNull()
  })

  it('restores session from keyring and handles missing session', async () => {
    const { bridge } = createBridgeMock()
    const user = makeUser('admin')
    vi.mocked(bridge.getAPIBaseURL).mockResolvedValue('https://api.doceria.com')
    vi.mocked(bridge.restoreSession).mockResolvedValueOnce(user).mockResolvedValueOnce(null)
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    const ok = await auth.restoreSession()
    expect(ok).toBe(true)
    expect(auth.apiBaseURL).toBe('https://api.doceria.com')
    expect(auth.user).toEqual(user)

    const ok2 = await auth.restoreSession()
    expect(ok2).toBe(false)
    expect(auth.user).toBeNull()
  })

  it('computes RBAC permission helpers accurately for every role', async () => {
    const { bridge } = createBridgeMock()
    setDesktopBridge(bridge)
    const auth = useAuthStore()

    expect(auth.hasRole('admin')).toBe(false)
    expect(auth.canCreateOrder).toBe(false)

    auth.user = makeUser('cozinha')
    expect(auth.isAdmin).toBe(false)
    expect(auth.canCreateOrder).toBe(false)
    expect(auth.canAccessKitchen).toBe(true)
    expect(auth.canAccessInventory).toBe(true)
    expect(auth.canAccessRecipes).toBe(true)
    expect(auth.canAccessDeliveries).toBe(false)
    expect(auth.canAccessCustomers).toBe(false)
    expect(auth.canAccessSettings).toBe(false)

    auth.user = makeUser('entregador')
    expect(auth.canAccessDeliveries).toBe(true)
    expect(auth.canAccessKitchen).toBe(false)
    expect(auth.canCreateOrder).toBe(false)

    auth.user = makeUser('admin')
    expect(auth.isAdmin).toBe(true)
    expect(auth.canAccessSettings).toBe(true)
    expect(auth.canCreateOrder).toBe(true)
  })

  it('clears user, shows warning toast, and triggers redirect callback on session:expired', () => {
    const { bridge, emit } = createBridgeMock()
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    const ui = useUIStore()
    auth.user = makeUser('atendente')

    const onExpired = vi.fn()
    const unsub = auth.subscribeSessionEvents(onExpired)

    emit('session:expired', undefined)

    expect(auth.user).toBeNull()
    expect(auth.isAuthenticated).toBe(false)
    expect(onExpired).toHaveBeenCalledOnce()
    expect(ui.toasts.some((t) => t.type === 'warning' && t.title.includes('Sessão expirada'))).toBe(
      true,
    )

    unsub()
  })
})
