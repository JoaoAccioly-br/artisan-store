import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PublicMenuResponse } from '~/composables/usePublicApi'
import {
  CART_STORAGE_KEY,
  RECENT_ORDER_STORAGE_KEY,
  useCartStore,
  type AddCartItemInput,
} from '~/stores/cart'

function makeItem(overrides: Partial<AddCartItemInput> = {}): AddCartItemInput {
  return {
    productId: 'prod-1',
    productVariantId: 'var-1',
    productSlug: 'brigadeiro-belga',
    productName: 'Brigadeiro Belga',
    variantName: 'Caixa com 6',
    serviceType: 'pronta_entrega',
    unitPriceCents: 2400,
    availableStock: 5,
    inStock: true,
    imageUrl: null,
    quantity: 1,
    notes: '',
    ...overrides,
  }
}

describe('useCartStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    window.localStorage.clear()
  })

  it('adds and merges items by productVariantId + trimmed notes while respecting ready stock caps', () => {
    const cart = useCartStore()

    const first = cart.addItem(makeItem({ quantity: 2, notes: '  Sem granulado  ' }))
    expect(first).toEqual({ added: true, capped: false, quantity: 2 })
    expect(cart.items).toHaveLength(1)
    expect(cart.items[0]?.notes).toBe('Sem granulado')

    // Same variant + same trimmed notes merges quantity
    const merged = cart.addItem(makeItem({ quantity: 2, notes: 'Sem granulado' }))
    expect(merged).toEqual({ added: true, capped: false, quantity: 4 })
    expect(cart.items).toHaveLength(1)

    // Same variant + different notes creates separate line item
    const separate = cart.addItem(makeItem({ quantity: 1, notes: 'Para presente' }))
    expect(separate).toEqual({ added: true, capped: false, quantity: 1 })
    expect(cart.items).toHaveLength(2)

    // Exceeding availableStock caps line item at availableStock
    const capped = cart.addItem(makeItem({ quantity: 10, notes: 'Sem granulado' }))
    expect(capped).toEqual({ added: true, capped: true, quantity: 5 })
    expect(cart.itemCount).toBe(6)
    expect(cart.subtotalCents).toBe(6 * 2400)
  })

  it('allows sob_encomenda items even when availableStock is 0', () => {
    const cart = useCartStore()
    const result = cart.addItem(
      makeItem({
        productVariantId: 'var-order',
        serviceType: 'sob_encomenda',
        availableStock: 0,
        inStock: true,
        quantity: 3,
      }),
    )

    expect(result).toEqual({ added: true, capped: false, quantity: 3 })
    expect(cart.itemCount).toBe(3)
  })

  it('updates quantities, removes when <= 0, and clears cart', () => {
    const cart = useCartStore()
    cart.addItem(makeItem({ quantity: 2, notes: '' }))
    cart.addItem(makeItem({ productVariantId: 'var-2', quantity: 1, notes: '' }))

    cart.updateQuantity('var-1', '', 10)
    expect(cart.items[0]?.quantity).toBe(5)

    cart.updateQuantity('var-1', '', 0)
    expect(cart.items).toHaveLength(1)
    expect(cart.items[0]?.productVariantId).toBe('var-2')

    cart.removeItem('var-2', '')
    expect(cart.isEmpty).toBe(true)

    cart.addItem(makeItem({ quantity: 1 }))
    cart.clear()
    expect(cart.isEmpty).toBe(true)
    expect(JSON.parse(window.localStorage.getItem(CART_STORAGE_KEY) || '[]')).toEqual([])
  })

  it('hydrates safely from localStorage on client without failing on SSR or malformed JSON', () => {
    window.localStorage.setItem(
      CART_STORAGE_KEY,
      JSON.stringify([
        {
          productId: 'prod-1',
          productVariantId: 'var-1',
          productSlug: 'torta-limao',
          productName: 'Torta de Limão',
          variantName: 'Fatia',
          serviceType: 'pronta_entrega',
          unitPriceCents: 1850,
          availableStock: 4,
          imageUrl: null,
          quantity: 2,
          notes: '  Sem merengue ',
        },
        { invalid: true },
      ]),
    )

    const cart = useCartStore()
    expect(cart.hydrated).toBe(false)
    expect(cart.items).toEqual([])

    cart.hydrate()
    expect(cart.hydrated).toBe(true)
    expect(cart.items).toHaveLength(1)
    expect(cart.items[0]?.notes).toBe('Sem merengue')
    expect(cart.subtotalCents).toBe(3700)

    // Corrupted JSON does not throw
    setActivePinia(createPinia())
    window.localStorage.setItem(CART_STORAGE_KEY, '{not-json')
    const brokenCart = useCartStore()
    brokenCart.hydrate()
    expect(brokenCart.hydrated).toBe(true)
    expect(brokenCart.items).toEqual([])
  })

  it('is safe when window is undefined during SSR', () => {
    const originalWindow = globalThis.window
    vi.stubGlobal('window', undefined)
    try {
      const cart = useCartStore()
      cart.hydrate()
      expect(cart.hydrated).toBe(false)
      cart.persistCart()
    } finally {
      vi.stubGlobal('window', originalWindow)
    }
  })

  it('reconciles cart items against fresh menu (price changes, stock caps, removed items)', () => {
    const cart = useCartStore()
    cart.addItem(makeItem({ productVariantId: 'var-price', unitPriceCents: 2000, quantity: 2 }))
    cart.addItem(
      makeItem({
        productVariantId: 'var-stock',
        productName: 'Bolo de Cenoura',
        availableStock: 10,
        quantity: 6,
      }),
    )
    cart.addItem(
      makeItem({
        productVariantId: 'var-gone',
        productName: 'Pudim',
        quantity: 1,
      }),
    )

    const freshMenu: PublicMenuResponse = {
      categories: [
        {
          id: 'cat-1',
          name: 'Doces',
          slug: 'doces',
          sort_order: 1,
          products: [
            {
              id: 'prod-1',
              category_id: 'cat-1',
              category_name: 'Doces',
              category_slug: 'doces',
              name: 'Brigadeiro Belga',
              slug: 'brigadeiro-belga',
              description: '',
              service_type: 'pronta_entrega',
              prep_time_minutes: 0,
              featured: true,
              in_stock: true,
              variants: [
                {
                  id: 'var-price',
                  name: 'Caixa com 6',
                  price_cents: 2500,
                  in_stock: true,
                  available_stock: 10,
                  sort_order: 1,
                },
                {
                  id: 'var-stock',
                  name: 'Inteiro',
                  price_cents: 2400,
                  in_stock: true,
                  available_stock: 3,
                  sort_order: 2,
                },
              ],
            },
          ],
        },
      ],
    }

    const notices = cart.reconcileWithMenu(freshMenu)
    expect(notices.map((n) => n.type)).toEqual([
      'price_changed',
      'quantity_adjusted',
      'item_removed',
    ])
    expect(cart.items).toHaveLength(2)
    expect(cart.items[0]?.unitPriceCents).toBe(2500)
    expect(cart.items[1]?.quantity).toBe(3)
  })

  it('saves, hydrates and clears recent order tracking in localStorage', () => {
    const cart = useCartStore()
    cart.saveRecentOrder({
      orderId: '0193309a-9e84-7654-8fe4-99dc0f612345',
      orderNumber: 1042,
      publicToken: 'secret-token-1234567890',
      createdAt: '2026-11-29T15:00:00Z',
    })

    expect(window.localStorage.getItem(RECENT_ORDER_STORAGE_KEY)).toContain('1042')

    setActivePinia(createPinia())
    const nextCart = useCartStore()
    nextCart.hydrate()
    expect(nextCart.recentOrder?.orderNumber).toBe(1042)
    expect(nextCart.recentOrder?.publicToken).toBe('secret-token-1234567890')

    nextCart.clearRecentOrder()
    expect(nextCart.recentOrder).toBeNull()
    expect(window.localStorage.getItem(RECENT_ORDER_STORAGE_KEY)).toBeNull()
  })
})
