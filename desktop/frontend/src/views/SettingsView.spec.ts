import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DeliveryZoneResponse,
  type DesktopBridge,
  type StoreSettingsResponse,
  type UserResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { formatBRL } from '@/utils/format'
import SettingsView from '@/views/SettingsView.vue'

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

function makeStoreSettings(): StoreSettingsResponse {
  return {
    id: 'store-1',
    store_name: 'Artisan Store',
    description: 'Doceria artesanal',
    phone: '1133334444',
    whatsapp: '11999998888',
    email: 'contato@artisan.com',
    address_line: 'Rua das Flores, 100',
    opening_hours: {
      monday: { open: '09:00', close: '18:00', closed: false },
      tuesday: { open: '09:00', close: '18:00', closed: false },
      wednesday: { open: '09:00', close: '18:00', closed: false },
      thursday: { open: '09:00', close: '18:00', closed: false },
      friday: { open: '09:00', close: '19:00', closed: false },
      saturday: { open: '10:00', close: '16:00', closed: false },
      sunday: { open: '09:00', close: '14:00', closed: true },
    },
    accepted_payment_methods: ['pix_online', 'dinheiro_entrega'],
    manual_status: 'auto',
    allow_scheduling: true,
    pix_reservation_ttl_minutes: 15,
    auto_hide_out_of_stock: false,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
  }
}

function makeZones(): DeliveryZoneResponse[] {
  return [
    {
      id: 'zone-1',
      neighborhood: 'Centro',
      cep_start: '01000-000',
      cep_end: '01999-999',
      fee_cents: 800,
      estimated_minutes: 35,
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
  ]
}

function makeUsers(): UserResponse[] {
  return [
    {
      id: 'u-1',
      name: 'Admin Principal',
      email: 'admin@doceria.com',
      role: 'admin',
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
    {
      id: 'u-2',
      name: 'Maria Atendente',
      email: 'maria@doceria.com',
      role: 'atendente',
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
  ]
}

function setAuthRole(role: UserRole): void {
  const auth = useAuthStore()
  auth.user = {
    id: 'u-1',
    name: 'Usuário Atual',
    email: 'atual@doceria.com',
    role,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
  }
}

function setupDefaultBridge(bridge: DesktopBridge): void {
  vi.mocked(bridge.getStoreSettings).mockResolvedValue(makeStoreSettings())
  vi.mocked(bridge.listDeliveryZones).mockResolvedValue({
    data: makeZones(),
    meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
  })
  vi.mocked(bridge.getPrinterConfig).mockResolvedValue({
    mode: 'html',
    host: '192.168.0.50',
    port: 9100,
    paper_width: 80,
    store_name: 'Artisan Store',
  })
  vi.mocked(bridge.getAPIBaseURL).mockResolvedValue('http://localhost:8080')
  vi.mocked(bridge.listUsers).mockResolvedValue({
    data: makeUsers(),
    meta: { page: 1, page_size: 100, total_items: 2, total_pages: 1 },
  })
}

describe('SettingsView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('updates store settings, payment methods, and weekly opening hours for admin', async () => {
    const bridge = createBridgeMock()
    setupDefaultBridge(bridge)
    vi.mocked(bridge.updateStoreSettings).mockResolvedValue(makeStoreSettings())
    setDesktopBridge(bridge)
    setAuthRole('admin')

    const wrapper = mount(SettingsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    // Update store name, TTL, manual status, payment method, and Monday hours
    const inputs = wrapper.findAll('input')
    // Text/number inputs: [0] storeName, [1] phone, [2] whatsapp, [3] email, [4] address, [5] desc, [6] pixTtl
    await mustAt(inputs, 0).setValue('  Doceria Nova  ')
    await mustAt(inputs, 6).setValue('20')
    await wrapper.find('select').setValue('open')

    // Toggle Cartão na Entrega checkbox (find by label text)
    const labels = wrapper.findAll('label')
    const cartaoCheckbox = labels
      .find((l) => l.text().includes('Cartão na Entrega'))!
      .find('input[type="checkbox"]')
    await cartaoCheckbox.setValue(true)

    const autoHideCheckbox = labels
      .find((l) => l.text().includes('Ocultar esgotados'))!
      .find('input[type="checkbox"]')
    await autoHideCheckbox.setValue(true)

    // Update Monday opening time (first input[type="time"])
    const timeInputs = wrapper.findAll('input[type="time"]')
    await mustAt(timeInputs, 0).setValue('08:30')

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.updateStoreSettings).toHaveBeenCalledTimes(1)
    const payload = mustAt(vi.mocked(bridge.updateStoreSettings).mock.calls, 0)[0]
    expect(payload.store_name).toBe('Doceria Nova')
    expect(payload.manual_status).toBe('open')
    expect(payload.pix_reservation_ttl_minutes).toBe(20)
    expect(payload.auto_hide_out_of_stock).toBe(true)
    expect(payload.accepted_payment_methods).toEqual([
      'pix_online',
      'dinheiro_entrega',
      'cartao_entrega',
    ])
    expect(payload.opening_hours?.monday).toEqual({
      open: '08:30',
      close: '18:00',
      closed: false,
    })
  })

  it('performs delivery zones CRUD on Zonas de Entrega tab', async () => {
    const bridge = createBridgeMock()
    setupDefaultBridge(bridge)

    const createdZone: DeliveryZoneResponse = {
      id: 'zone-2',
      neighborhood: 'Moema',
      cep_start: '04000-000',
      cep_end: '04099-999',
      fee_cents: 1250,
      estimated_minutes: 45,
      active: true,
      created_at: '2026-11-29T11:00:00Z',
      updated_at: '2026-11-29T11:00:00Z',
    }
    vi.mocked(bridge.createDeliveryZone).mockResolvedValue(createdZone)
    vi.mocked(bridge.updateDeliveryZone).mockResolvedValue({
      ...createdZone,
      fee_cents: 1500,
    })
    vi.mocked(bridge.deleteDeliveryZone).mockResolvedValue(undefined)
    setDesktopBridge(bridge)
    setAuthRole('admin')

    const wrapper = mount(SettingsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Zonas de Entrega'))!
      .trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Centro')
    expect(wrapper.text()).toContain(formatBRL(800))
    expect(bridge.listDeliveryZones).toHaveBeenCalledWith(1, 100, null)

    // Create zone
    vi.mocked(bridge.listDeliveryZones).mockResolvedValueOnce({
      data: [...makeZones(), createdZone],
      meta: { page: 1, page_size: 100, total_items: 2, total_pages: 1 },
    })

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Nova Zona de Entrega'))!
      .trigger('click')
    await flushPromises()

    const zoneInputs = () => wrapper.findAll('[role="dialog"] form input')
    // [0] neighborhood, [1] cepStart, [2] cepEnd, [3] fee (CurrencyInput), [4] estimatedMin, [5] active checkbox
    await mustAt(zoneInputs(), 0).setValue('Moema')
    await mustAt(zoneInputs(), 1).setValue('04000-000')
    await mustAt(zoneInputs(), 2).setValue('04099-999')
    await mustAt(zoneInputs(), 3).setValue('1250')
    await mustAt(zoneInputs(), 4).setValue('45')
    await wrapper.find('[role="dialog"] form').trigger('submit')
    await flushPromises()

    expect(bridge.createDeliveryZone).toHaveBeenCalledWith({
      neighborhood: 'Moema',
      cep_start: '04000-000',
      cep_end: '04099-999',
      fee_cents: 1250,
      estimated_minutes: 45,
      active: true,
    })
    expect(wrapper.text()).toContain('Moema')

    // Edit zone-2 (second row)
    const rows = wrapper.findAll('tbody tr')
    const row2Buttons = mustAt(rows, 1).findAll('button')
    await mustAt(row2Buttons, 0).trigger('click')
    await flushPromises()

    await mustAt(zoneInputs(), 3).setValue('1500')
    await wrapper.find('[role="dialog"] form').trigger('submit')
    await flushPromises()

    expect(bridge.updateDeliveryZone).toHaveBeenCalledWith('zone-2', {
      neighborhood: 'Moema',
      cep_start: '04000-000',
      cep_end: '04099-999',
      fee_cents: 1500,
      estimated_minutes: 45,
      active: true,
    })

    // Delete zone-1 (first row)
    const firstRowButtons = mustAt(wrapper.findAll('tbody tr'), 0).findAll('button')
    await mustAt(firstRowButtons, 1).trigger('click')
    await flushPromises()

    expect(bridge.deleteDeliveryZone).toHaveBeenCalledWith('zone-1')
  })

  it('saves printer config + API URL and triggers testPrintESCPOS', async () => {
    const bridge = createBridgeMock()
    setupDefaultBridge(bridge)
    vi.mocked(bridge.savePrinterConfig).mockResolvedValue(undefined)
    vi.mocked(bridge.setAPIBaseURL).mockResolvedValue(undefined)
    vi.mocked(bridge.testPrintESCPOS).mockResolvedValue(undefined)
    setDesktopBridge(bridge)
    setAuthRole('admin')

    const wrapper = mount(SettingsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Impressora & Conexão'))!
      .trigger('click')
    await flushPromises()

    await wrapper.find('select').setValue('escpos')
    const inputs = wrapper.findAll('input')
    // [0] printerStoreName, [1] printerHost, [2] printerPort, [3] apiBaseUrl
    await mustAt(inputs, 0).setValue('Doceria Central')
    await mustAt(inputs, 1).setValue('10.0.0.42')
    await mustAt(inputs, 2).setValue('9101')
    await mustAt(inputs, 3).setValue('http://10.0.0.10:8080/')

    // Trigger test print
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Testar Impressão'))!
      .trigger('click')
    await flushPromises()
    expect(bridge.testPrintESCPOS).toHaveBeenCalledTimes(1)

    // Save printer config & API base URL
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.savePrinterConfig).toHaveBeenCalledWith({
      mode: 'escpos',
      host: '10.0.0.42',
      port: 9101,
      paper_width: 80,
      store_name: 'Doceria Central',
    })
    expect(bridge.setAPIBaseURL).toHaveBeenCalledWith('http://10.0.0.10:8080')
  })

  it('hides Users tab and disables store edits for non-admin, and allows admin to create/update users', async () => {
    const bridge = createBridgeMock()
    setupDefaultBridge(bridge)
    const createdUser: UserResponse = {
      id: 'u-3',
      name: 'João Cozinha',
      email: 'joao@doceria.com',
      role: 'cozinha',
      active: true,
      created_at: '2026-11-29T12:00:00Z',
      updated_at: '2026-11-29T12:00:00Z',
    }
    vi.mocked(bridge.createUser).mockResolvedValue(createdUser)
    vi.mocked(bridge.updateUser).mockResolvedValue({
      ...createdUser,
      name: 'João Chef',
      active: false,
    })
    setDesktopBridge(bridge)

    // 1. Non-admin (atendente): Users tab hidden, listUsers not called, store save hidden
    setAuthRole('atendente')
    const nonAdminWrapper = mount(SettingsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listUsers).not.toHaveBeenCalled()
    expect(nonAdminWrapper.findAll('button').some((b) => b.text().includes('Usuários'))).toBe(false)
    expect(
      nonAdminWrapper
        .findAll('button')
        .some((b) => b.text().includes('Salvar Configurações da Loja')),
    ).toBe(false)
    nonAdminWrapper.unmount()

    // 2. Admin: Users tab visible + create and update user
    setAuthRole('admin')
    const wrapper = mount(SettingsView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listUsers).toHaveBeenCalledWith(1, 100)
    const usersTabBtn = wrapper.findAll('button').find((b) => b.text().includes('Usuários'))
    expect(usersTabBtn?.exists()).toBe(true)
    await usersTabBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Maria Atendente')

    // Create user
    vi.mocked(bridge.listUsers).mockResolvedValueOnce({
      data: [...makeUsers(), createdUser],
      meta: { page: 1, page_size: 100, total_items: 3, total_pages: 1 },
    })

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Novo Usuário'))!
      .trigger('click')
    await flushPromises()

    const userInputs = () => wrapper.findAll('[role="dialog"] form input')
    // [0] name, [1] email, [2] password
    await mustAt(userInputs(), 0).setValue('João Cozinha')
    await mustAt(userInputs(), 1).setValue('joao@doceria.com')
    await wrapper.find('[role="dialog"] form select').setValue('cozinha')
    await mustAt(userInputs(), 2).setValue('senha1234')
    await wrapper.find('[role="dialog"] form').trigger('submit')
    await flushPromises()

    expect(bridge.createUser).toHaveBeenCalledWith({
      name: 'João Cozinha',
      email: 'joao@doceria.com',
      role: 'cozinha',
      password: 'senha1234',
    })
    expect(wrapper.text()).toContain('João Cozinha')

    // Edit user u-3 (3rd row)
    const userRows = wrapper.findAll('tbody tr')
    await mustAt(userRows, 2).find('button').trigger('click')
    await flushPromises()

    // [0] name, [1] password (optional), [2] active checkbox (email hidden when editing)
    await mustAt(userInputs(), 0).setValue('João Chef')
    await mustAt(userInputs(), 2).setValue(false)
    await wrapper.find('[role="dialog"] form').trigger('submit')
    await flushPromises()

    expect(bridge.updateUser).toHaveBeenCalledWith('u-3', {
      name: 'João Chef',
      role: 'cozinha',
      active: false,
      password: undefined,
    })
  })
})
