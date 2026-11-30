<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { RefreshCw, Search, Printer, CalendarClock, Truck, Store } from 'lucide-vue-next'
import AppButton from '@/components/ui/AppButton.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PaymentBadge from '@/components/ui/PaymentBadge.vue'
import OrderDetailDrawer from '@/components/orders/OrderDetailDrawer.vue'
import ReceiptPrintModal from '@/components/orders/ReceiptPrintModal.vue'
import type { OrderResponse, OrderStatus } from '@/api/bridge'
import { useOrdersStore } from '@/stores/orders'
import { formatBRL, formatElapsedMinutes, orderOriginLabel } from '@/utils/format'

const ordersStore = useOrdersStore()

const searchQuery = ref('')
const originFilter = ref('')
const paymentFilter = ref('')
const drawerOpen = ref(false)
const printModalOpen = ref(false)
const printOrderTarget = ref<OrderResponse | null>(null)

const KANBAN_COLUMNS: Array<{ status: OrderStatus; title: string; accent: string }> = [
  { status: 'novo', title: 'Novo', accent: 'border-t-amber-500' },
  { status: 'confirmado', title: 'Confirmado', accent: 'border-t-sky-500' },
  { status: 'em_preparo', title: 'Em Preparo', accent: 'border-t-purple-500' },
  { status: 'pronto', title: 'Pronto', accent: 'border-t-emerald-500' },
  { status: 'saiu_para_entrega', title: 'Saiu p/ Entrega', accent: 'border-t-indigo-500' },
]

const originOptions = [
  { value: '', label: 'Todas as origens' },
  { value: 'web', label: 'Loja Online' },
  { value: 'balcao', label: 'Balcão' },
  { value: 'telefone', label: 'Telefone' },
  { value: 'whatsapp', label: 'WhatsApp' },
]

const paymentOptions = [
  { value: '', label: 'Todos pagamentos' },
  { value: 'pix_online', label: 'Pix Online' },
  { value: 'cartao_entrega', label: 'Cartão na Entrega' },
  { value: 'dinheiro_entrega', label: 'Dinheiro na Entrega' },
  { value: 'pagamento_retirada', label: 'Pagamento na Retirada' },
]

const filteredOrders = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return ordersStore.activeKanbanOrders.filter((order) => {
    if (originFilter.value && order.origin !== originFilter.value) return false
    if (paymentFilter.value && order.payment_method !== paymentFilter.value) return false
    if (q) {
      const numMatch = String(order.order_number).includes(q)
      const nameMatch = order.customer_name.toLowerCase().includes(q)
      const phoneMatch = order.customer_phone.toLowerCase().includes(q)
      if (!numMatch && !nameMatch && !phoneMatch) return false
    }
    return true
  })
})

function ordersForStatus(status: OrderStatus): OrderResponse[] {
  return filteredOrders.value.filter((o) => o.status === status)
}

function openOrderDrawer(order: OrderResponse): void {
  drawerOpen.value = true
  void ordersStore.selectOrder(order.id)
}

function openPrintModal(order: OrderResponse): void {
  printOrderTarget.value = order
  printModalOpen.value = true
}

function handleAppEscape(): void {
  if (printModalOpen.value) {
    printModalOpen.value = false
  } else if (drawerOpen.value) {
    drawerOpen.value = false
  }
}

onMounted(() => {
  void ordersStore.fetchOrders()
  window.addEventListener('app:escape', handleAppEscape)
})

onUnmounted(() => {
  window.removeEventListener('app:escape', handleAppEscape)
})
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Painel de Pedidos</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Atualização automática em tempo real via SSE
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2.5">
        <div class="relative w-56">
          <Search
            class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-stone-400"
          />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Buscar #pedido, cliente..."
            class="h-10 w-full rounded-lg border border-stone-300 bg-white pr-3 pl-9 text-sm text-stone-900 placeholder:text-stone-400 focus:border-amber-600 focus:outline-none dark:border-stone-700 dark:bg-stone-900 dark:text-stone-100"
          />
        </div>

        <div class="w-40">
          <AppSelect v-model="originFilter" :options="originOptions" />
        </div>
        <div class="w-44">
          <AppSelect v-model="paymentFilter" :options="paymentOptions" />
        </div>

        <AppButton
          variant="secondary"
          :loading="ordersStore.loading"
          @click="ordersStore.fetchOrders()"
        >
          <RefreshCw class="h-4 w-4" />
          <span>Atualizar</span>
        </AppButton>
      </div>
    </div>

    <div
      v-if="ordersStore.error"
      class="rounded-xl border border-rose-300 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
    >
      {{ ordersStore.error }}
    </div>

    <div class="grid min-h-0 flex-1 grid-cols-1 gap-3 md:grid-cols-3 xl:grid-cols-5">
      <section
        v-for="col in KANBAN_COLUMNS"
        :key="col.status"
        :data-column="col.status"
        :class="[
          'flex min-h-0 flex-col rounded-2xl border border-t-4 border-stone-200 bg-stone-100/70 dark:border-stone-800 dark:bg-stone-900/60',
          col.accent,
        ]"
      >
        <header
          class="flex items-center justify-between border-b border-stone-200/80 px-3.5 py-2.5 dark:border-stone-800"
        >
          <h2 class="text-sm font-bold text-stone-800 dark:text-stone-100">
            {{ col.title }}
          </h2>
          <span
            class="rounded-full bg-white px-2 py-0.5 text-xs font-bold tabular-nums text-stone-700 shadow-2xs dark:bg-stone-800 dark:text-stone-200"
          >
            {{ ordersForStatus(col.status).length }}
          </span>
        </header>

        <div class="flex-1 space-y-2.5 overflow-y-auto p-2.5">
          <article
            v-for="order in ordersForStatus(col.status)"
            :key="order.id"
            :data-order-id="order.id"
            class="group cursor-pointer rounded-xl border border-stone-200 bg-white p-3 shadow-2xs transition-all hover:border-amber-500 hover:shadow-md dark:border-stone-800 dark:bg-stone-900"
            @click="openOrderDrawer(order)"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-sm font-extrabold tabular-nums text-stone-900 dark:text-stone-100">
                #{{ order.order_number }}
              </span>
              <span class="text-[11px] font-medium text-stone-500 dark:text-stone-400">
                {{ formatElapsedMinutes(order.created_at) }}
              </span>
            </div>

            <p class="mt-1 truncate text-sm font-semibold text-stone-800 dark:text-stone-200">
              {{ order.customer_name }}
            </p>

            <div
              class="mt-2 flex flex-wrap items-center gap-1.5 text-[11px] text-stone-600 dark:text-stone-400"
            >
              <span
                class="inline-flex items-center gap-1 rounded bg-stone-100 px-1.5 py-0.5 dark:bg-stone-800"
              >
                <Truck v-if="order.type === 'entrega'" class="h-3 w-3" />
                <Store v-else class="h-3 w-3" />
                {{ order.type === 'entrega' ? 'Entrega' : 'Retirada' }}
              </span>
              <span class="rounded bg-stone-100 px-1.5 py-0.5 dark:bg-stone-800">
                {{ orderOriginLabel(order.origin) }}
              </span>
              <span
                v-if="order.scheduled_for"
                class="inline-flex items-center gap-1 rounded bg-amber-100 px-1.5 py-0.5 font-semibold text-amber-900 dark:bg-amber-950 dark:text-amber-200"
              >
                <CalendarClock class="h-3 w-3" />
                Agendado
              </span>
            </div>

            <div class="mt-2.5">
              <PaymentBadge
                :method="order.payment_method"
                :status="order.payment_status"
                :change-for-cents="order.change_for_cents"
              />
            </div>

            <div
              class="mt-3 flex items-center justify-between border-t border-stone-100 pt-2 dark:border-stone-800"
            >
              <span class="text-xs text-stone-500">
                {{ order.items.length }} {{ order.items.length === 1 ? 'item' : 'itens' }}
              </span>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="rounded p-1 text-stone-400 hover:bg-stone-100 hover:text-stone-700 dark:hover:bg-stone-800 dark:hover:text-stone-200 cursor-pointer"
                  aria-label="Imprimir comanda"
                  @click.stop="openPrintModal(order)"
                >
                  <Printer class="h-3.5 w-3.5" />
                </button>
                <span class="text-sm font-bold tabular-nums text-amber-800 dark:text-amber-400">
                  {{ formatBRL(order.total_cents) }}
                </span>
              </div>
            </div>
          </article>

          <p
            v-if="ordersForStatus(col.status).length === 0"
            class="py-8 text-center text-xs text-stone-400 dark:text-stone-600"
          >
            Nenhum pedido nesta etapa
          </p>
        </div>
      </section>
    </div>

    <OrderDetailDrawer
      :open="drawerOpen"
      :order="ordersStore.selectedOrder"
      @close="drawerOpen = false"
      @open-print="openPrintModal"
    />

    <ReceiptPrintModal
      :open="printModalOpen"
      :order-id="printOrderTarget?.id ?? null"
      :order-number="printOrderTarget?.order_number"
      @close="printModalOpen = false"
    />
  </div>
</template>
