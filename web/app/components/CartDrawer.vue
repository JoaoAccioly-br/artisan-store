<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { Minus, Plus, ShoppingBag, Trash2, X } from 'lucide-vue-next'
import { useCartStore } from '~/stores/cart'
import { usePublicApi } from '~/composables/usePublicApi'
import { formatBRL, serviceTypeLabel } from '~/utils/format'

const cart = useCartStore()
const api = usePublicApi()

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && cart.drawerOpen) {
    cart.closeDrawer()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="cart.drawerOpen"
      class="fixed inset-0 z-50 flex justify-end bg-cacao-950/50 backdrop-blur-[1px]"
      data-testid="cart-drawer-backdrop"
      @click.self="cart.closeDrawer()"
    >
      <aside
        role="dialog"
        aria-modal="true"
        aria-labelledby="cart-drawer-title"
        class="flex h-full w-full max-w-md flex-col bg-linen-50 shadow-2xl"
        data-testid="cart-drawer"
      >
        <div class="flex items-center justify-between border-b border-linen-200 bg-white px-5 py-4">
          <div class="flex items-center gap-2.5">
            <ShoppingBag class="h-5 w-5 text-caramel-700" aria-hidden="true" />
            <h2 id="cart-drawer-title" class="font-display text-lg font-bold text-cacao-900">
              Sua sacola ({{ cart.itemCount }})
            </h2>
          </div>
          <button
            type="button"
            class="inline-flex h-11 w-11 items-center justify-center rounded-xl text-cacao-700 transition hover:bg-linen-100 hover:text-cacao-900"
            aria-label="Fechar sacola"
            data-testid="cart-drawer-close"
            @click="cart.closeDrawer()"
          >
            <X class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>

        <div class="flex-1 overflow-y-auto px-5 py-4">
          <div
            v-if="cart.isEmpty"
            class="flex h-full flex-col items-center justify-center py-12 text-center"
            data-testid="cart-drawer-empty"
          >
            <div
              class="flex h-14 w-14 items-center justify-center rounded-2xl bg-linen-100 text-cacao-700"
            >
              <ShoppingBag class="h-7 w-7" aria-hidden="true" />
            </div>
            <p class="mt-4 font-display text-lg font-bold text-cacao-900">Sua sacola está vazia</p>
            <p class="mt-1 max-w-xs text-sm text-cacao-700">
              Explore nosso cardápio de doces artesanais e adicione suas delícias favoritas.
            </p>
            <NuxtLink
              to="/cardapio"
              class="mt-6 inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-caramel-700"
              @click="cart.closeDrawer()"
            >
              Explorar cardápio
            </NuxtLink>
          </div>

          <ul v-else class="space-y-3" aria-label="Itens na sacola">
            <li
              v-for="item in cart.items"
              :key="`${item.productVariantId}::${item.notes}`"
              class="rounded-2xl border border-linen-200 bg-white p-3.5 shadow-xs"
              data-testid="cart-drawer-item"
            >
              <div class="flex gap-3">
                <div class="h-16 w-16 shrink-0 overflow-hidden rounded-xl bg-linen-100">
                  <img
                    v-if="api.resolveImageUrl(item.imageUrl)"
                    :src="api.resolveImageUrl(item.imageUrl)!"
                    :alt="item.productName"
                    class="h-full w-full object-cover"
                  />
                  <div
                    v-else
                    class="flex h-full w-full items-center justify-center font-display text-sm font-bold text-cacao-700"
                  >
                    {{ item.productName.slice(0, 2).toUpperCase() }}
                  </div>
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <NuxtLink
                        :to="`/produtos/${item.productSlug}`"
                        class="block truncate text-sm font-bold text-cacao-900 hover:text-caramel-700"
                        @click="cart.closeDrawer()"
                      >
                        {{ item.productName }}
                      </NuxtLink>
                      <p class="text-xs font-medium text-cacao-700">
                        {{ item.variantName }} · {{ serviceTypeLabel(item.serviceType) }}
                      </p>
                    </div>
                    <button
                      type="button"
                      class="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg text-cacao-600 transition hover:bg-linen-100 hover:text-rose-700"
                      :aria-label="`Remover ${item.productName} (${item.variantName})`"
                      @click="cart.removeItem(item.productVariantId, item.notes)"
                    >
                      <Trash2 class="h-4 w-4" aria-hidden="true" />
                    </button>
                  </div>

                  <p v-if="item.notes" class="mt-1 text-xs text-cacao-600 italic">
                    Obs.: {{ item.notes }}
                  </p>

                  <div class="mt-3 flex items-center justify-between gap-2">
                    <div
                      class="inline-flex items-center rounded-xl border border-linen-200 bg-linen-50"
                    >
                      <button
                        type="button"
                        class="inline-flex h-11 w-11 items-center justify-center text-cacao-900 transition hover:bg-linen-200/70"
                        :aria-label="`Diminuir quantidade de ${item.productName}`"
                        @click="
                          cart.updateQuantity(item.productVariantId, item.notes, item.quantity - 1)
                        "
                      >
                        <Minus class="h-4 w-4" aria-hidden="true" />
                      </button>
                      <span
                        class="min-w-8 text-center text-sm font-bold tabular-nums text-cacao-900"
                      >
                        {{ item.quantity }}
                      </span>
                      <button
                        type="button"
                        class="inline-flex h-11 w-11 items-center justify-center text-cacao-900 transition hover:bg-linen-200/70 disabled:cursor-not-allowed disabled:opacity-40"
                        :disabled="
                          item.serviceType === 'pronta_entrega' &&
                          item.quantity >= item.availableStock
                        "
                        :aria-label="`Aumentar quantidade de ${item.productName}`"
                        @click="
                          cart.updateQuantity(item.productVariantId, item.notes, item.quantity + 1)
                        "
                      >
                        <Plus class="h-4 w-4" aria-hidden="true" />
                      </button>
                    </div>

                    <span class="tabular-nums text-sm font-bold text-cacao-900">
                      {{ formatBRL(item.unitPriceCents * item.quantity) }}
                    </span>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>

        <div v-if="!cart.isEmpty" class="border-t border-linen-200 bg-white px-5 py-4">
          <div class="flex items-center justify-between text-sm text-cacao-700">
            <span>Subtotal dos itens</span>
            <span
              class="tabular-nums text-lg font-bold text-cacao-900"
              data-testid="cart-drawer-subtotal"
            >
              {{ formatBRL(cart.subtotalCents) }}
            </span>
          </div>
          <p class="mt-1 text-xs text-cacao-600">
            Taxa de entrega calculada no checkout pelo seu CEP.
          </p>

          <div class="mt-4 flex flex-col gap-2">
            <NuxtLink
              to="/checkout"
              class="inline-flex min-h-12 w-full items-center justify-center rounded-xl bg-caramel-600 px-5 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-caramel-700"
              data-testid="cart-drawer-checkout"
              @click="cart.closeDrawer()"
            >
              Ir para o checkout
            </NuxtLink>
            <button
              type="button"
              class="inline-flex min-h-11 w-full items-center justify-center rounded-xl border border-linen-300 px-4 py-2 text-xs font-semibold text-cacao-700 transition hover:bg-linen-100"
              @click="cart.clear()"
            >
              Limpar sacola
            </button>
          </div>
        </div>
      </aside>
    </div>
  </Teleport>
</template>
