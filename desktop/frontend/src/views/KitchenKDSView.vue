<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Flame, Maximize2, Minimize2, Clock, Check, Play } from 'lucide-vue-next'
import AppButton from '@/components/ui/AppButton.vue'
import type { OrderResponse } from '@/api/bridge'
import { useOrdersStore } from '@/stores/orders'
import { useUIStore } from '@/stores/ui'
import {
  formatElapsedMinutes,
  formatTimeBR,
  getElapsedMinutes,
  orderTypeLabel,
} from '@/utils/format'

const ordersStore = useOrdersStore()
const ui = useUIStore()

const isFullscreen = ref(false)
const nowMs = ref(Date.now())
let timerId: ReturnType<typeof setInterval> | null = null

function syncFullscreenState(): void {
  isFullscreen.value = Boolean(document.fullscreenElement)
}

async function toggleFullscreen(): Promise<void> {
  try {
    if (!document.fullscreenElement) {
      await document.documentElement.requestFullscreen()
    } else {
      await document.exitFullscreen()
    }
  } catch {
    isFullscreen.value = !isFullscreen.value
  }
}

function timerToneClass(createdAt: string): string {
  const mins = getElapsedMinutes(createdAt, nowMs.value)
  if (mins >= 30) {
    return 'bg-rose-600 text-white'
  }
  if (mins >= 15) {
    return 'bg-amber-500 text-stone-950'
  }
  return 'bg-emerald-600 text-white'
}

async function handleStartPrep(order: OrderResponse): Promise<void> {
  try {
    await ordersStore.advanceStatus(order.id, 'em_preparo')
    ui.pushToast({
      type: 'info',
      title: `Pedido #${order.order_number} em preparo`,
    })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha ao iniciar preparo',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function handleMarkReady(order: OrderResponse): Promise<void> {
  try {
    await ordersStore.advanceStatus(order.id, 'pronto')
    ui.pushToast({
      type: 'success',
      title: `Pedido #${order.order_number} marcado como pronto!`,
    })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha ao marcar pronto',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

onMounted(() => {
  void ordersStore.fetchOrders()
  timerId = setInterval(() => {
    nowMs.value = Date.now()
  }, 15_000)
  document.addEventListener('fullscreenchange', syncFullscreenState)
})

onUnmounted(() => {
  if (timerId) clearInterval(timerId)
  document.removeEventListener('fullscreenchange', syncFullscreenState)
})
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-purple-600 text-white">
          <Flame class="h-5 w-5" />
        </div>
        <div>
          <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Cozinha (KDS)</h1>
          <p class="text-xs text-stone-500 dark:text-stone-400">
            {{ ordersStore.kitchenOrders.length }} pedidos ativos na fila de preparo
          </p>
        </div>
      </div>

      <AppButton variant="secondary" @click="toggleFullscreen">
        <Minimize2 v-if="isFullscreen" class="h-4 w-4" />
        <Maximize2 v-else class="h-4 w-4" />
        <span>{{ isFullscreen ? 'Sair da Tela Cheia' : 'Tela Cheia' }}</span>
      </AppButton>
    </div>

    <div
      v-if="ordersStore.kitchenOrders.length === 0"
      class="flex flex-1 items-center justify-center rounded-2xl border border-dashed border-stone-300 bg-white/60 p-12 text-center dark:border-stone-700 dark:bg-stone-900/40"
    >
      <div>
        <p class="text-lg font-semibold text-stone-700 dark:text-stone-300">
          Nenhum pedido pendente na cozinha
        </p>
        <p class="mt-1 text-sm text-stone-500">
          Novos pedidos confirmados aparecerão aqui automaticamente em tempo real.
        </p>
      </div>
    </div>

    <div v-else class="grid grid-cols-1 gap-4 overflow-y-auto pb-4 md:grid-cols-2 xl:grid-cols-3">
      <article
        v-for="order in ordersStore.kitchenOrders"
        :key="order.id"
        :data-kds-order-id="order.id"
        :class="[
          'flex flex-col justify-between rounded-2xl border-2 bg-white p-5 shadow-md dark:bg-stone-900',
          order.status === 'em_preparo'
            ? 'border-purple-500 dark:border-purple-600'
            : 'border-sky-400 dark:border-sky-700',
        ]"
      >
        <div class="space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <div class="flex items-center gap-2">
                <span class="text-2xl font-black tabular-nums text-stone-900 dark:text-stone-100">
                  #{{ order.order_number }}
                </span>
                <span
                  :class="[
                    'rounded-full px-2.5 py-0.5 text-xs font-bold uppercase',
                    order.status === 'em_preparo'
                      ? 'bg-purple-100 text-purple-900 dark:bg-purple-950 dark:text-purple-200'
                      : 'bg-sky-100 text-sky-900 dark:bg-sky-950 dark:text-sky-200',
                  ]"
                >
                  {{ order.status === 'em_preparo' ? 'Em Preparo' : 'Confirmado' }}
                </span>
              </div>
              <p class="mt-1 text-sm font-semibold text-stone-700 dark:text-stone-300">
                {{ order.customer_name }} • {{ orderTypeLabel(order.type) }}
              </p>
              <p
                v-if="order.scheduled_for"
                class="mt-1 text-xs font-bold text-amber-700 dark:text-amber-300"
              >
                AGENDADO: {{ formatTimeBR(order.scheduled_for) }}
              </p>
            </div>

            <span
              :class="[
                'inline-flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-bold tabular-nums',
                timerToneClass(order.created_at),
              ]"
            >
              <Clock class="h-3.5 w-3.5" />
              <span>{{ formatElapsedMinutes(order.created_at, nowMs) }}</span>
            </span>
          </div>

          <ul
            class="divide-y divide-stone-200 rounded-xl border border-stone-200 bg-stone-50/70 dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-950/50"
          >
            <li v-for="item in order.items" :key="item.id" class="p-3">
              <p class="text-base font-extrabold text-stone-900 dark:text-stone-100">
                {{ item.quantity }}x {{ item.product_name }}
                <span class="text-amber-800 dark:text-amber-400">({{ item.variant_name }})</span>
              </p>
              <p
                v-if="item.notes"
                class="mt-1.5 rounded-md bg-amber-100 px-2.5 py-1 text-sm font-bold text-amber-950 dark:bg-amber-950 dark:text-amber-200"
              >
                OBS: {{ item.notes }}
              </p>
            </li>
          </ul>

          <div
            v-if="order.notes"
            class="rounded-xl border-2 border-amber-400 bg-amber-50 p-3 text-sm font-bold text-amber-950 dark:border-amber-700 dark:bg-amber-950/60 dark:text-amber-100"
          >
            OBS DO PEDIDO: {{ order.notes }}
          </div>
        </div>

        <div class="mt-5 pt-2">
          <AppButton
            v-if="order.status === 'confirmado'"
            size="lg"
            class="w-full"
            :loading="ordersStore.mutatingId === order.id"
            @click="handleStartPrep(order)"
          >
            <Play class="h-5 w-5" />
            <span>Iniciar Preparo</span>
          </AppButton>

          <AppButton
            v-else
            variant="success"
            size="lg"
            class="w-full"
            :loading="ordersStore.mutatingId === order.id"
            @click="handleMarkReady(order)"
          >
            <Check class="h-5 w-5" />
            <span>Marcar Pronto</span>
          </AppButton>
        </div>
      </article>
    </div>
  </div>
</template>
