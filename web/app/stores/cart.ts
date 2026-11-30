import { defineStore } from 'pinia'
import type { components } from '~/types/api'
import type { ServiceType } from '~/utils/format'

type PublicMenuResponse = components['schemas']['PublicMenuResponse']
type PublicProductResponse = components['schemas']['PublicProductResponse']
type PublicVariantResponse = components['schemas']['PublicVariantResponse']

export const CART_STORAGE_KEY = 'artisan-store:cart:v1'
export const RECENT_ORDER_STORAGE_KEY = 'artisan-store:recent-order:v1'

export interface CartItem {
  productId: string
  productVariantId: string
  productSlug: string
  productName: string
  variantName: string
  serviceType: ServiceType
  unitPriceCents: number
  availableStock: number
  imageUrl: string | null
  quantity: number
  notes: string
}

export interface AddCartItemInput {
  productId: string
  productVariantId: string
  productSlug: string
  productName: string
  variantName: string
  serviceType: ServiceType
  unitPriceCents: number
  availableStock: number
  inStock?: boolean
  imageUrl: string | null
  quantity: number
  notes?: string
}

export interface AddCartItemResult {
  added: boolean
  capped: boolean
  quantity: number
}

export interface RecentOrderTracking {
  orderId: string
  orderNumber: number
  publicToken: string
  createdAt: string
}

export interface CartReconciliationNotice {
  type: 'price_changed' | 'quantity_adjusted' | 'item_removed'
  productVariantId: string
  productName: string
  variantName: string
  message: string
  previousPriceCents?: number
  newPriceCents?: number
  previousQuantity?: number
  newQuantity?: number
}

function normalizeNotes(notes?: string): string {
  return (notes ?? '').trim()
}

function isSameLine(item: CartItem, variantId: string, notes: string): boolean {
  return item.productVariantId === variantId && item.notes === notes
}

function getLineMaxQuantity(serviceType: ServiceType, availableStock: number): number {
  if (serviceType === 'pronta_entrega') {
    return Math.max(0, Math.trunc(availableStock))
  }
  return Number.MAX_SAFE_INTEGER
}

function isBrowserStorageAvailable(): boolean {
  return typeof window !== 'undefined' && typeof window.localStorage !== 'undefined'
}

export const useCartStore = defineStore('cart', {
  state: () => ({
    items: [] as CartItem[],
    recentOrder: null as RecentOrderTracking | null,
    hydrated: false,
    drawerOpen: false,
  }),

  getters: {
    itemCount: (state): number =>
      state.items.reduce((sum, item) => sum + Math.max(0, Math.trunc(item.quantity)), 0),

    subtotalCents: (state): number =>
      state.items.reduce(
        (sum, item) => sum + Math.trunc(item.unitPriceCents) * Math.trunc(item.quantity),
        0,
      ),

    isEmpty: (state): boolean => state.items.length === 0,
  },

  actions: {
    /**
     * Hidrata o carrinho e o último pedido a partir do localStorage apenas no cliente (evita mismatch SSR).
     */
    hydrate(): void {
      if (this.hydrated || !isBrowserStorageAvailable()) return

      try {
        const rawCart = window.localStorage.getItem(CART_STORAGE_KEY)
        if (rawCart) {
          const parsed = JSON.parse(rawCart)
          if (Array.isArray(parsed)) {
            this.items = parsed
              .filter(
                (entry): entry is CartItem =>
                  Boolean(entry) &&
                  typeof entry.productVariantId === 'string' &&
                  typeof entry.productId === 'string' &&
                  typeof entry.unitPriceCents === 'number' &&
                  typeof entry.quantity === 'number' &&
                  entry.quantity > 0,
              )
              .map((entry) => ({
                ...entry,
                notes: normalizeNotes(entry.notes),
                unitPriceCents: Math.max(0, Math.trunc(entry.unitPriceCents)),
                availableStock: Math.max(0, Math.trunc(entry.availableStock ?? 0)),
                quantity: Math.max(1, Math.trunc(entry.quantity)),
              }))
          }
        }
      } catch {
        this.items = []
      }

      try {
        const rawRecent = window.localStorage.getItem(RECENT_ORDER_STORAGE_KEY)
        if (rawRecent) {
          const parsed = JSON.parse(rawRecent) as Partial<RecentOrderTracking>
          if (
            parsed &&
            typeof parsed.orderId === 'string' &&
            typeof parsed.orderNumber === 'number' &&
            typeof parsed.publicToken === 'string'
          ) {
            this.recentOrder = {
              orderId: parsed.orderId,
              orderNumber: parsed.orderNumber,
              publicToken: parsed.publicToken,
              createdAt: typeof parsed.createdAt === 'string' ? parsed.createdAt : '',
            }
          }
        }
      } catch {
        this.recentOrder = null
      }

      this.hydrated = true
    },

    persistCart(): void {
      if (!isBrowserStorageAvailable()) return
      try {
        window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(this.items))
      } catch {
        // Ignora falha de cota do storage sem quebrar o fluxo de compra.
      }
    },

    openDrawer(): void {
      this.drawerOpen = true
    },

    closeDrawer(): void {
      this.drawerOpen = false
    },

    addItem(input: AddCartItemInput): AddCartItemResult {
      const notes = normalizeNotes(input.notes)
      const requestedQty = Math.max(1, Math.trunc(input.quantity))
      const inStock =
        input.inStock ?? (input.serviceType === 'sob_encomenda' || input.availableStock > 0)

      if (!inStock) {
        return { added: false, capped: false, quantity: 0 }
      }

      const maxQty = getLineMaxQuantity(input.serviceType, input.availableStock)
      if (maxQty <= 0) {
        return { added: false, capped: false, quantity: 0 }
      }

      const existing = this.items.find((item) => isSameLine(item, input.productVariantId, notes))

      if (existing) {
        const nextTotal = existing.quantity + requestedQty
        const capped = nextTotal > maxQty
        const finalQty = Math.min(nextTotal, maxQty)
        existing.quantity = finalQty
        existing.unitPriceCents = Math.max(0, Math.trunc(input.unitPriceCents))
        existing.availableStock = Math.max(0, Math.trunc(input.availableStock))
        existing.imageUrl = input.imageUrl
        this.persistCart()
        return { added: true, capped, quantity: finalQty }
      }

      const capped = requestedQty > maxQty
      const finalQty = Math.min(requestedQty, maxQty)
      this.items.push({
        productId: input.productId,
        productVariantId: input.productVariantId,
        productSlug: input.productSlug,
        productName: input.productName,
        variantName: input.variantName,
        serviceType: input.serviceType,
        unitPriceCents: Math.max(0, Math.trunc(input.unitPriceCents)),
        availableStock: Math.max(0, Math.trunc(input.availableStock)),
        imageUrl: input.imageUrl,
        quantity: finalQty,
        notes,
      })
      this.persistCart()
      return { added: true, capped, quantity: finalQty }
    },

    updateQuantity(productVariantId: string, notes: string, quantity: number): void {
      const normalized = normalizeNotes(notes)
      const index = this.items.findIndex((item) => isSameLine(item, productVariantId, normalized))
      if (index === -1) return

      const target = this.items[index]
      if (!target) return

      const next = Math.trunc(quantity)
      if (next <= 0) {
        this.items.splice(index, 1)
        this.persistCart()
        return
      }

      const maxQty = getLineMaxQuantity(target.serviceType, target.availableStock)
      target.quantity = maxQty > 0 ? Math.min(next, maxQty) : next
      this.persistCart()
    },

    removeItem(productVariantId: string, notes = ''): void {
      const normalized = normalizeNotes(notes)
      this.items = this.items.filter((item) => !isSameLine(item, productVariantId, normalized))
      this.persistCart()
    },

    clear(): void {
      this.items = []
      this.persistCart()
    },

    saveRecentOrder(tracking: RecentOrderTracking): void {
      this.recentOrder = tracking
      if (!isBrowserStorageAvailable()) return
      try {
        window.localStorage.setItem(RECENT_ORDER_STORAGE_KEY, JSON.stringify(tracking))
      } catch {
        // Ignora erro de storage.
      }
    },

    clearRecentOrder(): void {
      this.recentOrder = null
      if (!isBrowserStorageAvailable()) return
      try {
        window.localStorage.removeItem(RECENT_ORDER_STORAGE_KEY)
      } catch {
        // Ignora erro de storage.
      }
    },

    /**
     * Reconcilia preços e estoque dos itens no carrinho com os dados atuais do cardápio público.
     */
    reconcileWithMenu(menu: PublicMenuResponse): CartReconciliationNotice[] {
      const notices: CartReconciliationNotice[] = []
      const catalogMap = new Map<
        string,
        { product: PublicProductResponse; variant: PublicVariantResponse }
      >()

      for (const category of menu.categories ?? []) {
        for (const product of category.products ?? []) {
          for (const variant of product.variants ?? []) {
            catalogMap.set(variant.id, { product, variant })
          }
        }
      }

      const nextItems: CartItem[] = []

      for (const item of this.items) {
        const match = catalogMap.get(item.productVariantId)
        if (!match || !match.variant.in_stock) {
          notices.push({
            type: 'item_removed',
            productVariantId: item.productVariantId,
            productName: item.productName,
            variantName: item.variantName,
            message: `${item.productName} (${item.variantName}) não está mais disponível e foi removido da sacola.`,
          })
          continue
        }

        const { product, variant } = match
        const updatedItem: CartItem = {
          ...item,
          productName: product.name,
          productSlug: product.slug,
          variantName: variant.name,
          serviceType: product.service_type,
          imageUrl: product.image_url ?? item.imageUrl,
          availableStock: variant.available_stock,
        }

        if (variant.price_cents !== item.unitPriceCents) {
          notices.push({
            type: 'price_changed',
            productVariantId: item.productVariantId,
            productName: product.name,
            variantName: variant.name,
            previousPriceCents: item.unitPriceCents,
            newPriceCents: variant.price_cents,
            message: `O preço de ${product.name} (${variant.name}) foi atualizado.`,
          })
          updatedItem.unitPriceCents = variant.price_cents
        }

        if (product.service_type === 'pronta_entrega') {
          if (variant.available_stock <= 0) {
            notices.push({
              type: 'item_removed',
              productVariantId: item.productVariantId,
              productName: product.name,
              variantName: variant.name,
              message: `${product.name} (${variant.name}) esgotou e foi removido da sacola.`,
            })
            continue
          }

          if (updatedItem.quantity > variant.available_stock) {
            notices.push({
              type: 'quantity_adjusted',
              productVariantId: item.productVariantId,
              productName: product.name,
              variantName: variant.name,
              previousQuantity: updatedItem.quantity,
              newQuantity: variant.available_stock,
              message: `A quantidade de ${product.name} (${variant.name}) foi ajustada para ${variant.available_stock} (estoque disponível).`,
            })
            updatedItem.quantity = variant.available_stock
          }
        }

        nextItems.push(updatedItem)
      }

      if (notices.length > 0 || nextItems.length !== this.items.length) {
        this.items = nextItems
        this.persistCart()
      }

      return notices
    },
  },
})
