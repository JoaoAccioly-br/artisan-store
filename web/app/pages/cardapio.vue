<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Search, SlidersHorizontal, X } from 'lucide-vue-next'
import type { PublicMenuCategory } from '~/composables/usePublicApi'
import { toPublicApiError, usePublicApi } from '~/composables/usePublicApi'
import { useStoreInfoStore } from '~/stores/storeInfo'
import type { ServiceType } from '~/utils/format'

const route = useRoute()
const config = useRuntimeConfig()
const api = usePublicApi()
const storeInfo = useStoreInfoStore()

const initialServiceType =
  route.query.service_type === 'pronta_entrega' || route.query.service_type === 'sob_encomenda'
    ? route.query.service_type
    : 'all'

const selectedCategorySlug = ref<string>(
  typeof route.query.category === 'string' ? route.query.category : '',
)
const selectedServiceType = ref<'all' | ServiceType>(initialServiceType)
const searchInput = ref<string>(typeof route.query.q === 'string' ? route.query.q : '')
const debouncedSearch = ref<string>(searchInput.value)

let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null

watch(searchInput, (next) => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(() => {
    debouncedSearch.value = next.trim()
  }, 250)
})

onMounted(() => {
  if (!menuData.value && error.value) {
    const apiErr = toPublicApiError(error.value)
    if (apiErr.code === 'NETWORK_ERROR' || apiErr.status === 0 || apiErr.status >= 500) {
      void refresh()
    }
  }
})

onUnmounted(() => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
})

const {
  data: menuData,
  pending,
  error,
  refresh,
} = await useAsyncData('public-menu', () => api.getMenu())

const errorMessage = computed(() => {
  if (!error.value) return ''
  return toPublicApiError(error.value).message
})

const allCategories = computed<PublicMenuCategory[]>(() => menuData.value?.categories ?? [])

const filteredCategories = computed<PublicMenuCategory[]>(() => {
  const queryText = debouncedSearch.value.toLowerCase()

  return allCategories.value
    .filter(
      (category) => !selectedCategorySlug.value || category.slug === selectedCategorySlug.value,
    )
    .map((category) => {
      const products = (category.products ?? []).filter((product) => {
        if (
          selectedServiceType.value !== 'all' &&
          product.service_type !== selectedServiceType.value
        ) {
          return false
        }
        if (queryText) {
          const haystack = `${product.name} ${product.description} ${category.name}`.toLowerCase()
          if (!haystack.includes(queryText)) {
            return false
          }
        }
        return true
      })
      return {
        ...category,
        products,
      }
    })
    .filter((category) => category.products.length > 0)
})

const hasActiveFilters = computed(
  () =>
    Boolean(selectedCategorySlug.value) ||
    selectedServiceType.value !== 'all' ||
    Boolean(debouncedSearch.value),
)

function resetFilters(): void {
  selectedCategorySlug.value = ''
  selectedServiceType.value = 'all'
  searchInput.value = ''
  debouncedSearch.value = ''
}

const siteUrl = computed(() =>
  (config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''),
)

useSeoMeta({
  title: () => `Cardápio — ${storeInfo.storeName}`,
  description: 'Explore nosso cardápio de doces artesanais para pronta entrega e sob encomenda.',
  ogTitle: () => `Cardápio — ${storeInfo.storeName}`,
  ogDescription: 'Doces artesanais, bolos e sobremesas com entrega ou retirada.',
})

useHead(() => {
  const menuSchema = {
    '@context': 'https://schema.org',
    '@type': 'Menu',
    name: `Cardápio ${storeInfo.storeName}`,
    url: `${siteUrl.value}/cardapio`,
    hasMenuSection: allCategories.value.map((cat) => ({
      '@type': 'MenuSection',
      name: cat.name,
      hasMenuItem: cat.products.map((prod) => ({
        '@type': 'MenuItem',
        name: prod.name,
        description: prod.description || undefined,
      })),
    })),
  }

  return {
    link: [{ rel: 'canonical', href: `${siteUrl.value}/cardapio` }],
    script: [
      {
        type: 'application/ld+json',
        innerHTML: JSON.stringify(menuSchema),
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

    <div class="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-10">
      <div class="max-w-2xl">
        <p class="text-xs font-semibold tracking-wider text-caramel-700 uppercase">
          Produção artesanal
        </p>
        <h1 class="mt-1 font-display text-3xl font-bold text-cacao-900 sm:text-4xl">Cardápio</h1>
        <p class="mt-2 text-sm text-cacao-700 sm:text-base">
          Escolha seus doces favoritos para pronta entrega ou sob encomenda.
        </p>
      </div>

      <div
        class="sticky top-[68px] z-20 mt-6 space-y-3 rounded-3xl border border-linen-200 bg-linen-50/95 p-4 shadow-xs backdrop-blur-sm"
      >
        <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <div class="relative flex-1">
            <Search
              class="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-cacao-600"
              aria-hidden="true"
            />
            <label for="menu-search" class="sr-only">Buscar produto no cardápio</label>
            <input
              id="menu-search"
              v-model="searchInput"
              type="search"
              placeholder="Buscar doces, bolos ou ingredientes..."
              class="min-h-11 w-full rounded-xl border border-linen-300 bg-white py-2 pr-10 pl-10 text-sm text-cacao-900 placeholder:text-cacao-600 focus:border-caramel-600 focus:outline-none"
              data-testid="menu-search-input"
            />
            <button
              v-if="searchInput"
              type="button"
              class="absolute top-1/2 right-1 inline-flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-lg text-cacao-600 hover:bg-linen-100"
              aria-label="Limpar busca"
              @click="searchInput = ''"
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>

          <div
            role="group"
            aria-label="Filtrar por tipo de atendimento"
            class="flex flex-wrap items-center gap-1.5"
          >
            <SlidersHorizontal class="mr-1 h-4 w-4 text-cacao-600" aria-hidden="true" />
            <button
              type="button"
              class="min-h-11 rounded-xl px-3.5 text-xs font-semibold transition"
              :class="
                selectedServiceType === 'all'
                  ? 'bg-cacao-900 text-white'
                  : 'border border-linen-300 bg-white text-cacao-800 hover:bg-linen-100'
              "
              data-testid="filter-service-all"
              @click="selectedServiceType = 'all'"
            >
              Todos
            </button>
            <button
              type="button"
              class="min-h-11 rounded-xl px-3.5 text-xs font-semibold transition"
              :class="
                selectedServiceType === 'pronta_entrega'
                  ? 'bg-pistachio-700 text-white'
                  : 'border border-linen-300 bg-white text-cacao-800 hover:bg-linen-100'
              "
              data-testid="filter-service-pronta_entrega"
              @click="selectedServiceType = 'pronta_entrega'"
            >
              Pronta Entrega
            </button>
            <button
              type="button"
              class="min-h-11 rounded-xl px-3.5 text-xs font-semibold transition"
              :class="
                selectedServiceType === 'sob_encomenda'
                  ? 'bg-caramel-600 text-white'
                  : 'border border-linen-300 bg-white text-cacao-800 hover:bg-linen-100'
              "
              data-testid="filter-service-sob_encomenda"
              @click="selectedServiceType = 'sob_encomenda'"
            >
              Sob Encomenda
            </button>
          </div>
        </div>

        <div
          v-if="allCategories.length > 0"
          role="tablist"
          aria-label="Categorias do cardápio"
          class="flex gap-2 overflow-x-auto pb-1"
        >
          <button
            type="button"
            role="tab"
            :aria-selected="selectedCategorySlug === ''"
            class="min-h-11 shrink-0 rounded-full px-4 text-xs font-semibold transition"
            :class="
              selectedCategorySlug === ''
                ? 'bg-caramel-600 text-white'
                : 'border border-linen-300 bg-white text-cacao-800 hover:bg-linen-100'
            "
            data-testid="category-pill-all"
            @click="selectedCategorySlug = ''"
          >
            Todas as categorias
          </button>

          <button
            v-for="cat in allCategories"
            :key="cat.id"
            type="button"
            role="tab"
            :aria-selected="selectedCategorySlug === cat.slug"
            class="min-h-11 shrink-0 rounded-full px-4 text-xs font-semibold transition"
            :class="
              selectedCategorySlug === cat.slug
                ? 'bg-caramel-600 text-white'
                : 'border border-linen-300 bg-white text-cacao-800 hover:bg-linen-100'
            "
            :data-testid="`category-pill-${cat.slug}`"
            @click="selectedCategorySlug = cat.slug"
          >
            {{ cat.name }}
          </button>
        </div>
      </div>

      <div v-if="pending" class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="idx in 6"
          :key="idx"
          class="h-80 animate-pulse rounded-3xl border border-linen-200 bg-white"
        />
      </div>

      <div
        v-else-if="errorMessage"
        role="alert"
        class="mt-8 rounded-3xl border border-rose-200 bg-rose-50 p-6 text-center"
      >
        <p class="font-semibold text-rose-900">Não foi possível carregar o cardápio</p>
        <p class="mt-1 text-sm text-rose-800">{{ errorMessage }}</p>
        <button
          type="button"
          class="mt-4 inline-flex min-h-11 items-center rounded-xl bg-cacao-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-cacao-800"
          @click="refresh()"
        >
          Tentar novamente
        </button>
      </div>

      <div
        v-else-if="filteredCategories.length === 0"
        class="mt-8 rounded-3xl border border-linen-200 bg-white p-10 text-center"
        data-testid="menu-empty-state"
      >
        <p class="font-display text-xl font-bold text-cacao-900">
          Nenhum doce encontrado com esses filtros
        </p>
        <p class="mt-2 text-sm text-cacao-700">
          Experimente limpar a busca ou selecionar outra categoria.
        </p>
        <button
          v-if="hasActiveFilters"
          type="button"
          class="mt-5 inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-caramel-700"
          data-testid="reset-filters-button"
          @click="resetFilters"
        >
          Limpar filtros
        </button>
      </div>

      <div v-else class="mt-8 space-y-12">
        <section
          v-for="category in filteredCategories"
          :key="category.id"
          :aria-labelledby="`cat-${category.slug}`"
        >
          <div class="flex items-baseline justify-between border-b border-linen-200 pb-3">
            <h2 :id="`cat-${category.slug}`" class="font-display text-2xl font-bold text-cacao-900">
              {{ category.name }}
            </h2>
            <span class="text-xs font-medium text-cacao-600">
              {{ category.products.length }}
              {{ category.products.length === 1 ? 'opção' : 'opções' }}
            </span>
          </div>

          <div class="mt-5 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            <ProductCard
              v-for="product in category.products"
              :key="product.id"
              :product="product"
            />
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
