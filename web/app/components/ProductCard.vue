<script setup lang="ts">
import { computed, ref } from 'vue'
import { Clock, Sparkles } from 'lucide-vue-next'
import type { PublicProductResponse } from '~/composables/usePublicApi'
import { usePublicApi } from '~/composables/usePublicApi'
import { formatBRL, serviceTypeLabel } from '~/utils/format'

interface Props {
  product: PublicProductResponse
}

const props = defineProps<Props>()
const api = usePublicApi()
const imageFailed = ref(false)

const resolvedImageUrl = computed(() => {
  if (imageFailed.value) return null
  return api.resolveImageUrl(props.product.image_url)
})

const lowestPriceCents = computed(() => {
  const prices = props.product.variants.map((variant) => variant.price_cents)
  if (prices.length === 0) return 0
  return Math.min(...prices)
})

const hasMultiplePrices = computed(() => {
  const unique = new Set(props.product.variants.map((variant) => variant.price_cents))
  return unique.size > 1
})
</script>

<template>
  <NuxtLink
    :to="`/produtos/${product.slug}`"
    class="group flex flex-col overflow-hidden rounded-3xl border border-linen-200 bg-white shadow-xs transition hover:-translate-y-0.5 hover:border-caramel-500/50 hover:shadow-md"
    data-testid="product-card"
  >
    <div class="relative aspect-[4/3] w-full overflow-hidden bg-linen-100">
      <img
        v-if="resolvedImageUrl"
        :src="resolvedImageUrl"
        :alt="product.name"
        loading="lazy"
        class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
        @error="imageFailed = true"
      />
      <div
        v-else
        class="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-linen-100 to-linen-200 px-4 text-center"
      >
        <span class="font-display text-2xl font-bold text-cacao-700" aria-hidden="true">
          {{ product.name.slice(0, 2).toUpperCase() }}
        </span>
        <span class="mt-1 text-xs font-medium text-cacao-600">{{ product.category_name }}</span>
      </div>

      <div class="absolute top-3 left-3 flex flex-wrap gap-1.5">
        <span
          class="rounded-full px-2.5 py-1 text-xs font-semibold shadow-xs"
          :class="
            product.service_type === 'pronta_entrega'
              ? 'bg-pistachio-100 text-pistachio-800'
              : 'bg-caramel-100 text-caramel-800'
          "
        >
          {{ serviceTypeLabel(product.service_type) }}
        </span>
        <span
          v-if="product.featured"
          class="inline-flex items-center gap-1 rounded-full bg-cacao-900/90 px-2.5 py-1 text-xs font-semibold text-linen-50"
        >
          <Sparkles class="h-3 w-3 text-caramel-500" aria-hidden="true" />
          Destaque
        </span>
      </div>

      <span
        v-if="!product.in_stock"
        class="absolute right-3 bottom-3 rounded-full bg-cacao-900/90 px-2.5 py-1 text-xs font-semibold text-white"
      >
        Esgotado
      </span>
    </div>

    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <p class="text-xs font-semibold tracking-wide text-caramel-700 uppercase">
        {{ product.category_name }}
      </p>
      <h3 class="mt-1 font-display text-lg font-bold text-cacao-900 group-hover:text-caramel-700">
        {{ product.name }}
      </h3>
      <p v-if="product.description" class="mt-1.5 line-clamp-2 text-sm text-cacao-700">
        {{ product.description }}
      </p>

      <div class="mt-auto flex items-end justify-between gap-2 pt-4">
        <div>
          <span v-if="hasMultiplePrices" class="block text-[11px] font-medium text-cacao-600">
            A partir de
          </span>
          <span class="tabular-nums text-base font-bold text-cacao-900">
            {{ formatBRL(lowestPriceCents) }}
          </span>
        </div>

        <span
          v-if="product.prep_time_minutes > 0"
          class="inline-flex items-center gap-1 text-xs font-medium text-cacao-600"
        >
          <Clock class="h-3.5 w-3.5" aria-hidden="true" />
          {{ product.prep_time_minutes }} min
        </span>
      </div>
    </div>
  </NuxtLink>
</template>
