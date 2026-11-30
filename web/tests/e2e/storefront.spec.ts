import { expect, test, type Page, type Route } from '@playwright/test'

const isLiveApi = process.env.PLAYWRIGHT_LIVE_API === '1'

const PRODUCT_ID_1 = '0193309a-1111-7000-8000-000000000001'
const VARIANT_ID_1A = '0193309a-2222-7000-8000-000000000011'
const VARIANT_ID_1B = '0193309a-2222-7000-8000-000000000012'
const PRODUCT_ID_2 = '0193309a-1111-7000-8000-000000000002'
const VARIANT_ID_2A = '0193309a-2222-7000-8000-000000000021'
const ORDER_ID = '0193309a-9999-7000-8000-000000000099'
const PUBLIC_TOKEN = 'tok_public_e2e_1234567890abcdef'

const SAMPLE_BR_CODE =
  '00020126580014BR.GOV.BCB.PIX0136123e4567-e89b-12d3-a456-426655440000520400005303986540534.005802BR5913Artisan Store6009Sao Paulo62070503***6304ABCD'

interface MockStoreOverrides {
  is_open_now?: boolean
  allow_scheduling?: boolean
}

function buildStorePayload(overrides: MockStoreOverrides = {}) {
  return {
    store_name: 'Artisan Store Doceria',
    description: 'Doces artesanais feitos diariamente com chocolate belga.',
    phone: '(11) 3333-4444',
    whatsapp: '5511999998888',
    email: 'contato@artisanstore.local',
    address_line: 'Rua das Flores, 123 - Centro, São Paulo/SP',
    opening_hours: {
      monday: { open: '09:00', close: '18:00', closed: false },
      tuesday: { open: '09:00', close: '18:00', closed: false },
      wednesday: { open: '09:00', close: '18:00', closed: false },
      thursday: { open: '09:00', close: '18:00', closed: false },
      friday: { open: '09:00', close: '19:00', closed: false },
      saturday: { open: '10:00', close: '16:00', closed: false },
      sunday: { open: '00:00', close: '00:00', closed: true },
    },
    accepted_payment_methods: [
      'pix_online',
      'cartao_entrega',
      'dinheiro_entrega',
      'pagamento_retirada',
    ],
    manual_status: 'auto',
    is_open_now: overrides.is_open_now ?? true,
    allow_scheduling: overrides.allow_scheduling ?? true,
    pix_reservation_ttl_minutes: 15,
    auto_hide_out_of_stock: false,
  }
}

function buildMenuPayload() {
  return {
    categories: [
      {
        id: '0193309a-0001-7000-8000-000000000001',
        name: 'Docinhos',
        slug: 'docinhos',
        sort_order: 1,
        products: [
          {
            id: PRODUCT_ID_1,
            category_id: '0193309a-0001-7000-8000-000000000001',
            category_name: 'Docinhos',
            category_slug: 'docinhos',
            name: 'Brigadeiro Belga',
            slug: 'brigadeiro-belga',
            description: 'Brigadeiro cremoso feito com chocolate belga Callebaut.',
            image_url: null,
            service_type: 'pronta_entrega',
            prep_time_minutes: 15,
            featured: true,
            in_stock: true,
            variants: [
              {
                id: VARIANT_ID_1A,
                name: 'Caixa com 4',
                sku: 'BRIG-4',
                price_cents: 1800,
                in_stock: true,
                available_stock: 5,
                sort_order: 1,
              },
              {
                id: VARIANT_ID_1B,
                name: 'Caixa com 6',
                sku: 'BRIG-6',
                price_cents: 2600,
                in_stock: true,
                available_stock: 2,
                sort_order: 2,
              },
            ],
          },
        ],
      },
      {
        id: '0193309a-0001-7000-8000-000000000002',
        name: 'Bolos',
        slug: 'bolos',
        sort_order: 2,
        products: [
          {
            id: PRODUCT_ID_2,
            category_id: '0193309a-0001-7000-8000-000000000002',
            category_name: 'Bolos',
            category_slug: 'bolos',
            name: 'Bolo de Pistache',
            slug: 'bolo-de-pistache',
            description: 'Massa amanteigada com creme de pistache artesanal.',
            image_url: null,
            service_type: 'sob_encomenda',
            prep_time_minutes: 120,
            featured: false,
            in_stock: true,
            variants: [
              {
                id: VARIANT_ID_2A,
                name: 'Aro 15cm',
                sku: 'BOLO-PIST-15',
                price_cents: 12000,
                in_stock: true,
                available_stock: 0,
                sort_order: 1,
              },
            ],
          },
        ],
      },
    ],
  }
}

interface MockApiState {
  store: ReturnType<typeof buildStorePayload>
  orderGetCalls: number
  lastIdempotencyKey: string | null
  lastOrderPayload: Record<string, unknown> | null
  orderPaymentMethod: string
  orderChangeForCents: number | null
  orderScheduledFor: string | null
  pollConfirmOnCall: number
}

async function setupPublicApiMocks(
  page: Page,
  overrides: MockStoreOverrides = {},
  pollConfirmOnCall = Number.MAX_SAFE_INTEGER,
): Promise<MockApiState> {
  const state: MockApiState = {
    store: buildStorePayload(overrides),
    orderGetCalls: 0,
    lastIdempotencyKey: null,
    lastOrderPayload: null,
    orderPaymentMethod: 'pix_online',
    orderChangeForCents: null,
    orderScheduledFor: null,
    pollConfirmOnCall,
  }

  if (isLiveApi) {
    return state
  }

  const menu = buildMenuPayload()

  await page.route('**/api/v1/public/**', async (route: Route) => {
    const request = route.request()
    const url = new URL(request.url())
    const pathname = url.pathname
    const method = request.method()

    if (pathname === '/api/v1/public/store' && method === 'GET') {
      await route.fulfill({ status: 200, json: state.store })
      return
    }

    if (pathname === '/api/v1/public/menu' && method === 'GET') {
      const featuredOnly = url.searchParams.get('featured_only') === 'true'
      if (featuredOnly) {
        const filteredCategories = menu.categories
          .map((cat) => ({
            ...cat,
            products: cat.products.filter((p) => p.featured),
          }))
          .filter((cat) => cat.products.length > 0)
        await route.fulfill({ status: 200, json: { categories: filteredCategories } })
        return
      }
      await route.fulfill({ status: 200, json: menu })
      return
    }

    if (pathname.startsWith('/api/v1/public/products/') && method === 'GET') {
      const slugOrId = decodeURIComponent(pathname.replace('/api/v1/public/products/', ''))
      const allProducts = menu.categories.flatMap((c) => c.products)
      const found = allProducts.find((p) => p.slug === slugOrId || p.id === slugOrId)
      if (!found) {
        await route.fulfill({
          status: 404,
          json: {
            error: {
              code: 'RESOURCE_NOT_FOUND',
              message: 'Produto não encontrado.',
            },
          },
        })
        return
      }
      await route.fulfill({ status: 200, json: found })
      return
    }

    if (pathname === '/api/v1/public/delivery/quote' && method === 'POST') {
      const body = (request.postDataJSON() ?? {}) as { zip_code?: string }
      const digits = (body.zip_code ?? '').replace(/\D/g, '')
      if (digits === '99999000') {
        await route.fulfill({
          status: 409,
          json: {
            error: {
              code: 'RESOURCE_CONFLICT',
              message: 'CEP fora da área de entrega coberta pela loja.',
              details: { reason: 'DELIVERY_ZONE_NOT_COVERED' },
            },
          },
        })
        return
      }
      await route.fulfill({
        status: 200,
        json: {
          zone_id: '0193309a-7777-7000-8000-000000000001',
          neighborhood: 'Centro',
          fee_cents: 800,
          estimated_minutes: 35,
        },
      })
      return
    }

    if (pathname === '/api/v1/public/orders' && method === 'POST') {
      const headers = request.headers()
      state.lastIdempotencyKey = headers['idempotency-key'] ?? null
      const body = (request.postDataJSON() ?? {}) as Record<string, unknown>
      state.lastOrderPayload = body
      state.orderPaymentMethod = String(body.payment_method ?? 'pix_online')
      state.orderChangeForCents =
        typeof body.change_for_cents === 'number' ? body.change_for_cents : null
      state.orderScheduledFor = typeof body.scheduled_for === 'string' ? body.scheduled_for : null

      const expiresAt = new Date(Date.now() + 15 * 60_000).toISOString()
      const nowIso = new Date().toISOString()

      await route.fulfill({
        status: 201,
        json: {
          id: ORDER_ID,
          order_number: 1055,
          public_token: PUBLIC_TOKEN,
          origin: 'loja_online',
          type: body.type ?? 'entrega',
          status: 'novo',
          payment_method: state.orderPaymentMethod,
          payment_status: 'pendente',
          subtotal_cents: 5200,
          delivery_fee_cents: 800,
          discount_cents: 0,
          total_cents: 6000,
          change_for_cents: state.orderChangeForCents,
          customer_name: body.customer_name ?? 'Ana Souza',
          delivery_address: body.delivery_address,
          notes: body.notes ?? '',
          cancellation_reason: '',
          scheduled_for: state.orderScheduledFor,
          reservation_expires_at: state.orderPaymentMethod === 'pix_online' ? expiresAt : null,
          confirmed_at: null,
          cancelled_at: null,
          items: [
            {
              id: '0193309a-8888-7000-8000-000000000001',
              product_id: PRODUCT_ID_1,
              product_variant_id: VARIANT_ID_1B,
              product_name: 'Brigadeiro Belga',
              variant_name: 'Caixa com 6',
              service_type: 'pronta_entrega',
              price_cents: 2600,
              quantity: 2,
              line_total_cents: 5200,
              notes: 'Sem granulado',
            },
          ],
          payment:
            state.orderPaymentMethod === 'pix_online'
              ? {
                  id: '0193309a-aaaa-7000-8000-000000000001',
                  provider: 'pix',
                  method: 'pix_online',
                  status: 'pendente',
                  amount_cents: 6000,
                  txid: 'PIX1055ABC',
                  qr_code_payload: SAMPLE_BR_CODE,
                  expires_at: expiresAt,
                  paid_at: null,
                }
              : undefined,
          delivery:
            (body.type ?? 'entrega') === 'entrega'
              ? {
                  id: '0193309a-bbbb-7000-8000-000000000001',
                  status: 'pendente',
                  driver_id: null,
                  fee_cents: 800,
                  estimated_minutes: 35,
                  dispatched_at: null,
                  delivered_at: null,
                }
              : undefined,
          created_at: nowIso,
          updated_at: nowIso,
        },
      })
      return
    }

    if (pathname === `/api/v1/public/orders/${ORDER_ID}/cancel` && method === 'POST') {
      const tokenParam = url.searchParams.get('token')
      if (tokenParam !== PUBLIC_TOKEN) {
        await route.fulfill({
          status: 403,
          json: { error: { code: 'FORBIDDEN', message: 'Token de acompanhamento inválido' } },
        })
        return
      }
      const body = (route.request().postDataJSON() ?? {}) as { reason?: string }
      const nowIso = new Date().toISOString()
      await route.fulfill({
        status: 200,
        json: {
          id: ORDER_ID,
          order_number: 1055,
          public_token: PUBLIC_TOKEN,
          origin: 'web',
          type: 'entrega',
          status: 'cancelado',
          payment_method: state.orderPaymentMethod,
          payment_status: 'pendente',
          subtotal_cents: 5200,
          delivery_fee_cents: 800,
          discount_cents: 0,
          total_cents: 6000,
          change_for_cents: state.orderChangeForCents,
          customer_name: 'Ana Souza',
          delivery_address: {
            street: 'Rua das Flores',
            number: '123',
            neighborhood: 'Centro',
            city: 'São Paulo',
            state: 'SP',
            zip_code: '01001-000',
          },
          notes: '',
          cancellation_reason: body.reason || 'Cancelado pelo cliente',
          scheduled_for: state.orderScheduledFor,
          reservation_expires_at: null,
          confirmed_at: null,
          cancelled_at: nowIso,
          items: [
            {
              id: '0193309a-3333-7000-8000-000000000001',
              product_id: PRODUCT_ID_1,
              product_variant_id: VARIANT_ID_1B,
              product_name: 'Brigadeiro Belga',
              variant_name: 'Caixa com 6',
              service_type: 'pronta_entrega',
              price_cents: 2600,
              quantity: 2,
              line_total_cents: 5200,
              notes: 'Sem granulado',
            },
          ],
          created_at: nowIso,
          updated_at: nowIso,
        },
      })
      return
    }

    if (pathname === `/api/v1/public/orders/${ORDER_ID}` && method === 'GET') {
      state.orderGetCalls += 1
      const confirmed = state.orderGetCalls >= state.pollConfirmOnCall
      const expiresAt = new Date(Date.now() + 15 * 60_000).toISOString()
      const nowIso = new Date().toISOString()

      await route.fulfill({
        status: 200,
        json: {
          id: ORDER_ID,
          order_number: 1055,
          public_token: PUBLIC_TOKEN,
          origin: 'loja_online',
          type: 'entrega',
          status: confirmed ? 'confirmado' : 'novo',
          payment_method: state.orderPaymentMethod,
          payment_status:
            confirmed && state.orderPaymentMethod === 'pix_online' ? 'pago' : 'pendente',
          subtotal_cents: 5200,
          delivery_fee_cents: 800,
          discount_cents: 0,
          total_cents: 6000,
          change_for_cents: state.orderChangeForCents,
          customer_name: 'Ana Souza',
          delivery_address: {
            street: 'Rua das Flores',
            number: '123',
            neighborhood: 'Centro',
            city: 'São Paulo',
            state: 'SP',
            zip_code: '01001-000',
          },
          notes: '',
          cancellation_reason: '',
          scheduled_for: state.orderScheduledFor,
          reservation_expires_at: state.orderPaymentMethod === 'pix_online' ? expiresAt : null,
          confirmed_at: confirmed ? nowIso : null,
          cancelled_at: null,
          items: [
            {
              id: '0193309a-8888-7000-8000-000000000001',
              product_id: PRODUCT_ID_1,
              product_variant_id: VARIANT_ID_1B,
              product_name: 'Brigadeiro Belga',
              variant_name: 'Caixa com 6',
              service_type: 'pronta_entrega',
              price_cents: 2600,
              quantity: 2,
              line_total_cents: 5200,
              notes: 'Sem granulado',
            },
          ],
          payment:
            state.orderPaymentMethod === 'pix_online'
              ? {
                  id: '0193309a-aaaa-7000-8000-000000000001',
                  provider: 'pix',
                  method: 'pix_online',
                  status: confirmed ? 'pago' : 'pendente',
                  amount_cents: 6000,
                  txid: 'PIX1055ABC',
                  qr_code_payload: SAMPLE_BR_CODE,
                  expires_at: expiresAt,
                  paid_at: confirmed ? nowIso : null,
                }
              : undefined,
          delivery: {
            id: '0193309a-bbbb-7000-8000-000000000001',
            status: 'pendente',
            driver_id: null,
            fee_cents: 800,
            estimated_minutes: 35,
            dispatched_at: null,
            delivered_at: null,
          },
          created_at: nowIso,
          updated_at: nowIso,
        },
      })
      return
    }

    await route.continue()
  })

  return state
}

test.describe('Artisan Store Web Storefront E2E', () => {
  test('1. Full Pix Online purchase journey with persistence, SEO JSON-LD, QR Code & auto-polling', async ({
    page,
  }) => {
    const state = await setupPublicApiMocks(page, { is_open_now: true, allow_scheduling: true })

    await page.goto('/')

    await expect(page.getByTestId('store-status-pill')).toContainText('Aberta agora')
    await expect(page.getByTestId('featured-products-grid')).toBeVisible()
    await expect(page.getByTestId('featured-products-grid')).toContainText('Brigadeiro Belga')

    const homeJsonLd = await page.locator('script[type="application/ld+json"]').allTextContents()
    expect(homeJsonLd.some((raw) => raw.includes('Bakery'))).toBe(true)

    await page.getByTestId('hero-menu-cta').click()
    await expect(page).toHaveURL(/\/cardapio/)

    // Category filter
    await page.getByTestId('category-pill-bolos').click()
    await expect(page.getByTestId('product-card')).toHaveCount(1)
    await expect(page.getByTestId('product-card').first()).toContainText('Bolo de Pistache')

    // Service type filter + empty reset
    await page.getByTestId('filter-service-pronta_entrega').click()
    await expect(page.getByTestId('menu-empty-state')).toBeVisible()
    await page.getByTestId('reset-filters-button').click()

    // Search filter
    await page.getByTestId('menu-search-input').fill('Brigadeiro')
    await expect(page.getByTestId('product-card')).toHaveCount(1)
    await page.getByTestId('product-card').first().click()

    await expect(page).toHaveURL(/\/produtos\/brigadeiro-belga/)

    // Product JSON-LD
    const productJsonLd = await page.locator('script[type="application/ld+json"]').allTextContents()
    expect(productJsonLd.some((raw) => raw.includes('"Product"'))).toBe(true)

    // Select second variant (available_stock = 2) and test stock cap on stepper
    await page.getByTestId(`variant-option-${VARIANT_ID_1B}`).click()
    await page.getByTestId('qty-increment').click()
    await expect(page.getByTestId('qty-value')).toHaveText('2')
    await expect(page.getByTestId('qty-increment')).toBeDisabled()

    await page.getByTestId('product-notes-input').fill('Sem granulado')
    await page.getByTestId('add-to-cart-button').click()
    await expect(page.getByTestId('added-to-cart-feedback')).toBeVisible()
    await expect(page.getByTestId('cart-count-badge')).toHaveText('2')

    // Reload page and confirm cart persists from localStorage
    await page.reload()
    await expect(page.getByTestId('cart-count-badge')).toHaveText('2')

    await page.goto('/checkout')
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 52,00')

    await page.getByTestId('customer-name-input').fill('Ana Souza')
    await page.getByTestId('customer-phone-input').fill('11999998888')
    await page.getByTestId('customer-email-input').fill('ana@exemplo.com')

    await page.getByTestId('address-zip-input').fill('01001000')
    await page.getByTestId('quote-delivery-button').click()
    await expect(page.getByTestId('delivery-quote-result')).toContainText('Centro')
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 60,00')

    await page.getByTestId('address-street-input').fill('Rua das Flores')
    await page.getByTestId('address-number-input').fill('123')
    await page.getByTestId('address-neighborhood-input').fill('Centro')
    await page.getByTestId('address-city-input').fill('São Paulo')
    await page.getByTestId('address-state-input').fill('SP')

    await page.getByTestId('payment-method-pix_online').click()
    await page.getByTestId('submit-order-button').click()

    await expect(page).toHaveURL(new RegExp(`/pedidos/${ORDER_ID}\\?token=${PUBLIC_TOKEN}`))
    expect(state.lastIdempotencyKey).toBeTruthy()
    expect((state.lastIdempotencyKey ?? '').length).toBeGreaterThanOrEqual(8)

    // Tracking page: noindex, QR Code SVG, Copia-e-Cola, countdown, and auto-polling novo -> confirmado
    const robotsContent = await page.locator('meta[name="robots"]').getAttribute('content')
    expect(robotsContent).toContain('noindex')

    await expect(page.getByTestId('order-status-badge')).toContainText('Novo')
    await expect(page.getByTestId('pix-qr-svg').locator('svg')).toBeVisible()
    await expect(page.getByTestId('pix-payload-text')).toHaveText(SAMPLE_BR_CODE)
    await expect(page.getByTestId('pix-countdown')).toContainText('Expira em')

    // Arm the next poll (even if Vite dep-optimization reloaded once on cold CI) to confirm payment
    state.pollConfirmOnCall = state.orderGetCalls + 1

    // Auto-polling fires every 10s and transitions status novo -> confirmado
    await expect(page.getByTestId('order-status-badge')).toContainText('Confirmado', {
      timeout: 15_000,
    })
    await expect(page.getByTestId('payment-status-badge')).toContainText('Pago')
  })

  test('2. Out-of-coverage CEP 409 error and cash-on-delivery troco validation', async ({
    page,
  }) => {
    const state = await setupPublicApiMocks(page, { is_open_now: true, allow_scheduling: true })

    await page.goto('/produtos/brigadeiro-belga')
    await page.getByTestId('add-to-cart-button').click()
    await page.goto('/checkout')
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 18,00')

    // Out-of-coverage CEP
    await page.getByTestId('address-zip-input').fill('99999000')
    await page.getByTestId('quote-delivery-button').click()
    await expect(page.getByTestId('delivery-quote-error')).toContainText('fora da área')

    // Valid CEP
    await page.getByTestId('address-zip-input').fill('01001000')
    await page.getByTestId('quote-delivery-button').click()
    await expect(page.getByTestId('delivery-quote-result')).toBeVisible()
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 26,00')

    await page.getByTestId('customer-name-input').fill('Carlos Lima')
    await page.getByTestId('customer-phone-input').fill('11988887777')
    await page.getByTestId('address-street-input').fill('Rua das Flores')
    await page.getByTestId('address-number-input').fill('45')
    await page.getByTestId('address-neighborhood-input').fill('Centro')
    await page.getByTestId('address-city-input').fill('São Paulo')
    await page.getByTestId('address-state-input').fill('SP')

    // Select dinheiro_entrega and provide change_for_cents < total_cents (R$ 20,00 < R$ 26,00)
    await page.getByTestId('payment-method-dinheiro_entrega').click()
    const changeInput = page.locator('#change-for-cents')
    await changeInput.fill('2000')
    await page.getByTestId('submit-order-button').click()

    await expect(page.getByTestId('checkout-submit-error')).toBeVisible()
    await expect(page.locator('#change-for-cents-error')).toContainText('maior ou igual')
    expect(state.lastOrderPayload).toBeNull()

    // Fix change_for_cents >= total_cents (R$ 50,00 >= R$ 26,00)
    await changeInput.fill('5000')
    await page.getByTestId('submit-order-button').click()

    await expect(page).toHaveURL(new RegExp(`/pedidos/${ORDER_ID}`))
    expect(state.orderPaymentMethod).toBe('dinheiro_entrega')
    expect(state.orderChangeForCents).toBe(5000)
  })

  test('3a. Closed store with allow_scheduling=true shows banner and accepts future scheduled order', async ({
    page,
  }) => {
    const state = await setupPublicApiMocks(page, { is_open_now: false, allow_scheduling: true })

    await page.goto('/')
    await expect(page.getByTestId('store-closed-banner')).toContainText('Loja fechada no momento')
    await expect(page.getByTestId('store-closed-banner')).toContainText('agendar')

    await page.goto('/produtos/brigadeiro-belga')
    await page.getByTestId('add-to-cart-button').click()
    await page.goto('/checkout')
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 18,00')

    await expect(page.getByTestId('scheduled-for-input')).toBeVisible()

    await page.getByTestId('customer-name-input').fill('Mariana Costa')
    await page.getByTestId('customer-phone-input').fill('11977776666')
    await page.getByTestId('order-type-retirada').click()

    // Submitting without scheduled_for fails validation
    await page.getByTestId('submit-order-button').click()
    await expect(page.getByTestId('checkout-submit-error')).toBeVisible()
    expect(state.lastOrderPayload).toBeNull()

    // Future scheduled datetime (2 days ahead at 14:00)
    const future = new Date(Date.now() + 48 * 3600_000)
    const yyyy = future.getUTCFullYear()
    const mm = String(future.getUTCMonth() + 1).padStart(2, '0')
    const dd = String(future.getUTCDate()).padStart(2, '0')
    await page.getByTestId('scheduled-for-input').fill(`${yyyy}-${mm}-${dd}T14:00`)

    await page.getByTestId('submit-order-button').click()
    await expect(page).toHaveURL(new RegExp(`/pedidos/${ORDER_ID}`))
    expect(state.orderScheduledFor).toBeTruthy()
  })

  test('3b. Closed store with allow_scheduling=false blocks checkout submission', async ({
    page,
  }) => {
    await setupPublicApiMocks(page, { is_open_now: false, allow_scheduling: false })

    await page.goto('/')
    await expect(page.getByTestId('store-closed-banner')).toContainText('Loja fechada no momento')

    await page.goto('/produtos/brigadeiro-belga')
    await page.getByTestId('add-to-cart-button').click()
    await page.goto('/checkout')
    await expect(page.getByTestId('checkout-total')).toContainText('R$ 18,00')

    await expect(page.getByTestId('checkout-closed-blocked')).toBeVisible()
    await expect(page.getByTestId('submit-order-button')).toBeDisabled()
  })

  test('4. Sitemap XML, Privacy LGPD page & mobile responsive sticky cart drawer', async ({
    page,
    request,
  }) => {
    // Sitemap XML endpoint
    const sitemapResp = await request.get('/sitemap.xml')
    expect(sitemapResp.status()).toBe(200)
    expect(sitemapResp.headers()['content-type']).toContain('application/xml')
    const xml = await sitemapResp.text()
    expect(xml).toContain('<urlset')
    expect(xml).toContain('/cardapio</loc>')
    expect(xml).toContain('/privacidade</loc>')

    await setupPublicApiMocks(page, { is_open_now: true, allow_scheduling: true })

    // Privacy page
    await page.goto('/privacidade')
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Privacidade')
    await expect(page.locator('main')).toContainText('LGPD')
    await expect(page.locator('main')).toContainText('localStorage')

    // Mobile viewport (375x812) sticky cart bar & drawer
    await page.setViewportSize({ width: 375, height: 812 })
    await page.goto('/produtos/brigadeiro-belga')
    await page.getByTestId('add-to-cart-button').click()

    const mobileBar = page.getByTestId('mobile-cart-bar')
    await expect(mobileBar).toBeVisible()
    await mobileBar.locator('button').click()

    await expect(page.getByTestId('cart-drawer')).toBeVisible()
    await expect(page.getByTestId('cart-drawer-item')).toHaveCount(1)
    await expect(page.getByTestId('cart-drawer-subtotal')).toContainText('R$ 18,00')

    const hasHorizontalOverflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    )
    expect(hasHorizontalOverflow).toBe(false)
  })

  test('5. Customer self-cancellation while novo and WhatsApp contact after confirmation', async ({
    page,
  }) => {
    // 5a: Order in status novo can be self-cancelled via modal
    const state = await setupPublicApiMocks(page, {
      is_open_now: true,
      allow_scheduling: true,
      pollConfirmOnCall: 99,
    })

    await page.goto(`/pedidos/${ORDER_ID}?token=${PUBLIC_TOKEN}`)
    await expect(page.getByTestId('order-status-badge')).toContainText('Novo')
    await expect(page.getByTestId('open-cancel-order-button')).toBeVisible()

    await page.getByTestId('open-cancel-order-button').click()
    await expect(page.getByTestId('cancel-order-modal')).toBeVisible()
    await page.getByTestId('cancel-reason-input').fill('Comprei por engano')
    await page.getByTestId('confirm-cancel-order-button').click()

    await expect(page.getByTestId('cancel-order-modal')).toBeHidden()
    await expect(page.getByTestId('order-status-badge')).toContainText('Cancelado')
    await expect(page.getByTestId('order-timeline')).toContainText('Comprei por engano')
    await expect(page.getByTestId('open-cancel-order-button')).toBeHidden()

    // 5b: Confirmed order hides self-cancel and shows pre-filled WhatsApp contact link
    state.pollConfirmOnCall = 1

    await page.goto(`/pedidos/${ORDER_ID}?token=${PUBLIC_TOKEN}`)
    await expect(page.getByTestId('order-status-badge')).toContainText('Confirmado')
    await expect(page.getByTestId('open-cancel-order-button')).toBeHidden()
    await expect(page.getByTestId('contact-to-cancel-box')).toBeVisible()
    await expect(page.getByTestId('whatsapp-cancel-link')).toHaveAttribute(
      'href',
      /wa\.me\/5511999998888.*1055/,
    )
  })
})
