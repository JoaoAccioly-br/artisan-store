<script setup lang="ts">
import { computed, ref } from 'vue'
import { MapPin, Phone, ReceiptText, ShoppingBag, X } from 'lucide-vue-next'
import { useCartStore } from '~/stores/cart'
import { useStoreInfoStore } from '~/stores/storeInfo'
import { formatBRL, WEEKDAY_ORDER, weekdayLabel } from '~/utils/format'

const storeInfo = useStoreInfoStore()
const cart = useCartStore()
const route = useRoute()

const mobileMenuOpen = ref(false)

const showMobileCartBar = computed(
  () => cart.hydrated && cart.itemCount > 0 && route.path !== '/checkout',
)

const whatsappHref = computed(() => {
  const digits = (storeInfo.store?.whatsapp || '').replace(/\D/g, '')
  if (!digits) return null
  return `https://wa.me/${digits}`
})

const recentOrderLink = computed(() => {
  if (!cart.hydrated || !cart.recentOrder) return null
  return {
    label: `Pedido #${cart.recentOrder.orderNumber}`,
    to: `/pedidos/${cart.recentOrder.orderId}?token=${encodeURIComponent(cart.recentOrder.publicToken)}`,
  }
})
</script>

<template>
  <div class="flex min-h-screen flex-col bg-linen-50 text-cacao-900">
    <a
      href="#main-content"
      class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-cacao-900 focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-white"
    >
      Pular para o conteúdo principal
    </a>

    <header class="sticky top-0 z-30 border-b border-linen-200 bg-linen-50/95 backdrop-blur-sm">
      <div class="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <div class="flex min-w-0 items-center gap-3">
          <NuxtLink
            to="/"
            class="flex items-center gap-2.5 rounded-lg py-1 pr-1 font-display text-lg font-bold tracking-tight text-cacao-900 sm:text-xl"
          >
            <span
              class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-caramel-600 text-sm font-bold text-white shadow-xs"
              aria-hidden="true"
            >
              AS
            </span>
            <span class="truncate">{{ storeInfo.storeName }}</span>
          </NuxtLink>

          <span
            v-if="storeInfo.store"
            class="hidden items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold sm:inline-flex"
            :class="
              storeInfo.isOpenNow
                ? 'bg-pistachio-100 text-pistachio-800'
                : 'bg-caramel-100 text-caramel-800'
            "
            data-testid="store-status-pill"
          >
            <span
              class="h-2 w-2 rounded-full"
              :class="storeInfo.isOpenNow ? 'bg-pistachio-700' : 'bg-caramel-700'"
              aria-hidden="true"
            />
            {{ storeInfo.isOpenNow ? 'Aberta agora' : 'Fechada no momento' }}
          </span>
        </div>

        <nav aria-label="Navegação principal" class="hidden items-center gap-1 md:flex">
          <NuxtLink
            to="/"
            class="inline-flex min-h-11 items-center rounded-xl px-3.5 text-sm font-semibold text-cacao-800 transition hover:bg-linen-100"
            active-class="bg-linen-100 text-caramel-700"
          >
            Início
          </NuxtLink>
          <NuxtLink
            to="/cardapio"
            class="inline-flex min-h-11 items-center rounded-xl px-3.5 text-sm font-semibold text-cacao-800 transition hover:bg-linen-100"
            active-class="bg-linen-100 text-caramel-700"
          >
            Cardápio
          </NuxtLink>
          <NuxtLink
            to="/privacidade"
            class="inline-flex min-h-11 items-center rounded-xl px-3.5 text-sm font-semibold text-cacao-800 transition hover:bg-linen-100"
            active-class="bg-linen-100 text-caramel-700"
          >
            Privacidade
          </NuxtLink>
        </nav>

        <div class="flex items-center gap-2">
          <NuxtLink
            v-if="recentOrderLink"
            :to="recentOrderLink.to"
            class="hidden min-h-11 items-center gap-1.5 rounded-xl border border-linen-300 bg-white px-3 text-xs font-semibold text-cacao-800 transition hover:bg-linen-100 sm:inline-flex"
            data-testid="recent-order-link"
          >
            <ReceiptText class="h-4 w-4 text-caramel-700" aria-hidden="true" />
            <span>{{ recentOrderLink.label }}</span>
          </NuxtLink>

          <button
            type="button"
            class="relative inline-flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-xl bg-cacao-900 px-3.5 text-sm font-semibold text-linen-50 shadow-xs transition hover:bg-cacao-800"
            aria-label="Abrir sacola de compras"
            data-testid="cart-trigger"
            @click="cart.openDrawer()"
          >
            <ShoppingBag class="h-4 w-4" aria-hidden="true" />
            <span class="hidden sm:inline">Sacola</span>
            <span
              class="inline-flex min-w-6 items-center justify-center rounded-full bg-caramel-500 px-1.5 py-0.5 text-xs font-bold tabular-nums text-white"
              data-testid="cart-count-badge"
            >
              {{ cart.hydrated ? cart.itemCount : 0 }}
            </span>
          </button>

          <button
            type="button"
            class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl border border-linen-300 bg-white px-2.5 text-sm font-semibold text-cacao-900 md:hidden"
            :aria-expanded="mobileMenuOpen"
            aria-label="Alternar menu"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <X v-if="mobileMenuOpen" class="h-5 w-5" aria-hidden="true" />
            <span v-else class="text-xs">Menu</span>
          </button>
        </div>
      </div>

      <div v-if="mobileMenuOpen" class="border-t border-linen-200 bg-linen-50 px-4 py-3 md:hidden">
        <nav aria-label="Navegação mobile" class="flex flex-col gap-1">
          <NuxtLink
            to="/"
            class="inline-flex min-h-11 items-center rounded-xl px-3 text-sm font-semibold text-cacao-900 hover:bg-linen-100"
            @click="mobileMenuOpen = false"
          >
            Início
          </NuxtLink>
          <NuxtLink
            to="/cardapio"
            class="inline-flex min-h-11 items-center rounded-xl px-3 text-sm font-semibold text-cacao-900 hover:bg-linen-100"
            @click="mobileMenuOpen = false"
          >
            Cardápio
          </NuxtLink>
          <NuxtLink
            to="/privacidade"
            class="inline-flex min-h-11 items-center rounded-xl px-3 text-sm font-semibold text-cacao-900 hover:bg-linen-100"
            @click="mobileMenuOpen = false"
          >
            Privacidade e LGPD
          </NuxtLink>
          <NuxtLink
            v-if="recentOrderLink"
            :to="recentOrderLink.to"
            class="inline-flex min-h-11 items-center gap-2 rounded-xl px-3 text-sm font-semibold text-caramel-700 hover:bg-linen-100"
            @click="mobileMenuOpen = false"
          >
            <ReceiptText class="h-4 w-4" aria-hidden="true" />
            Acompanhar {{ recentOrderLink.label }}
          </NuxtLink>
        </nav>
      </div>
    </header>

    <main id="main-content" class="flex-1" :class="showMobileCartBar ? 'pb-24 md:pb-0' : ''">
      <slot />
    </main>

    <footer class="mt-16 border-t border-linen-200 bg-cacao-900 text-linen-100">
      <div class="mx-auto grid max-w-6xl gap-8 px-4 py-12 sm:px-6 md:grid-cols-3">
        <div>
          <p class="font-display text-xl font-bold text-white">{{ storeInfo.storeName }}</p>
          <p class="mt-2 text-sm leading-relaxed text-linen-200">
            {{
              storeInfo.store?.description ||
              'Confeitaria artesanal com ingredientes selecionados, preparo diário e entrega cuidadosa.'
            }}
          </p>
          <div class="mt-4 space-y-2 text-sm text-linen-200">
            <p v-if="storeInfo.store?.address_line" class="flex items-start gap-2">
              <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-caramel-500" aria-hidden="true" />
              <span>{{ storeInfo.store.address_line }}</span>
            </p>
            <p v-if="storeInfo.store?.phone" class="flex items-center gap-2">
              <Phone class="h-4 w-4 shrink-0 text-caramel-500" aria-hidden="true" />
              <span>{{ storeInfo.store.phone }}</span>
            </p>
            <p v-if="whatsappHref">
              <a
                :href="whatsappHref"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex min-h-11 items-center text-sm font-semibold text-caramel-100 underline decoration-caramel-500 underline-offset-4 hover:text-white"
              >
                Atendimento via WhatsApp
              </a>
            </p>
          </div>
        </div>

        <div>
          <h2 class="font-display text-base font-bold text-white">Horários de atendimento</h2>
          <dl v-if="storeInfo.store?.opening_hours" class="mt-3 space-y-1.5 text-sm">
            <div
              v-for="day in WEEKDAY_ORDER"
              :key="day"
              class="flex items-center justify-between gap-4 border-b border-cacao-800/70 pb-1"
            >
              <dt class="text-linen-200">{{ weekdayLabel(day) }}</dt>
              <dd class="tabular-nums font-medium text-white">
                {{
                  storeInfo.store.opening_hours[day].closed
                    ? 'Fechado'
                    : `${storeInfo.store.opening_hours[day].open} – ${storeInfo.store.opening_hours[day].close}`
                }}
              </dd>
            </div>
          </dl>
          <p v-else class="mt-3 text-sm text-linen-200">
            Consulte nossos horários atualizados na página inicial.
          </p>
        </div>

        <div>
          <h2 class="font-display text-base font-bold text-white">Navegação</h2>
          <ul class="mt-3 space-y-2 text-sm">
            <li>
              <NuxtLink
                to="/"
                class="inline-flex min-h-10 items-center text-linen-200 hover:text-white"
              >
                Página inicial
              </NuxtLink>
            </li>
            <li>
              <NuxtLink
                to="/cardapio"
                class="inline-flex min-h-10 items-center text-linen-200 hover:text-white"
              >
                Cardápio completo
              </NuxtLink>
            </li>
            <li>
              <NuxtLink
                to="/checkout"
                class="inline-flex min-h-10 items-center text-linen-200 hover:text-white"
              >
                Finalizar pedido
              </NuxtLink>
            </li>
            <li>
              <NuxtLink
                to="/privacidade"
                class="inline-flex min-h-10 items-center text-linen-200 hover:text-white"
              >
                Política de Privacidade e LGPD
              </NuxtLink>
            </li>
          </ul>
        </div>
      </div>
      <div class="border-t border-cacao-800 px-4 py-4 text-center text-xs text-linen-300">
        © {{ new Date().getFullYear() }} {{ storeInfo.storeName }}. Todos os direitos reservados.
      </div>
    </footer>

    <div
      v-if="showMobileCartBar"
      class="fixed inset-x-0 bottom-0 z-30 border-t border-linen-200 bg-white/95 px-4 py-3 shadow-lg backdrop-blur-sm md:hidden"
      data-testid="mobile-cart-bar"
    >
      <button
        type="button"
        class="flex min-h-12 w-full items-center justify-between rounded-2xl bg-caramel-600 px-4 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-caramel-700"
        @click="cart.openDrawer()"
      >
        <span class="flex items-center gap-2">
          <ShoppingBag class="h-4 w-4" aria-hidden="true" />
          <span>
            {{ cart.itemCount }} {{ cart.itemCount === 1 ? 'item' : 'itens' }} na sacola
          </span>
        </span>
        <span class="tabular-nums font-bold">{{ formatBRL(cart.subtotalCents) }}</span>
      </button>
    </div>

    <CartDrawer />
  </div>
</template>
