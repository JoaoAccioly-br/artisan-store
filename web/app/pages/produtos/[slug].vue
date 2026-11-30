<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Check, Clock, Minus, Plus, ShoppingBag } from 'lucide-vue-next'
import type { PublicVariantResponse } from '~/composables/usePublicApi'
import { toPublicApiError, usePublicApi } from '~/composables/usePublicApi'
import { useCartStore } from '~/stores/cart'
import { useStoreInfoStore } from '~/stores/storeInfo'
import { formatBRL, serviceTypeLabel } from '~/utils/format'

const route = useRoute()
const config = useRuntimeConfig()
const api = usePublicApi()
const cart = useCartStore()
const storeInfo = useStoreInfoStore()

const slugParam = computed(() => String(route.params.slug ?? ''))

const {
  data: product,
  pending,
  error,
  refresh,
} = await useAsyncData(
  () => `public-product-${slugParam.value}`,
  () => api.getProduct(slugParam.value),
  { watch: [slugParam] },
)

const selectedVariantId = ref('')
const quantity = ref(1)
const notes = ref('')
const imageFailed = ref(false)
const addedFeedback = ref(false)
const cappedNotice = ref(false)

watch(
  product,
  (next) => {
    imageFailed.value = false
    addedFeedback.value = false
    cappedNotice.value = false
    quantity.value = 1
    notes.value = ''

    const variants = next?.variants ?? []
    const firstAvailable = variants.find((v) => v.in_stock)
    selectedVariantId.value = firstAvailable?.id ?? variants[0]?.id ?? ''
  },
  { immediate: true },
)

const selectedVariant = computed<PublicVariantResponse | null>(() => {
  const variants = product.value?.variants ?? []
  return variants.find((v) => v.id === selectedVariantId.value) ?? null
})

const isReadyStock = computed(() => product.value?.service_type === 'pronta_entrega')

const maxQuantity = computed(() => {
  if (!product.value || !selectedVariant.value) return 1
  if (!isReadyStock.value) return 99
  return Math.max(0, selectedVariant.value.available_stock)
})

const canPurchaseSelected = computed(() => {
  if (!selectedVariant.value) return false
  if (!selectedVariant.value.in_stock) return false
  if (isReadyStock.value && selectedVariant.value.available_stock <= 0) return false
  return true
})

watch(selectedVariant, () => {
  addedFeedback.value = false
  cappedNotice.value = false
  if (isReadyStock.value && maxQuantity.value > 0 && quantity.value > maxQuantity.value) {
    quantity.value = maxQuantity.value
  } else if (quantity.value < 1) {
    quantity.value = 1
  }
})

function decrementQty(): void {
  if (quantity.value > 1) {
    quantity.value -= 1
  }
}

function incrementQty(): void {
  if (quantity.value < maxQuantity.value) {
    quantity.value += 1
  }
}

function handleAddToCart(): void {
  if (!product.value || !selectedVariant.value || !canPurchaseSelected.value) return

  const result = cart.addItem({
    productId: product.value.id,
    productVariantId: selectedVariant.value.id,
    productSlug: product.value.slug,
    productName: product.value.name,
    variantName: selectedVariant.value.name,
    serviceType: product.value.service_type,
    unitPriceCents: selectedVariant.value.price_cents,
    availableStock: selectedVariant.value.available_stock,
    inStock: selectedVariant.value.in_stock,
    imageUrl: product.value.image_url ?? null,
    quantity: quantity.value,
    notes: notes.value,
  })

  if (result.added) {
    addedFeedback.value = true
    cappedNotice.value = result.capped
  }
}

const resolvedImageUrl = computed(() => {
  if (imageFailed.value || !product.value) return null
  return api.resolveImageUrl(product.value.image_url)
})

const errorInfo = computed(() => {
  if (!error.value) return null
  return toPublicApiError(error.value)
})

onMounted(() => {
  if (
    !product.value &&
    errorInfo.value &&
    errorInfo.value.status !== 400 &&
    errorInfo.value.status !== 403 &&
    errorInfo.value.status !== 404
  ) {
    void refresh()
  }
})

const siteUrl = computed(() =>
  (config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''),
)

useSeoMeta({
  title: () =>
    product.value ? `${product.value.name} — ${storeInfo.storeName}` : storeInfo.storeName,
  description: () =>
    product.value?.description || 'Doce artesanal preparado com ingredientes selecionados.',
  ogTitle: () => (product.value ? `${product.value.name} — ${storeInfo.storeName}` : undefined),
  ogDescription: () => product.value?.description || undefined,
})

useHead(() => {
  if (!product.value) return {}

  const prices = product.value.variants.map((v) => v.price_cents)
  const lowCents = prices.length > 0 ? Math.min(...prices) : 0
  const highCents = prices.length > 0 ? Math.max(...prices) : 0

  const formatSchemaPrice = (cents: number): string => {
    const whole = Math.trunc(cents / 100)
    const frac = String(Math.abs(cents % 100)).padStart(2, '0')
    return `${whole}.${frac}`
  }

  const productSchema = {
    '@context': 'https://schema.org',
    '@type': 'Product',
    name: product.value.name,
    description: product.value.description || undefined,
    image: resolvedImageUrl.value || undefined,
    category: product.value.category_name,
    offers:
      prices.length > 1
        ? {
            '@type': 'AggregateOffer',
            priceCurrency: 'BRL',
            lowPrice: formatSchemaPrice(lowCents),
            highPrice: formatSchemaPrice(highCents),
            offerCount: product.value.variants.length,
            availability: product.value.in_stock
              ? 'https://schema.org/InStock'
              : 'https://schema.org/OutOfStock',
          }
        : {
            '@type': 'Offer',
            priceCurrency: 'BRL',
            price: formatSchemaPrice(lowCents),
            availability: product.value.in_stock
              ? 'https://schema.org/InStock'
              : 'https://schema.org/OutOfStock',
          },
  }

  return {
    link: [
      {
        rel: 'canonical',
        href: `${siteUrl.value}/produtos/${encodeURIComponent(product.value.slug)}`,
      },
    ],
    script: [
      {
        type: 'application/ld+json',
        innerHTML: JSON.stringify(productSchema),
      },
    ],
  }
})
</script>

<template>
  <div>
    <StoreClosedBanner
      v-if="storeInfo.store"
      :is-open-now="storeInfo.isOpenNow"
      :allow-scheduling="storeInfo.allowScheduling"
    />

    <div class="mx-auto max-w-5xl px-4 py-8 sm:px-6 sm:py-10">
      <nav aria-label="Breadcrumb" class="mb-6 flex items-center gap-2 text-xs text-cacao-700">
        <NuxtLink
          to="/cardapio"
          class="inline-flex min-h-10 items-center gap-1.5 font-semibold hover:text-caramel-700"
        >
          <ArrowLeft class="h-4 w-4" aria-hidden="true" />
          <span>Voltar para o cardápio</span>
        </NuxtLink>
      </nav>

      <div v-if="pending" class="grid gap-8 md:grid-cols-2">
        <div class="aspect-square animate-pulse rounded-3xl bg-white" />
        <div class="space-y-4">
          <div class="h-8 w-3/4 animate-pulse rounded-xl bg-white" />
          <div class="h-24 animate-pulse rounded-xl bg-white" />
        </div>
      </div>

      <div
        v-else-if="errorInfo"
        role="alert"
        class="rounded-3xl border border-linen-200 bg-white p-8 text-center"
      >
        <h1 class="font-display text-2xl font-bold text-cacao-900">
          {{ errorInfo.status === 404 ? 'Produto não encontrado' : 'Erro ao carregar produto' }}
        </h1>
        <p class="mt-2 text-sm text-cacao-700">{{ errorInfo.message }}</p>
        <div class="mt-6 flex justify-center gap-3">
          <NuxtLink
            to="/cardapio"
            class="inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-caramel-700"
          >
            Ver cardápio
          </NuxtLink>
          <button
            v-if="errorInfo.status !== 404"
            type="button"
            class="inline-flex min-h-11 items-center rounded-xl border border-linen-300 px-5 py-2.5 text-sm font-semibold text-cacao-900 hover:bg-linen-100"
            @click="refresh()"
          >
            Tentar novamente
          </button>
        </div>
      </div>

      <div v-else-if="product" class="grid gap-8 md:grid-cols-12">
        <div class="md:col-span-6">
          <div class="aspect-square overflow-hidden rounded-3xl border border-linen-200 bg-white">
            <img
              v-if="resolvedImageUrl"
              :src="resolvedImageUrl"
              :alt="product.name"
              class="h-full w-full object-cover"
              @error="imageFailed = true"
            />
            <div
              v-else
              class="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-linen-100 to-linen-200 p-8 text-center"
            >
              <span class="font-display text-5xl font-bold text-cacao-700">
                {{ product.name.slice(0, 2).toUpperCase() }}
              </span>
              <span class="mt-2 text-sm font-medium text-cacao-600">
                {{ product.category_name }}
              </span>
            </div>
          </div>
        </div>

        <div class="space-y-6 md:col-span-6">
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-xs font-semibold tracking-wide text-caramel-700 uppercase">
                {{ product.category_name }}
              </span>
              <span
                class="rounded-full px-2.5 py-0.5 text-xs font-semibold"
                :class="
                  isReadyStock
                    ? 'bg-pistachio-100 text-pistachio-800'
                    : 'bg-caramel-100 text-caramel-800'
                "
              >
                {{ serviceTypeLabel(product.service_type) }}
              </span>
              <span
                v-if="product.prep_time_minutes > 0"
                class="inline-flex items-center gap-1 rounded-full bg-linen-100 px-2.5 py-0.5 text-xs font-medium text-cacao-700"
              >
                <Clock class="h-3.5 w-3.5" aria-hidden="true" />
                Preparo: {{ product.prep_time_minutes }} min
              </span>
            </div>

            <h1 class="mt-2 font-display text-3xl font-bold text-cacao-900">
              {{ product.name }}
            </h1>
            <p v-if="product.description" class="mt-3 text-sm leading-relaxed text-cacao-700">
              {{ product.description }}
            </p>
          </div>

          <fieldset>
            <legend class="text-sm font-semibold text-cacao-900">Escolha a opção</legend>
            <div class="mt-2.5 grid gap-2.5">
              <button
                v-for="variant in product.variants"
                :key="variant.id"
                type="button"
                :disabled="!variant.in_stock || (isReadyStock && variant.available_stock <= 0)"
                class="flex min-h-14 items-center justify-between gap-3 rounded-2xl border px-4 py-3 text-left transition disabled:cursor-not-allowed disabled:opacity-50"
                :class="
                  selectedVariantId === variant.id
                    ? 'border-caramel-600 bg-caramel-50 ring-2 ring-caramel-600/20'
                    : 'border-linen-200 bg-white hover:border-linen-300'
                "
                :data-testid="`variant-option-${variant.id}`"
                @click="selectedVariantId = variant.id"
              >
                <div>
                  <p class="text-sm font-bold text-cacao-900">{{ variant.name }}</p>
                  <p class="text-xs text-cacao-600">
                    <template
                      v-if="!variant.in_stock || (isReadyStock && variant.available_stock <= 0)"
                    >
                      Indisponível no momento
                    </template>
                    <template v-else-if="isReadyStock">
                      {{ variant.available_stock }}
                      {{
                        variant.available_stock === 1
                          ? 'unidade disponível'
                          : 'unidades disponíveis'
                      }}
                    </template>
                    <template v-else>Produzido sob encomenda</template>
                  </p>
                </div>
                <span class="tabular-nums text-base font-bold text-cacao-900">
                  {{ formatBRL(variant.price_cents) }}
                </span>
              </button>
            </div>
          </fieldset>

          <div>
            <label for="item-notes" class="block text-sm font-semibold text-cacao-900">
              Observações do item (opcional)
            </label>
            <textarea
              id="item-notes"
              v-model="notes"
              rows="2"
              maxlength="240"
              placeholder="Ex.: Sem granulado extra, escrever parabéns na caixa..."
              class="mt-1.5 w-full rounded-2xl border border-linen-300 bg-white px-3.5 py-2.5 text-sm text-cacao-900 placeholder:text-cacao-600 focus:border-caramel-600 focus:outline-none"
              data-testid="product-notes-input"
            />
          </div>

          <div class="flex flex-wrap items-center gap-4 pt-2">
            <div
              class="inline-flex items-center rounded-2xl border border-linen-300 bg-white"
              role="group"
              aria-label="Quantidade"
            >
              <button
                type="button"
                class="inline-flex h-12 w-12 items-center justify-center text-cacao-900 transition hover:bg-linen-100 disabled:opacity-40"
                :disabled="quantity <= 1 || !canPurchaseSelected"
                aria-label="Diminuir quantidade"
                data-testid="qty-decrement"
                @click="decrementQty"
              >
                <Minus class="h-4 w-4" aria-hidden="true" />
              </button>
              <span
                class="min-w-10 text-center text-base font-bold tabular-nums text-cacao-900"
                data-testid="qty-value"
              >
                {{ quantity }}
              </span>
              <button
                type="button"
                class="inline-flex h-12 w-12 items-center justify-center text-cacao-900 transition hover:bg-linen-100 disabled:opacity-40"
                :disabled="quantity >= maxQuantity || !canPurchaseSelected"
                aria-label="Aumentar quantidade"
                data-testid="qty-increment"
                @click="incrementQty"
              >
                <Plus class="h-4 w-4" aria-hidden="true" />
              </button>
            </div>

            <button
              type="button"
              :disabled="!canPurchaseSelected"
              class="inline-flex min-h-12 flex-1 items-center justify-center gap-2 rounded-2xl bg-caramel-600 px-6 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-caramel-700 disabled:cursor-not-allowed disabled:bg-linen-300 disabled:text-cacao-700"
              data-testid="add-to-cart-button"
              @click="handleAddToCart"
            >
              <ShoppingBag class="h-4 w-4" aria-hidden="true" />
              <span v-if="selectedVariant && canPurchaseSelected">
                Adicionar à sacola ·
                <span class="tabular-nums">
                  {{ formatBRL(selectedVariant.price_cents * quantity) }}
                </span>
              </span>
              <span v-else>Produto esgotado</span>
            </button>
          </div>

          <div
            v-if="addedFeedback"
            role="status"
            aria-live="polite"
            class="rounded-2xl border border-pistachio-700/30 bg-pistachio-50 p-4 text-sm text-pistachio-800"
            data-testid="added-to-cart-feedback"
          >
            <div class="flex flex-wrap items-center justify-between gap-3">
              <p class="flex items-center gap-2 font-semibold">
                <Check class="h-4 w-4" aria-hidden="true" />
                <span>Adicionado à sacola!</span>
              </p>
              <div class="flex gap-2">
                <button
                  type="button"
                  class="inline-flex min-h-10 items-center rounded-xl border border-pistachio-700/30 bg-white px-3 text-xs font-semibold text-cacao-900 hover:bg-linen-100"
                  @click="cart.openDrawer()"
                >
                  Ver sacola
                </button>
                <NuxtLink
                  to="/checkout"
                  class="inline-flex min-h-10 items-center rounded-xl bg-pistachio-700 px-3 text-xs font-semibold text-white hover:bg-pistachio-800"
                >
                  Ir ao checkout
                </NuxtLink>
              </div>
            </div>
            <p v-if="cappedNotice" class="mt-2 text-xs text-cacao-700">
              A quantidade na sacola foi limitada ao estoque disponível desta variação.
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
