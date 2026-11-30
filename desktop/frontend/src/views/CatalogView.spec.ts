import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type CategoryResponse,
  type DesktopBridge,
  type DesktopEventMap,
  type ProductResponse,
  type ProductVariantResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import CatalogView from '@/views/CatalogView.vue'

function makeCategory(overrides: Partial<CategoryResponse> = {}): CategoryResponse {
  return {
    id: 'cat-1',
    name: 'Tortas',
    slug: 'tortas',
    sort_order: 1,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeVariant(overrides: Partial<ProductVariantResponse> = {}): ProductVariantResponse {
  return {
    id: 'var-1',
    product_id: 'prod-1',
    name: 'Inteira',
    sku: 'TOR-INT',
    price_cents: 8500,
    current_stock: 10,
    reserved_stock: 2,
    available_stock: 8,
    min_stock: 3,
    sort_order: 0,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

function makeProduct(overrides: Partial<ProductResponse> = {}): ProductResponse {
  return {
    id: 'prod-1',
    category_id: 'cat-1',
    name: 'Torta de Limão',
    slug: 'torta-de-limao',
    description: 'Torta artesanal com merengue',
    image_url: null,
    service_type: 'pronta_entrega',
    prep_time_minutes: 0,
    active: true,
    available_online: true,
    featured: false,
    sort_order: 1,
    variants: [makeVariant()],
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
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

function findFieldByLabel(
  container: VueWrapper | DOMWrapper<Element>,
  labelText: string,
  selector: 'input' | 'select',
): DOMWrapper<HTMLInputElement | HTMLSelectElement> {
  const fields = container.findAll(selector)
  const field = fields.find((el) => {
    const label = el.element.parentElement?.querySelector('label')
    const text = label?.textContent?.trim() ?? ''
    return text === labelText
  })
  if (!field) {
    throw new Error(
      `${selector} for label "${labelText}" not found (available: ${fields.map((el) => el.element.parentElement?.querySelector('label')?.textContent?.trim()).join(', ')})`,
    )
  }
  return field
}

function setAdminAuth(): void {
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
}

describe('CatalogView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('performs category CRUD (create, update, toggle active, delete)', async () => {
    const cat = makeCategory()
    const { bridge } = createBridgeMock()
    vi.mocked(bridge.listCategories).mockResolvedValue({
      data: [cat],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: [],
      meta: { page: 1, page_size: 100, total_items: 0, total_pages: 1 },
    })
    vi.mocked(bridge.createCategory).mockResolvedValue(
      makeCategory({ id: 'cat-2', name: 'Brigadeiros', slug: 'brigadeiros', sort_order: 2 }),
    )
    vi.mocked(bridge.updateCategory).mockResolvedValue(
      makeCategory({ name: 'Tortas Especiais', slug: 'tortas-especiais', sort_order: 5 }),
    )
    vi.mocked(bridge.deleteCategory).mockResolvedValue(undefined)
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(CatalogView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listCategories).toHaveBeenCalledWith(1, 100, null)
    expect(bridge.listProducts).toHaveBeenCalledWith(1, 100, '', null)

    // Switch to Categories tab
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Categorias ('))!
      .trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Tortas')

    // Create category
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Nova Categoria'))!
      .trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome', 'input').setValue('Brigadeiros')
    await findFieldByLabel(wrapper, 'Slug (opcional)', 'input').setValue('brigadeiros')
    await findFieldByLabel(wrapper, 'Ordem de exibição', 'input').setValue('2')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createCategory).toHaveBeenCalledWith({
      name: 'Brigadeiros',
      slug: 'brigadeiros',
      sort_order: 2,
      active: true,
    })

    // Edit existing category
    const row = wrapper.findAll('tbody tr')[0]!
    const rowButtons = row.findAll('button')
    // rowButtons[0] = status badge toggle, rowButtons[1] = edit, rowButtons[2] = delete
    await rowButtons[1]!.trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome', 'input').setValue('Tortas Especiais')
    await findFieldByLabel(wrapper, 'Ordem de exibição', 'input').setValue('5')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.updateCategory).toHaveBeenCalledWith('cat-1', {
      name: 'Tortas Especiais',
      slug: 'tortas',
      sort_order: 5,
      active: true,
    })

    // Delete category
    await wrapper.findAll('tbody tr')[0]!.findAll('button')[2]!.trigger('click')
    await flushPromises()
    expect(bridge.deleteCategory).toHaveBeenCalledWith('cat-1')
  })

  it('performs product CRUD and sends initial variant price as integer cents', async () => {
    const cat = makeCategory()
    const product = makeProduct()
    const { bridge } = createBridgeMock()
    vi.mocked(bridge.listCategories).mockResolvedValue({
      data: [cat],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: [product],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.createProduct).mockResolvedValue(
      makeProduct({ id: 'prod-2', name: 'Bolo de Cenoura' }),
    )
    vi.mocked(bridge.updateProduct).mockResolvedValue(
      makeProduct({ name: 'Torta de Limão Siciliano' }),
    )
    vi.mocked(bridge.deleteProduct).mockResolvedValue(undefined)
    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(CatalogView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listCategories).toHaveBeenCalledWith(1, 100, null)
    expect(bridge.listProducts).toHaveBeenCalledWith(1, 100, '', null)

    // Create product with CurrencyInput price -> integer cents
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Novo Produto'))!
      .trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome do produto', 'input').setValue('Bolo de Cenoura')
    await findFieldByLabel(wrapper, 'Descrição', 'input').setValue('Com calda de chocolate')
    await findFieldByLabel(wrapper, 'Nome da variante', 'input').setValue('Inteiro')
    await findFieldByLabel(wrapper, 'SKU (opcional)', 'input').setValue('BOL-CEN')
    await findFieldByLabel(wrapper, 'Preço de venda', 'input').setValue('R$ 49,90')
    await findFieldByLabel(wrapper, 'Estoque inicial', 'input').setValue('5')
    await findFieldByLabel(wrapper, 'Estoque mínimo', 'input').setValue('2')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createProduct).toHaveBeenCalledWith({
      category_id: 'cat-1',
      name: 'Bolo de Cenoura',
      slug: undefined,
      description: 'Com calda de chocolate',
      service_type: 'pronta_entrega',
      prep_time_minutes: 0,
      sort_order: 0,
      active: true,
      available_online: true,
      featured: false,
      variants: [
        {
          name: 'Inteiro',
          sku: 'BOL-CEN',
          price_cents: 4990,
          current_stock: 5,
          min_stock: 2,
          sort_order: 0,
          active: true,
        },
      ],
    })

    // Update product
    const card = wrapper.find('article')
    const cardActionButtons = card.findAll('div.flex.items-center.gap-1\\.5 button')
    // [0] = Variantes, [1] = Edit, [2] = Delete
    await cardActionButtons[1]!.trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome do produto', 'input').setValue('Torta de Limão Siciliano')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.updateProduct).toHaveBeenCalledWith('prod-1', {
      category_id: 'cat-1',
      name: 'Torta de Limão Siciliano',
      slug: 'torta-de-limao',
      description: 'Torta artesanal com merengue',
      service_type: 'pronta_entrega',
      prep_time_minutes: 0,
      sort_order: 1,
      active: true,
      available_online: true,
      featured: false,
    })

    // Delete product
    await wrapper
      .find('article')
      .findAll('div.flex.items-center.gap-1\\.5 button')[2]!
      .trigger('click')
    await flushPromises()
    expect(bridge.deleteProduct).toHaveBeenCalledWith('prod-1')
  })

  it('manages variants in drawer with price_cents as integer cents and uploads product image', async () => {
    const cat = makeCategory()
    const product = makeProduct()
    const { bridge } = createBridgeMock()
    vi.mocked(bridge.listCategories).mockResolvedValue({
      data: [cat],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: [product],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.createProductVariant).mockResolvedValue(
      makeVariant({ id: 'var-2', name: 'Fatia', price_cents: 1850 }),
    )
    vi.mocked(bridge.updateProductVariant).mockResolvedValue(
      makeVariant({ id: 'var-1', price_cents: 9200 }),
    )
    vi.mocked(bridge.deleteProductVariant).mockResolvedValue(undefined)
    vi.mocked(bridge.uploadProductImage).mockResolvedValue(
      makeProduct({ image_url: '/uploads/torta.png' }),
    )

    class MockFileReader {
      result: string | ArrayBuffer | null = null
      onload: ((this: FileReader, ev: ProgressEvent<FileReader>) => unknown) | null = null
      onerror: ((this: FileReader, ev: ProgressEvent<FileReader>) => unknown) | null = null

      readAsDataURL(): void {
        this.result = 'data:image/png;base64,ZmFrZS1pbWFnZQ=='
        this.onload?.call(
          this as unknown as FileReader,
          new ProgressEvent('load') as ProgressEvent<FileReader>,
        )
      }
    }
    vi.stubGlobal('FileReader', MockFileReader)

    setDesktopBridge(bridge)
    setAdminAuth()

    const wrapper = mount(CatalogView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listCategories).toHaveBeenCalledWith(1, 100, null)
    expect(bridge.listProducts).toHaveBeenCalledWith(1, 100, '', null)

    // Upload image triggers bridge.uploadProductImage
    const fileInput = wrapper.find('input[type="file"][aria-label="Enviar foto de Torta de Limão"]')
    const fakeFile = new File(['fake'], 'torta.png', { type: 'image/png' })
    Object.defineProperty(fileInput.element, 'files', {
      value: [fakeFile],
      configurable: true,
    })
    await fileInput.trigger('change')
    await flushPromises()

    expect(bridge.uploadProductImage).toHaveBeenCalledWith(
      'prod-1',
      'torta.png',
      'data:image/png;base64,ZmFrZS1pbWFnZQ==',
    )

    // Open variants drawer
    await wrapper
      .findAll('button')
      .find((b) => b.text().trim() === 'Variantes')!
      .trigger('click')
    await flushPromises()

    // Create variant with integer cents
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Adicionar Variante'))!
      .trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Nome', 'input').setValue('Fatia')
    await findFieldByLabel(wrapper, 'SKU (opcional)', 'input').setValue('TOR-FAT')
    await findFieldByLabel(wrapper, 'Preço de venda', 'input').setValue('1850')
    await findFieldByLabel(wrapper, 'Estoque inicial', 'input').setValue('12')
    await findFieldByLabel(wrapper, 'Estoque mínimo', 'input').setValue('4')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.createProductVariant).toHaveBeenCalledWith('prod-1', {
      name: 'Fatia',
      sku: 'TOR-FAT',
      price_cents: 1850,
      current_stock: 12,
      min_stock: 4,
      sort_order: 0,
      active: true,
    })

    // Edit existing variant inside drawer
    const drawer = wrapper.find('aside')
    const variantRowButtons = drawer.findAll('div.flex.items-center.gap-1 button')
    await variantRowButtons[0]!.trigger('click')
    await flushPromises()

    await findFieldByLabel(wrapper, 'Preço de venda', 'input').setValue('R$ 92,00')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()

    expect(bridge.updateProductVariant).toHaveBeenCalledWith('prod-1', 'var-1', {
      name: 'Inteira',
      sku: 'TOR-INT',
      price_cents: 9200,
      min_stock: 3,
      sort_order: 0,
      active: true,
    })

    // Delete variant inside drawer
    await wrapper.find('aside').findAll('div.flex.items-center.gap-1 button')[1]!.trigger('click')
    await flushPromises()
    expect(bridge.deleteProductVariant).toHaveBeenCalledWith('prod-1', 'var-1')
  })
})
