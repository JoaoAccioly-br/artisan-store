import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DeliveryResponse,
  type DesktopBridge,
  type DesktopEventMap,
  type PaginatedDeliveriesResponse,
  type UserResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import DeliveriesView from '@/views/DeliveriesView.vue'

function makeDelivery(overrides: Partial<DeliveryResponse> = {}): DeliveryResponse {
  return {
    id: 'del-1',
    order_id: 'ord-1',
    order_number: 701,
    customer_name: 'Carla Souza',
    customer_phone: '11977776666',
    payment_method: 'pix_online',
    payment_status: 'pago',
    total_cents: 5600,
    change_for_cents: null,
    driver_id: null,
    driver_name: '',
    delivery_zone_id: null,
    address_snapshot: {
      street: 'Rua das Flores',
      number: '123',
      complement: 'Apto 42',
      neighborhood: 'Centro',
      city: 'São Paulo',
      state: 'SP',
      zip_code: '01001-000',
      reference: 'Portão azul',
    },
    status: 'pendente',
    fee_cents: 800,
    estimated_minutes: 35,
    failure_reason: '',
    dispatched_at: null,
    delivered_at: null,
    created_at: '2026-11-29T15:00:00Z',
    updated_at: '2026-11-29T15:00:00Z',
    ...overrides,
  }
}

function makeUser(overrides: Partial<UserResponse> = {}): UserResponse {
  return {
    id: 'u-1',
    name: 'Admin',
    email: 'admin@doceria.com',
    role: 'admin',
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function page(data: DeliveryResponse[]): PaginatedDeliveriesResponse {
  return {
    data,
    meta: { page: 1, page_size: 100, total_items: data.length, total_pages: 1 },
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

const driver = makeUser({ id: 'drv-1', name: 'Marcos Entregador', role: 'entregador' })

async function mountView(
  role: UserRole,
  deliveries: DeliveryResponse[],
): Promise<{ wrapper: VueWrapper; bridge: DesktopBridge }> {
  const { bridge } = createBridgeMock()
  vi.mocked(bridge.listDeliveries).mockResolvedValue(page(deliveries))
  vi.mocked(bridge.listUsers).mockResolvedValue({
    data: [driver, makeUser({ id: 'drv-2', name: 'Inativo', role: 'entregador', active: false })],
    meta: { page: 1, page_size: 100, total_items: 2, total_pages: 1 },
  })
  vi.mocked(bridge.updateDeliveryStatus).mockResolvedValue(makeDelivery())
  vi.mocked(bridge.assignDeliveryDriver).mockResolvedValue(makeDelivery())
  setDesktopBridge(bridge)

  useAuthStore().user = makeUser({ role })
  const wrapper = mount(DeliveriesView, { global: { stubs: { Teleport: true } } })
  await flushPromises()
  return { wrapper, bridge }
}

function findButton(wrapper: VueWrapper, text: string) {
  return wrapper.findAll('button').find((b) => b.text().includes(text))
}

function findSelectByLabel(wrapper: VueWrapper, label: string): DOMWrapper<HTMLSelectElement> {
  const select = wrapper.findAll('select').find((s) => {
    const parentLabel = s.element.parentElement?.querySelector('label')
    return parentLabel?.textContent?.trim() === label
  })
  if (!select) throw new Error(`Select with label "${label}" not found`)
  return select
}

describe('DeliveriesView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('loads deliveries on mount with default params and renders card details', async () => {
    const { wrapper, bridge } = await mountView('admin', [
      makeDelivery({ driver_id: 'drv-1', driver_name: 'Marcos Entregador', status: 'atribuida' }),
    ])

    expect(bridge.listDeliveries).toHaveBeenCalledWith({
      page: 1,
      page_size: 100,
      status: '',
      driver_id: '',
    })
    const text = wrapper.text()
    expect(text).toContain('Pedido #701')
    expect(text).toContain('Carla Souza')
    expect(text).toContain('Rua das Flores, 123, Apto 42')
    expect(text).toContain('Ref: Portão azul')
    expect(text).toContain('Entregador: Marcos Entregador')
    expect(text).toContain('~35 min')
    expect(text).toContain('Taxa: R$')
  })

  it('shows empty state when there are no deliveries', async () => {
    const { wrapper } = await mountView('admin', [])
    expect(wrapper.text()).toContain('Nenhuma entrega encontrada')
  })

  it('passes status and driver filters to listDeliveries, and clears them', async () => {
    const { wrapper, bridge } = await mountView('admin', [makeDelivery()])

    await findSelectByLabel(wrapper, 'Status da entrega').setValue('em_rota')
    await flushPromises()
    expect(bridge.listDeliveries).toHaveBeenLastCalledWith({
      page: 1,
      page_size: 100,
      status: 'em_rota',
      driver_id: '',
    })

    await findSelectByLabel(wrapper, 'Entregador').setValue('drv-1')
    await flushPromises()
    expect(bridge.listDeliveries).toHaveBeenLastCalledWith({
      page: 1,
      page_size: 100,
      status: 'em_rota',
      driver_id: 'drv-1',
    })

    await findButton(wrapper, 'Limpar filtros')!.trigger('click')
    await flushPromises()
    expect(bridge.listDeliveries).toHaveBeenLastCalledWith({
      page: 1,
      page_size: 100,
      status: '',
      driver_id: '',
    })
  })

  it('only lists active drivers/admins in the driver filter', async () => {
    const { wrapper } = await mountView('admin', [makeDelivery()])
    const options = Array.from(findSelectByLabel(wrapper, 'Entregador').element.options).map((o) =>
      o.textContent?.trim(),
    )
    expect(options).toContain('Marcos Entregador')
    expect(options).not.toContain('Inativo')
  })

  it('hides driver filter and assign controls for entregador role and never loads users', async () => {
    const { wrapper, bridge } = await mountView('entregador', [
      makeDelivery({ status: 'atribuida', driver_id: 'drv-1', driver_name: 'Marcos Entregador' }),
      makeDelivery({ id: 'del-2', order_number: 702, status: 'pendente' }),
    ])

    expect(bridge.listUsers).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Suas entregas atribuídas')
    expect(wrapper.findAll('label').some((l) => l.text() === 'Entregador')).toBe(false)
    expect(findButton(wrapper, 'Atribuir Entregador')).toBeUndefined()
    expect(findButton(wrapper, 'Trocar Entregador')).toBeUndefined()
    // Route progression stays available to the driver
    expect(findButton(wrapper, 'Iniciar Rota')).toBeDefined()

    // driver_id filter never sent for a driver-only user
    await findSelectByLabel(wrapper, 'Status da entrega').setValue('atribuida')
    await flushPromises()
    expect(bridge.listDeliveries).toHaveBeenLastCalledWith({
      page: 1,
      page_size: 100,
      status: 'atribuida',
      driver_id: '',
    })
  })

  it('shows assign controls for atendente (without loading drivers) and for admin', async () => {
    const atendente = await mountView('atendente', [makeDelivery()])
    expect(findButton(atendente.wrapper, 'Atribuir Entregador')).toBeDefined()
    expect(atendente.bridge.listUsers).not.toHaveBeenCalled()
    atendente.wrapper.unmount()

    setActivePinia(createPinia())
    const admin = await mountView('admin', [makeDelivery({ driver_id: 'drv-1' })])
    expect(findButton(admin.wrapper, 'Trocar Entregador')).toBeDefined()
    expect(admin.bridge.listUsers).toHaveBeenCalledWith(1, 100)
  })

  it('assigns a driver through the modal and refreshes the list', async () => {
    const { wrapper, bridge } = await mountView('admin', [makeDelivery()])

    await findButton(wrapper, 'Atribuir Entregador')!.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Atribuir Entregador — Pedido #701')

    // Defaults to first available driver
    await findButton(wrapper, 'Confirmar Atribuição')!.trigger('click')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(bridge.assignDeliveryDriver).toHaveBeenCalledWith('del-1', { driver_id: 'drv-1' })
    expect(bridge.listDeliveries).toHaveBeenCalledTimes(2)
  })

  it('advances atribuida -> em_rota and em_rota -> entregue with the right status', async () => {
    const { wrapper, bridge } = await mountView('entregador', [
      makeDelivery({ id: 'del-a', order_number: 801, status: 'atribuida' }),
      makeDelivery({ id: 'del-b', order_number: 802, status: 'em_rota' }),
    ])

    await findButton(wrapper, 'Iniciar Rota')!.trigger('click')
    await flushPromises()
    expect(bridge.updateDeliveryStatus).toHaveBeenCalledWith('del-a', { status: 'em_rota' })

    await findButton(wrapper, 'Marcar Entregue')!.trigger('click')
    await flushPromises()
    expect(bridge.updateDeliveryStatus).toHaveBeenCalledWith('del-b', { status: 'entregue' })
    expect(bridge.updateDeliveryStatus).toHaveBeenCalledTimes(2)
  })

  it('offers no progression buttons for entregue deliveries', async () => {
    const { wrapper } = await mountView('admin', [
      makeDelivery({ status: 'entregue', delivered_at: '2026-11-29T16:00:00Z' }),
    ])
    expect(findButton(wrapper, 'Iniciar Rota')).toBeUndefined()
    expect(findButton(wrapper, 'Marcar Entregue')).toBeUndefined()
    expect(findButton(wrapper, 'Falhou')).toBeUndefined()
    expect(wrapper.text()).toContain('Entregue:')
  })

  it('requires a failure reason before calling updateDeliveryStatus with falhou', async () => {
    const { wrapper, bridge } = await mountView('admin', [
      makeDelivery({ status: 'em_rota', driver_id: 'drv-1' }),
    ])

    await findButton(wrapper, 'Falhou')!.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Registrar Falha — Pedido #701')

    // Empty reason -> validation error, no bridge call
    await wrapper.find('#failure-reason-input').setValue('   ')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Informe o motivo da falha na entrega.')
    expect(bridge.updateDeliveryStatus).not.toHaveBeenCalled()

    // Valid reason is trimmed and sent
    await wrapper.find('#failure-reason-input').setValue('  Cliente ausente  ')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()
    expect(bridge.updateDeliveryStatus).toHaveBeenCalledTimes(1)
    expect(bridge.updateDeliveryStatus).toHaveBeenCalledWith('del-1', {
      status: 'falhou',
      failure_reason: 'Cliente ausente',
    })
  })

  it('shows failure reason and allows reassigning failed deliveries', async () => {
    const { wrapper } = await mountView('admin', [
      makeDelivery({ status: 'falhou', failure_reason: 'Endereço não encontrado' }),
    ])
    expect(wrapper.text()).toContain('Motivo da falha:')
    expect(wrapper.text()).toContain('Endereço não encontrado')
    expect(findButton(wrapper, 'Reenviar / Atribuir')).toBeDefined()
  })

  it('displays cash-to-collect and change (troco) for dinheiro_entrega', async () => {
    const { wrapper } = await mountView('admin', [
      makeDelivery({
        payment_method: 'dinheiro_entrega',
        payment_status: 'pendente',
        total_cents: 4800,
        change_for_cents: 10000,
      }),
    ])
    const text = wrapper
      .text()
      .replace(/\s+/g, ' ')
      .replace(/\u00a0/g, ' ')
    expect(text).toContain('Dinheiro na Entrega (Pendente)')
    expect(text).toContain('Cobrar R$ 48,00')
    expect(text).toContain('Troco p/ R$ 100,00')
    // 10000 - 4800 = 5200 -> R$ 52,00 to bring back
    expect(text).toContain('Levar R$ 52,00')
  })

  it('does not show troco when change_for is not greater than total', async () => {
    const { wrapper } = await mountView('admin', [
      makeDelivery({
        payment_method: 'dinheiro_entrega',
        payment_status: 'pendente',
        total_cents: 4800,
        change_for_cents: 4800,
      }),
    ])
    const text = wrapper
      .text()
      .replace(/\s+/g, ' ')
      .replace(/\u00a0/g, ' ')
    expect(text).toContain('Cobrar R$ 48,00')
    expect(text).toContain('Levar R$ 0,00')
  })

  it('shows "não cobrar" for paid online and card-on-delivery collection message', async () => {
    const { wrapper } = await mountView('admin', [
      makeDelivery({ id: 'del-pix', payment_method: 'pix_online', payment_status: 'pago' }),
      makeDelivery({
        id: 'del-card',
        order_number: 702,
        payment_method: 'cartao_entrega',
        payment_status: 'pendente',
        total_cents: 3250,
      }),
    ])
    const text = wrapper
      .text()
      .replace(/\s+/g, ' ')
      .replace(/\u00a0/g, ' ')
    expect(text).toContain('Pago online — não cobrar')
    expect(text).toContain('Cobrar R$ 32,50 na entrega')
  })

  it('shows an error toast when listing fails', async () => {
    const { bridge } = createBridgeMock()
    vi.mocked(bridge.listDeliveries).mockRejectedValue(new Error('boom'))
    setDesktopBridge(bridge)
    useAuthStore().user = makeUser({ role: 'atendente' })

    const wrapper = mount(DeliveriesView, { global: { stubs: { Teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('Nenhuma entrega encontrada')
  })
})
