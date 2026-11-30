import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type CustomerAddressResponse,
  type CustomerDetailResponse,
  type CustomerResponse,
  type DesktopBridge,
  type DesktopEventMap,
  type OrderResponse,
  type PaginatedCustomersResponse,
  type PaginatedOrdersResponse,
  type UserResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import CustomersView from '@/views/CustomersView.vue'

function makeUser(role: UserRole = 'admin'): UserResponse {
  return {
    id: 'u-1',
    name: 'Usuário',
    email: 'user@doceria.com',
    role,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
  }
}

function makeCustomer(overrides: Partial<CustomerResponse> = {}): CustomerResponse {
  return {
    id: 'cust-1',
    name: 'Ana Paula',
    phone: '11999998888',
    email: 'ana@exemplo.com',
    notes: 'Prefere entrega pela manhã',
    anonymized_at: null,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeAddress(overrides: Partial<CustomerAddressResponse> = {}): CustomerAddressResponse {
  return {
    id: 'addr-1',
    customer_id: 'cust-1',
    street: 'Rua das Flores',
    number: '123',
    complement: 'Apto 42',
    neighborhood: 'Centro',
    city: 'São Paulo',
    state: 'SP',
    zip_code: '01001-000',
    reference: 'Portão azul',
    is_default: false,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeCustomerDetail(
  overrides: Partial<CustomerDetailResponse> = {},
): CustomerDetailResponse {
  return {
    ...makeCustomer(),
    addresses: [makeAddress({ is_default: true })],
    ...overrides,
  }
}

function makeOrder(overrides: Partial<OrderResponse> = {}): OrderResponse {
  return {
    id: 'ord-1',
    order_number: 501,
    public_token: 'tok-501',
    origin: 'web',
    type: 'entrega',
    status: 'entregue',
    payment_method: 'pix_online',
    payment_status: 'pago',
    subtotal_cents: 4000,
    delivery_fee_cents: 800,
    discount_cents: 0,
    total_cents: 4800,
    customer_name: 'Ana Paula',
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

function customersPage(
  data: CustomerResponse[],
  page = 1,
  totalPages = 1,
): PaginatedCustomersResponse {
  return {
    data,
    meta: { page, page_size: 20, total_items: data.length, total_pages: totalPages },
  }
}

function ordersPage(data: OrderResponse[], page = 1, totalPages = 1): PaginatedOrdersResponse {
  return {
    data,
    meta: { page, page_size: 5, total_items: data.length, total_pages: totalPages },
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

function findButton(wrapper: VueWrapper, text: string) {
  return wrapper.findAll('button').find((b) => b.text().includes(text))
}

function findInputByLabel(wrapper: VueWrapper, label: string): DOMWrapper<HTMLInputElement> {
  const input = wrapper.findAll('input').find((inp) => {
    const parentLabel = inp.element.parentElement?.querySelector('label')
    return parentLabel?.textContent?.trim() === label
  })
  if (!input) throw new Error(`Input with label "${label}" not found`)
  return input
}

async function mountView(
  role: UserRole = 'admin',
  customers: CustomerResponse[] = [makeCustomer()],
  detail: CustomerDetailResponse = makeCustomerDetail(),
  orders: OrderResponse[] = [makeOrder()],
): Promise<{ wrapper: VueWrapper; bridge: DesktopBridge }> {
  const { bridge } = createBridgeMock()
  vi.mocked(bridge.listCustomers).mockResolvedValue(customersPage(customers))
  vi.mocked(bridge.getCustomer).mockResolvedValue(detail)
  vi.mocked(bridge.listCustomerOrders).mockResolvedValue(ordersPage(orders))
  vi.mocked(bridge.createCustomer).mockResolvedValue(makeCustomer({ id: 'cust-2' }))
  vi.mocked(bridge.updateCustomer).mockResolvedValue(makeCustomer())
  vi.mocked(bridge.createCustomerAddress).mockResolvedValue(makeAddress({ id: 'addr-2' }))
  vi.mocked(bridge.updateCustomerAddress).mockResolvedValue(makeAddress())
  vi.mocked(bridge.deleteCustomerAddress).mockResolvedValue(undefined)
  vi.mocked(bridge.anonymizeCustomer).mockResolvedValue(
    makeCustomer({ name: 'Anonimizado', anonymized_at: '2026-11-29T18:00:00Z' }),
  )
  setDesktopBridge(bridge)

  useAuthStore().user = makeUser(role)
  const wrapper = mount(CustomersView, { global: { stubs: { Teleport: true } } })
  await flushPromises()
  return { wrapper, bridge }
}

describe('CustomersView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('loads customers on mount and passes trimmed search query to listCustomers', async () => {
    const { wrapper, bridge } = await mountView('admin', [makeCustomer()])

    expect(bridge.listCustomers).toHaveBeenCalledWith(1, 20, '')
    expect(wrapper.text()).toContain('Ana Paula')
    expect(wrapper.text()).toContain('11999998888')
    expect(wrapper.text()).toContain('Ativo')

    await findInputByLabel(wrapper, 'Buscar cliente').setValue('  ana@exemplo.com  ')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.listCustomers).toHaveBeenLastCalledWith(1, 20, 'ana@exemplo.com')
  })

  it('creates and edits a customer and validates non-empty name', async () => {
    const { wrapper, bridge } = await mountView('atendente', [makeCustomer()])

    // Open create modal & submit blank -> warning toast, no bridge call
    await findButton(wrapper, 'Novo Cliente')!.trigger('click')
    await flushPromises()
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()
    expect(bridge.createCustomer).not.toHaveBeenCalled()
    expect(useUIStore().toasts.some((t) => t.title === 'Informe o nome do cliente')).toBe(true)

    // Create with valid data
    await findInputByLabel(wrapper, 'Nome completo').setValue('  Bruno Silva  ')
    await findInputByLabel(wrapper, 'Telefone / WhatsApp').setValue('11912345678')
    await findInputByLabel(wrapper, 'E-mail').setValue('bruno@exemplo.com')
    await findInputByLabel(wrapper, 'Observações').setValue('Sem glúten')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createCustomer).toHaveBeenCalledWith({
      name: 'Bruno Silva',
      phone: '11912345678',
      email: 'bruno@exemplo.com',
      notes: 'Sem glúten',
    })

    // Edit from drawer
    await findButton(wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()
    await findButton(wrapper, 'Editar Dados')!.trigger('click')
    await flushPromises()
    await findInputByLabel(wrapper, 'Nome completo').setValue('Ana Paula Atualizada')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.updateCustomer).toHaveBeenCalledWith('cust-1', {
      name: 'Ana Paula Atualizada',
      phone: '11999998888',
      email: 'ana@exemplo.com',
      notes: 'Prefere entrega pela manhã',
    })
  })

  it('performs address CRUD and default address toggle inside the customer drawer', async () => {
    const addrDefault = makeAddress({ id: 'addr-1', street: 'Rua A', is_default: true })
    const addrSecondary = makeAddress({
      id: 'addr-2',
      street: 'Av. B',
      number: '456',
      is_default: false,
    })
    const { wrapper, bridge } = await mountView(
      'atendente',
      [makeCustomer()],
      makeCustomerDetail({ addresses: [addrDefault, addrSecondary] }),
    )

    await findButton(wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Endereços (2)')
    expect(wrapper.text()).toContain('Padrão')

    // Create address
    await findButton(wrapper, 'Adicionar Endereço')!.trigger('click')
    await flushPromises()
    await findInputByLabel(wrapper, 'Logradouro').setValue('Rua Nova')
    await findInputByLabel(wrapper, 'Número').setValue('789')
    await findInputByLabel(wrapper, 'Bairro').setValue('Jardins')
    await findInputByLabel(wrapper, 'CEP').setValue('01400-000')
    await wrapper.find('input[type="checkbox"]').setValue(true)
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createCustomerAddress).toHaveBeenCalledWith('cust-1', {
      street: 'Rua Nova',
      number: '789',
      complement: '',
      neighborhood: 'Jardins',
      city: 'São Paulo',
      state: 'SP',
      zip_code: '01400-000',
      reference: '',
      is_default: true,
    })

    // Toggle default on secondary address (has title="Definir como padrão")
    const setDefaultBtn = wrapper
      .findAll('button')
      .find((b) => b.attributes('title') === 'Definir como padrão')
    expect(setDefaultBtn).toBeDefined()
    await setDefaultBtn!.trigger('click')
    await flushPromises()
    expect(bridge.updateCustomerAddress).toHaveBeenCalledWith('cust-1', 'addr-2', {
      is_default: true,
    })

    // Edit the first address (button immediately following the default address or inside address list)
    const addressRow = wrapper.findAll('.rounded-xl').find((el) => el.text().includes('Rua A, 123'))
    const rowButtons = addressRow!.findAll('button')
    // For default address (no star button): [edit, delete]
    await rowButtons[0]!.trigger('click')
    await flushPromises()
    await findInputByLabel(wrapper, 'Número').setValue('125')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()
    expect(bridge.updateCustomerAddress).toHaveBeenCalledWith('cust-1', 'addr-1', {
      street: 'Rua A',
      number: '125',
      complement: 'Apto 42',
      neighborhood: 'Centro',
      city: 'São Paulo',
      state: 'SP',
      zip_code: '01001-000',
      reference: 'Portão azul',
      is_default: true,
    })

    // Delete the first address
    await rowButtons[1]!.trigger('click')
    await flushPromises()
    expect(bridge.deleteCustomerAddress).toHaveBeenCalledWith('cust-1', 'addr-1')
  })

  it('loads and paginates customer order history', async () => {
    const { wrapper, bridge } = await mountView('admin', [makeCustomer()], makeCustomerDetail(), [
      makeOrder({ id: 'ord-1', order_number: 501, total_cents: 4800 }),
    ])
    vi.mocked(bridge.listCustomerOrders)
      .mockResolvedValueOnce(
        ordersPage([makeOrder({ id: 'ord-1', order_number: 501, total_cents: 4800 })], 1, 2),
      )
      .mockResolvedValueOnce(
        ordersPage([makeOrder({ id: 'ord-2', order_number: 502, total_cents: 7500 })], 2, 2),
      )

    await findButton(wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()

    expect(bridge.listCustomerOrders).toHaveBeenCalledWith('cust-1', 1, 5)
    expect(wrapper.text()).toContain('Pedido #501')
    expect(wrapper.text()).toContain('Página 1 de 2')

    await findButton(wrapper, 'Próxima')!.trigger('click')
    await flushPromises()
    expect(bridge.listCustomerOrders).toHaveBeenLastCalledWith('cust-1', 2, 5)
    expect(wrapper.text()).toContain('Pedido #502')
  })

  it('shows anonymizeCustomer action only for admin and requires confirmation modal', async () => {
    // Non-admin role (atendente) does not see anonymize button
    const nonAdmin = await mountView('atendente', [makeCustomer()])
    await findButton(nonAdmin.wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()
    expect(findButton(nonAdmin.wrapper, 'Anonimizar (LGPD)')).toBeUndefined()
    nonAdmin.wrapper.unmount()

    // Admin sees anonymize button; opening modal does not call bridge until confirmed
    setActivePinia(createPinia())
    const { wrapper, bridge } = await mountView('admin', [makeCustomer()])
    await findButton(wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()

    const openBtn = findButton(wrapper, 'Anonimizar (LGPD)')
    expect(openBtn).toBeDefined()
    await openBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Confirmar Anonimização (LGPD)')
    expect(wrapper.text()).toContain('irreversível')
    expect(bridge.anonymizeCustomer).not.toHaveBeenCalled()

    await findButton(wrapper, 'Confirmar Anonimização')!.trigger('click')
    await flushPromises()
    expect(bridge.anonymizeCustomer).toHaveBeenCalledWith('cust-1')
    expect(bridge.getCustomer).toHaveBeenCalledTimes(2)
    expect(bridge.listCustomers).toHaveBeenCalledTimes(2)
  })

  it('hides anonymize, edit, and add-address actions for already anonymized customers', async () => {
    const anonCust = makeCustomer({
      name: 'Cliente Anonimizado',
      anonymized_at: '2026-11-28T10:00:00Z',
    })
    const { wrapper } = await mountView(
      'admin',
      [anonCust],
      makeCustomerDetail({ ...anonCust, addresses: [] }),
      [],
    )
    expect(wrapper.text()).toContain('Anonimizado (LGPD)')

    await findButton(wrapper, 'Detalhes')!.trigger('click')
    await flushPromises()
    expect(findButton(wrapper, 'Anonimizar (LGPD)')).toBeUndefined()
    expect(findButton(wrapper, 'Editar Dados')).toBeUndefined()
    expect(findButton(wrapper, 'Adicionar Endereço')).toBeUndefined()
    expect(wrapper.text()).toContain('Nenhum pedido registrado para este cliente.')
  })
})
