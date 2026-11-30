import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { setDesktopBridge, type DesktopBridge, type LoginResponse } from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import LoginView from '@/views/LoginView.vue'

function makeTestRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', redirect: '/login' },
      { path: '/login', component: { template: '<div />' } },
      { path: '/orders', component: { template: '<div />' } },
      { path: '/kitchen', component: { template: '<div />' } },
      { path: '/deliveries', component: { template: '<div />' } },
    ],
  })
}

function createBridgeMock(): DesktopBridge {
  return {
    login: vi.fn<DesktopBridge['login']>(),
    logout: vi.fn<DesktopBridge['logout']>(),
    restoreSession: vi.fn<DesktopBridge['restoreSession']>(),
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
    getSSEStatus: vi
      .fn<DesktopBridge['getSSEStatus']>()
      .mockResolvedValue({ status: 'connected', attempt: 0 }),
    subscribe: vi.fn<DesktopBridge['subscribe']>().mockReturnValue(() => {}),
  }
}

describe('LoginView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('shows Zod validation errors for invalid email and short password without calling login', async () => {
    const bridge = createBridgeMock()
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    auth.initialized = true

    const router = makeTestRouter()
    const wrapper = mount(LoginView, {
      global: { plugins: [router] },
    })
    await flushPromises()

    await wrapper.find('#login-email').setValue('not-an-email')
    await wrapper.find('#login-password').setValue('123')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('Informe um e-mail válido')
    expect(wrapper.text()).toContain('A senha deve ter no mínimo 8 caracteres')
    expect(bridge.login).not.toHaveBeenCalled()
  })

  it('submits valid credentials, updates API URL when configured, and redirects by role', async () => {
    const bridge = createBridgeMock()
    const loginResp: LoginResponse = {
      access_token: 'jwt-1',
      refresh_token: 'rt-1',
      token_type: 'Bearer',
      expires_in: 900,
      user: {
        id: 'user-1',
        name: 'Carlos Cozinha',
        email: 'carlos@doceria.com',
        role: 'cozinha',
        active: true,
        created_at: '2026-11-29T10:00:00Z',
        updated_at: '2026-11-29T10:00:00Z',
      },
    }
    vi.mocked(bridge.login).mockResolvedValue(loginResp)
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    auth.initialized = true

    const router = makeTestRouter()
    const replaceSpy = vi.spyOn(router, 'replace')
    const wrapper = mount(LoginView, {
      global: { plugins: [router] },
    })
    await flushPromises()

    // Expand API server config and change URL
    const toggleBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('Configurar servidor da API'))
    expect(toggleBtn).toBeDefined()
    await toggleBtn!.trigger('click')
    await wrapper.find('#login-api-url').setValue('https://api.doceria.com')

    await wrapper.find('#login-email').setValue('carlos@doceria.com')
    await wrapper.find('#login-password').setValue('SenhaForte#123')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.setAPIBaseURL).toHaveBeenCalledWith('https://api.doceria.com')
    expect(bridge.login).toHaveBeenCalledWith('carlos@doceria.com', 'SenhaForte#123')
    expect(replaceSpy).toHaveBeenCalledWith('/kitchen')
  })

  it('displays API error banner when login fails', async () => {
    const bridge = createBridgeMock()
    vi.mocked(bridge.login).mockRejectedValue(
      new Error('INVALID_CREDENTIALS: E-mail ou senha inválidos'),
    )
    setDesktopBridge(bridge)

    const auth = useAuthStore()
    auth.initialized = true

    const router = makeTestRouter()
    const wrapper = mount(LoginView, {
      global: { plugins: [router] },
    })
    await flushPromises()

    await wrapper.find('#login-email').setValue('admin@doceria.com')
    await wrapper.find('#login-password').setValue('SenhaErrada#1')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const alert = wrapper.find('[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('INVALID_CREDENTIALS: E-mail ou senha inválidos')
  })
})
