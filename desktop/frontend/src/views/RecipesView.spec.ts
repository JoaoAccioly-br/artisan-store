import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setDesktopBridge,
  type DesktopBridge,
  type MaterialResponse,
  type ProductResponse,
  type RecipeResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import { formatBRL } from '@/utils/format'
import RecipesView from '@/views/RecipesView.vue'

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

function setAuthRole(role: UserRole): void {
  const auth = useAuthStore()
  auth.user = {
    id: 'u-1',
    name: 'Usuário Teste',
    email: 'teste@doceria.com',
    role,
    active: true,
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
  }
}

function makeProducts(): ProductResponse[] {
  return [
    {
      id: 'prod-1',
      category_id: 'cat-1',
      name: 'Bolo de Chocolate',
      slug: 'bolo-de-chocolate',
      description: 'Bolo artesanal',
      image_url: null,
      service_type: 'sob_encomenda',
      prep_time_minutes: 60,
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
          name: 'Inteiro 1kg',
          sku: 'BOL-1KG',
          price_cents: 8000,
          current_stock: 0,
          reserved_stock: 0,
          available_stock: 0,
          min_stock: 0,
          sort_order: 1,
          active: true,
          created_at: '2026-11-29T10:00:00Z',
          updated_at: '2026-11-29T10:00:00Z',
        },
        {
          id: 'var-2',
          product_id: 'prod-1',
          name: 'Fatia',
          sku: 'BOL-FAT',
          price_cents: 1800,
          current_stock: 5,
          reserved_stock: 0,
          available_stock: 5,
          min_stock: 2,
          sort_order: 2,
          active: true,
          created_at: '2026-11-29T10:00:00Z',
          updated_at: '2026-11-29T10:00:00Z',
        },
      ],
    },
  ]
}

function makeMaterials(): MaterialResponse[] {
  return [
    {
      id: 'mat-1',
      supplier_id: 'sup-1',
      name: 'Chocolate 70%',
      base_unit: 'g',
      current_stock_milli: 5_000_000,
      reserved_stock_milli: 0,
      available_stock_milli: 5_000_000,
      min_stock_milli: 1_000_000,
      avg_unit_cost_cents: 5,
      avg_unit_cost_micro_cents: 5_000_000,
      low_stock: false,
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
    {
      id: 'mat-2',
      supplier_id: 'sup-1',
      name: 'Creme de Leite Fresco',
      base_unit: 'ml',
      current_stock_milli: 2_000_000,
      reserved_stock_milli: 0,
      available_stock_milli: 2_000_000,
      min_stock_milli: 500_000,
      avg_unit_cost_cents: 2,
      avg_unit_cost_micro_cents: 2_000_000,
      low_stock: false,
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
    {
      id: 'mat-3',
      supplier_id: 'sup-1',
      name: 'Caixa Kraft',
      base_unit: 'un',
      current_stock_milli: 50_000,
      reserved_stock_milli: 0,
      available_stock_milli: 50_000,
      min_stock_milli: 10_000,
      avg_unit_cost_cents: 300,
      avg_unit_cost_micro_cents: 300_000_000,
      low_stock: false,
      active: true,
      created_at: '2026-11-29T10:00:00Z',
      updated_at: '2026-11-29T10:00:00Z',
    },
  ]
}

function makeRecipe(overrides: Partial<RecipeResponse> = {}): RecipeResponse {
  return {
    id: 'rec-1',
    product_id: 'prod-1',
    product_name: 'Bolo de Chocolate',
    product_variant_id: 'var-1',
    variant_name: 'Inteiro 1kg',
    variant_price_cents: 8000,
    yield_units: 2,
    notes: 'Assar a 180C',
    batch_cost_cents: 2000,
    unit_cost_cents: 1000,
    estimated_margin_cents: 7000,
    estimated_margin_bps: 8750,
    suggested_price_cents: 2000,
    items: [
      {
        id: 'ri-1',
        material_id: 'mat-1',
        material_name: 'Chocolate 70%',
        base_unit: 'g',
        quantity_milli: 200_000,
        avg_unit_cost_micro_cents: 5_000_000,
        item_cost_cents: 1000,
        sort_order: 0,
      },
      {
        id: 'ri-2',
        material_id: 'mat-2',
        material_name: 'Creme de Leite Fresco',
        base_unit: 'ml',
        quantity_milli: 500_000,
        avg_unit_cost_micro_cents: 2_000_000,
        item_cost_cents: 1000,
        sort_order: 1,
      },
    ],
    created_at: '2026-11-29T10:00:00Z',
    updated_at: '2026-11-29T10:00:00Z',
    ...overrides,
  }
}

describe('RecipesView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    setDesktopBridge(null)
    vi.restoreAllMocks()
  })

  it('loads existing recipe, edits ingredients with unit conversion, shows auto unit cost, and sends upsertRecipe payload', async () => {
    const bridge = createBridgeMock()
    const initialRecipe = makeRecipe()
    const updatedRecipe = makeRecipe({ yield_units: 4, unit_cost_cents: 2025 })

    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: makeProducts(),
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listMaterials).mockResolvedValue({
      data: makeMaterials(),
      meta: { page: 1, page_size: 100, total_items: 3, total_pages: 1 },
    })
    vi.mocked(bridge.listRecipes).mockResolvedValue({
      data: [initialRecipe],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.getRecipe).mockResolvedValue(initialRecipe)
    vi.mocked(bridge.upsertRecipe).mockResolvedValue(updatedRecipe)
    setDesktopBridge(bridge)
    setAuthRole('cozinha')

    const wrapper = mount(RecipesView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(bridge.listProducts).toHaveBeenCalledWith(1, 100, '', null)
    expect(bridge.listMaterials).toHaveBeenCalledWith({ page: 1, page_size: 100 })
    expect(bridge.listRecipes).toHaveBeenCalledWith(1, 100, null)
    expect(bridge.getRecipe).toHaveBeenCalledWith('var-1', 5000)
    // Initial live calculation: 200g * 5 cents + 500ml * 2 cents = 2000 cents batch, yield 2 => 1000 cents unit
    expect(wrapper.text()).toContain(formatBRL(2000))
    expect(wrapper.text()).toContain(formatBRL(1000))

    // Add a 3rd ingredient row (defaults to mat-1, 100g) then switch it to mat-3 (un)
    const addBtn = wrapper.findAll('button').find((b) => b.text().includes('Adicionar Ingrediente'))
    await addBtn!.trigger('click')
    await flushPromises()

    // Selects order: [0] variant, [1] row0 mat, [2] row0 unit, [3] row1 mat, [4] row1 unit, [5] row2 mat, [6] row2 unit
    const selects = wrapper.findAll('select')
    expect(selects).toHaveLength(7)

    // Switch row 2 material to mat-3 (Caixa Kraft, base_unit 'un') -> unit resets to 'un'
    await mustAt(selects, 5).setValue('mat-3')
    await flushPromises()
    const row2UnitOptions = mustAt(selects, 6)
      .findAll('option')
      .map((o) => o.element.value)
    expect(row2UnitOptions).toEqual(['un'])

    // Remove row 1 (Creme de Leite Fresco)
    const removeButtons = wrapper.findAll('button[aria-label="Remover ingrediente"]')
    expect(removeButtons).toHaveLength(3)
    await mustAt(removeButtons, 1).trigger('click')
    await flushPromises()

    // Update row 0 (Chocolate 70%) to 1,5 kg (1500g * 5 cents = 7500 cents)
    const rowSelectsAfterRemove = wrapper.findAll('select')
    await mustAt(rowSelectsAfterRemove, 2).setValue('kg')
    const inputs = wrapper.findAll('input')
    // Inputs: [0] yield, [1] notes, [2] row0 qty, [3] row1 qty, [4] targetMargin, [5] simulatedPrice
    await mustAt(inputs, 2).setValue('1,5')
    await mustAt(inputs, 3).setValue('2') // 2 un Caixa Kraft = 600 cents
    await mustAt(inputs, 0).setValue('4')
    await mustAt(inputs, 1).setValue('  Bater devagar  ')
    await flushPromises()

    // Live cost: 7500 + 600 = 8100 cents batch; 8100 / 4 = 2025 cents unit
    expect(wrapper.text()).toContain(formatBRL(8100))
    expect(wrapper.text()).toContain(formatBRL(2025))

    const saveBtn = wrapper.findAll('button').find((b) => b.text().includes('Salvar Receita'))
    await saveBtn!.trigger('click')
    await flushPromises()

    expect(bridge.upsertRecipe).toHaveBeenCalledWith('var-1', {
      yield_units: 4,
      notes: 'Bater devagar',
      items: [
        {
          material_id: 'mat-1',
          quantity_milli: 1500,
          unit: 'kg',
          sort_order: 0,
        },
        {
          material_id: 'mat-3',
          quantity_milli: 2000,
          unit: 'un',
          sort_order: 1,
        },
      ],
    })
  })

  it('validates empty ingredients, creates a new recipe for an unconfigured variant, and deletes saved recipe', async () => {
    const bridge = createBridgeMock()
    const createdRecipe = makeRecipe({
      id: 'rec-2',
      product_variant_id: 'var-2',
      variant_name: 'Fatia',
      variant_price_cents: 1800,
      yield_units: 1,
      batch_cost_cents: 500,
      unit_cost_cents: 500,
    })

    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: makeProducts(),
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listMaterials).mockResolvedValue({
      data: makeMaterials(),
      meta: { page: 1, page_size: 100, total_items: 3, total_pages: 1 },
    })
    vi.mocked(bridge.listRecipes).mockResolvedValue({
      data: [],
      meta: { page: 1, page_size: 100, total_items: 0, total_pages: 1 },
    })
    vi.mocked(bridge.getRecipe).mockRejectedValue(new Error('Not found'))
    vi.mocked(bridge.upsertRecipe).mockResolvedValue(createdRecipe)
    vi.mocked(bridge.deleteRecipe).mockResolvedValue(undefined)
    setDesktopBridge(bridge)
    setAuthRole('admin')

    const ui = useUIStore()
    const wrapper = mount(RecipesView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Escolha uma variante acima')

    // Select variant var-2 (no existing recipe)
    await wrapper.find('select').setValue('var-2')
    await flushPromises()
    expect(wrapper.text()).toContain('Nova Receita')

    // Attempt to save with 0 ingredients triggers warning toast
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Salvar Receita'))!
      .trigger('click')
    await flushPromises()
    expect(bridge.upsertRecipe).not.toHaveBeenCalled()
    expect(ui.toasts.some((t) => t.type === 'warning')).toBe(true)

    // Add ingredient and save
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Adicionar Ingrediente'))!
      .trigger('click')
    await flushPromises()

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Salvar Receita'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.upsertRecipe).toHaveBeenCalledWith('var-2', {
      yield_units: 1,
      notes: '',
      items: [
        {
          material_id: 'mat-1',
          quantity_milli: 100_000,
          unit: 'g',
          sort_order: 0,
        },
      ],
    })
    expect(wrapper.text()).toContain('Salva')

    // Delete recipe
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Excluir Receita'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.deleteRecipe).toHaveBeenCalledWith('var-2')
    expect(wrapper.text()).toContain('Nova Receita')
  })

  it('computes Margin Simulator with integer math without float drift and restricts price apply to admin', async () => {
    const bridge = createBridgeMock()
    const recipe = makeRecipe({
      yield_units: 2,
      unit_cost_cents: 1000,
    })

    vi.mocked(bridge.listProducts).mockResolvedValue({
      data: makeProducts(),
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.listMaterials).mockResolvedValue({
      data: makeMaterials(),
      meta: { page: 1, page_size: 100, total_items: 3, total_pages: 1 },
    })
    vi.mocked(bridge.listRecipes).mockResolvedValue({
      data: [recipe],
      meta: { page: 1, page_size: 100, total_items: 1, total_pages: 1 },
    })
    vi.mocked(bridge.getRecipe).mockResolvedValue(recipe)
    const firstVariant = mustAt(mustAt(makeProducts(), 0).variants, 0)
    vi.mocked(bridge.updateProductVariant).mockResolvedValue({
      ...firstVariant,
      price_cents: 2500,
    })
    setDesktopBridge(bridge)

    // Cozinha role should NOT see "Aplicar preço à variante"
    setAuthRole('cozinha')
    const cozinhaWrapper = mount(RecipesView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    expect(
      cozinhaWrapper.findAll('button').some((b) => b.text().includes('Aplicar preço à variante')),
    ).toBe(false)
    cozinhaWrapper.unmount()

    // Admin role tests full Margin Simulator integer math + apply button
    setAuthRole('admin')
    const wrapper = mount(RecipesView, {
      global: { stubs: { Teleport: true } },
    })
    await flushPromises()

    // Unit cost = 1000 cents (R$ 10,00); initial target margin = 50% => suggested = 2000 cents (R$ 20,00)
    expect(wrapper.find('[data-testid="suggested-price"]').text()).toBe(formatBRL(2000))

    // Target margin 33% (3300 bps, den = 6700):
    // Math.floor((1000 * 10000 + 3350) / 6700) = 1493 cents (R$ 14,93) — exact half-up integer rounding
    await wrapper.find('#target-margin-input').setValue('33')
    await flushPromises()
    expect(wrapper.find('[data-testid="suggested-price"]').text()).toBe(formatBRL(1493))

    // Apply suggested price to simulation
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Usar preço sugerido na simulação'))!
      .trigger('click')
    await flushPromises()

    // Profit = 1493 - 1000 = 493 cents; margin = Math.trunc((493 * 10000 + 746) / 1493) = 3302 bps (33,02%)
    expect(wrapper.find('[data-testid="simulated-profit"]').text()).toBe(formatBRL(493))
    expect(wrapper.find('[data-testid="simulated-margin"]').text()).toBe('33,02%')

    // Clamp target margin above 95% to 9500 bps:
    // Math.floor((1000 * 10000 + 250) / 500) = 20000 cents (R$ 200,00)
    await wrapper.find('#target-margin-input').setValue('99')
    await flushPromises()
    expect(wrapper.find('[data-testid="suggested-price"]').text()).toBe(formatBRL(20000))

    // Simulate R$ 25,00 (2500 cents) -> profit R$ 15,00 (1500), margin 60,00%
    await wrapper.find('#simulated-price-input').setValue('2500')
    await flushPromises()
    expect(wrapper.find('[data-testid="simulated-profit"]').text()).toBe(formatBRL(1500))
    expect(wrapper.find('[data-testid="simulated-margin"]').text()).toBe('60,00%')

    // Apply simulated price to variant
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Aplicar preço à variante'))!
      .trigger('click')
    await flushPromises()

    expect(bridge.updateProductVariant).toHaveBeenCalledWith('prod-1', 'var-1', {
      price_cents: 2500,
    })
  })
})
