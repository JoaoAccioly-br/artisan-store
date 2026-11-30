<script setup lang="ts">
import { computed, ref } from 'vue'
import { Printer, ArrowRight, Ban, MapPin, CalendarClock, Copy } from 'lucide-vue-next'
import AppButton from '@/components/ui/AppButton.vue'
import AppDrawer from '@/components/ui/AppDrawer.vue'
import AppModal from '@/components/ui/AppModal.vue'
import OrderStatusBadge from '@/components/ui/OrderStatusBadge.vue'
import PaymentBadge from '@/components/ui/PaymentBadge.vue'
import type { CancelStockAction, OrderResponse, OrderTransitionTargetStatus } from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useOrdersStore } from '@/stores/orders'
import { useUIStore } from '@/stores/ui'
import { formatBRL, formatDateTimeBR, orderOriginLabel, orderTypeLabel } from '@/utils/format'

const props = defineProps<{
  open: boolean
  order: OrderResponse | null
}>()

const emit = defineEmits<{
  close: []
  openPrint: [order: OrderResponse]
}>()

const auth = useAuthStore()
const ordersStore = useOrdersStore()
const ui = useUIStore()

const markPaidOnAdvance = ref(false)
const cancelModalOpen = ref(false)
const cancelReason = ref('')
const cancelStockAction = ref<CancelStockAction>('restock')

const nextTransition = computed<{
  target: OrderTransitionTargetStatus
  label: string
} | null>(() => {
  if (!props.order) return null
  switch (props.order.status) {
    case 'novo':
      return { target: 'confirmado', label: 'Confirmar Pedido' }
    case 'confirmado':
      return { target: 'em_preparo', label: 'Iniciar Preparo' }
    case 'em_preparo':
      return { target: 'pronto', label: 'Marcar Pronto' }
    case 'pronto':
      return props.order.type === 'entrega'
        ? { target: 'saiu_para_entrega', label: 'Saiu para Entrega' }
        : { target: 'retirado', label: 'Marcar Retirado' }
    case 'saiu_para_entrega':
      return { target: 'entregue', label: 'Marcar Entregue' }
    default:
      return null
  }
})

const canCancel = computed(() => {
  if (!props.order) return false
  if (!auth.hasRole('admin', 'atendente')) return false
  return !['entregue', 'retirado', 'cancelado'].includes(props.order.status)
})

const allowsLossOnCancel = computed(() => {
  if (!props.order) return false
  return ['em_preparo', 'pronto', 'saiu_para_entrega'].includes(props.order.status)
})

const requiresStockActionOnCancel = computed(() => {
  if (!props.order) return false
  return props.order.status !== 'novo'
})

const changeDueCents = computed(() => {
  if (!props.order?.change_for_cents) return 0
  return Math.max(0, props.order.change_for_cents - props.order.total_cents)
})

async function handleAdvance(): Promise<void> {
  if (!props.order || !nextTransition.value) return
  try {
    await ordersStore.advanceStatus(
      props.order.id,
      nextTransition.value.target,
      markPaidOnAdvance.value || undefined,
    )
    markPaidOnAdvance.value = false
    ui.pushToast({
      type: 'success',
      title: `Pedido #${props.order.order_number} atualizado`,
    })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível avançar o pedido',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function openCancelModal(): void {
  cancelReason.value = ''
  cancelStockAction.value = 'restock'
  cancelModalOpen.value = true
}

async function confirmCancel(): Promise<void> {
  if (!props.order) return
  try {
    await ordersStore.cancelOrder(
      props.order.id,
      cancelReason.value,
      requiresStockActionOnCancel.value ? cancelStockAction.value : undefined,
    )
    cancelModalOpen.value = false
    ui.pushToast({
      type: 'info',
      title: `Pedido #${props.order.order_number} cancelado`,
    })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha ao cancelar pedido',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function copyPixPayload(payload: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(payload)
    ui.pushToast({ type: 'success', title: 'Código Pix copiado' })
  } catch {
    ui.pushToast({ type: 'warning', title: 'Copie manualmente o código Pix' })
  }
}
</script>

<template>
  <AppDrawer
    :open="open && !!order"
    :title="order ? `Pedido #${order.order_number}` : ''"
    :subtitle="order ? `Criado em ${formatDateTimeBR(order.created_at)}` : ''"
    @close="emit('close')"
  >
    <div v-if="order" class="space-y-5">
      <div class="flex flex-wrap items-center gap-2">
        <OrderStatusBadge :status="order.status" />
        <PaymentBadge
          :method="order.payment_method"
          :status="order.payment_status"
          :change-for-cents="order.change_for_cents"
        />
        <span
          class="rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-700 dark:bg-stone-800 dark:text-stone-300"
        >
          {{ orderTypeLabel(order.type) }} • {{ orderOriginLabel(order.origin) }}
        </span>
      </div>

      <div
        v-if="order.scheduled_for"
        class="flex items-center gap-2 rounded-xl border border-amber-300 bg-amber-50 px-3.5 py-2.5 text-xs font-semibold text-amber-900 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-200"
      >
        <CalendarClock class="h-4 w-4 shrink-0" />
        <span>Agendado para {{ formatDateTimeBR(order.scheduled_for) }}</span>
      </div>

      <section
        class="rounded-xl border border-stone-200 bg-stone-50/70 p-4 dark:border-stone-800 dark:bg-stone-950/40"
      >
        <h3 class="text-xs font-semibold tracking-wider text-stone-500 uppercase">Cliente</h3>
        <p class="mt-1 text-sm font-semibold text-stone-900 dark:text-stone-100">
          {{ order.customer_name }}
        </p>
        <p v-if="order.customer_phone" class="text-xs text-stone-600 dark:text-stone-400">
          Tel: {{ order.customer_phone }}
        </p>
        <p v-if="order.customer_email" class="text-xs text-stone-600 dark:text-stone-400">
          {{ order.customer_email }}
        </p>
        <div
          v-if="order.delivery_address"
          class="mt-3 flex items-start gap-2 border-t border-stone-200 pt-3 text-xs text-stone-700 dark:border-stone-800 dark:text-stone-300"
        >
          <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-amber-700" />
          <div>
            <p class="font-medium">
              {{ order.delivery_address.street }}, {{ order.delivery_address.number }}
              <span v-if="order.delivery_address.complement">
                — {{ order.delivery_address.complement }}
              </span>
            </p>
            <p>
              {{ order.delivery_address.neighborhood }} • {{ order.delivery_address.city }}/{{
                order.delivery_address.state
              }}
              • CEP {{ order.delivery_address.zip_code }}
            </p>
            <p v-if="order.delivery_address.reference" class="mt-0.5 text-stone-500">
              Ref: {{ order.delivery_address.reference }}
            </p>
          </div>
        </div>
      </section>

      <section class="space-y-2">
        <h3 class="text-xs font-semibold tracking-wider text-stone-500 uppercase">Itens</h3>
        <div
          class="divide-y divide-stone-200 rounded-xl border border-stone-200 dark:divide-stone-800 dark:border-stone-800"
        >
          <div v-for="item in order.items" :key="item.id" class="p-3">
            <div class="flex items-start justify-between gap-3">
              <div>
                <p class="text-sm font-semibold text-stone-900 dark:text-stone-100">
                  {{ item.quantity }}x {{ item.product_name }}
                  <span class="font-normal text-stone-600 dark:text-stone-400">
                    ({{ item.variant_name }})
                  </span>
                </p>
                <p
                  v-if="item.notes"
                  class="mt-1 text-xs font-medium text-amber-800 dark:text-amber-300"
                >
                  Obs: {{ item.notes }}
                </p>
              </div>
              <span class="text-sm font-semibold tabular-nums text-stone-900 dark:text-stone-100">
                {{ formatBRL(item.line_total_cents) }}
              </span>
            </div>
          </div>
        </div>
      </section>

      <section
        class="space-y-1.5 rounded-xl border border-stone-200 p-4 text-sm dark:border-stone-800"
      >
        <div class="flex justify-between text-stone-600 dark:text-stone-400">
          <span>Subtotal</span>
          <span class="tabular-nums">{{ formatBRL(order.subtotal_cents) }}</span>
        </div>
        <div
          v-if="order.delivery_fee_cents > 0"
          class="flex justify-between text-stone-600 dark:text-stone-400"
        >
          <span>Taxa de entrega</span>
          <span class="tabular-nums">{{ formatBRL(order.delivery_fee_cents) }}</span>
        </div>
        <div
          v-if="order.discount_cents > 0"
          class="flex justify-between text-emerald-700 dark:text-emerald-400"
        >
          <span>Desconto</span>
          <span class="tabular-nums">-{{ formatBRL(order.discount_cents) }}</span>
        </div>
        <div
          class="flex justify-between border-t border-stone-200 pt-2 text-base font-bold text-stone-900 dark:border-stone-800 dark:text-stone-100"
        >
          <span>Total</span>
          <span class="tabular-nums">{{ formatBRL(order.total_cents) }}</span>
        </div>
        <div
          v-if="order.change_for_cents"
          class="mt-2 flex justify-between rounded-lg bg-amber-50 px-3 py-2 text-xs font-semibold text-amber-900 dark:bg-amber-950/60 dark:text-amber-200"
        >
          <span>Troco para {{ formatBRL(order.change_for_cents) }}</span>
          <span class="tabular-nums">Levar {{ formatBRL(changeDueCents) }}</span>
        </div>
      </section>

      <div
        v-if="order.payment?.qr_code_payload"
        class="rounded-xl border border-stone-200 p-3 text-xs dark:border-stone-800"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="font-semibold text-stone-700 dark:text-stone-300">Pix Copia e Cola</span>
          <button
            type="button"
            class="inline-flex items-center gap-1 text-amber-700 hover:underline dark:text-amber-400 cursor-pointer"
            @click="copyPixPayload(order.payment.qr_code_payload)"
          >
            <Copy class="h-3.5 w-3.5" />
            <span>Copiar</span>
          </button>
        </div>
        <p class="mt-1.5 truncate font-mono text-[11px] text-stone-500">
          {{ order.payment.qr_code_payload }}
        </p>
      </div>

      <div
        v-if="order.notes"
        class="rounded-xl border border-amber-200 bg-amber-50/70 p-3 text-xs text-amber-950 dark:border-amber-900 dark:bg-amber-950/40 dark:text-amber-200"
      >
        <span class="font-bold">Observações do pedido:</span> {{ order.notes }}
      </div>

      <div
        v-if="order.payment_status === 'pendente' && nextTransition"
        class="flex items-center gap-2 rounded-lg border border-stone-200 px-3 py-2 text-xs dark:border-stone-800"
      >
        <input id="mark-paid-toggle" v-model="markPaidOnAdvance" type="checkbox" class="rounded" />
        <label for="mark-paid-toggle" class="cursor-pointer text-stone-700 dark:text-stone-300">
          Marcar pagamento como <strong>pago</strong> nesta etapa
        </label>
      </div>
    </div>

    <template v-if="order" #footer>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <AppButton variant="secondary" size="sm" @click="emit('openPrint', order)">
            <Printer class="h-4 w-4" />
            <span>Comanda 80mm</span>
          </AppButton>
          <AppButton v-if="canCancel" variant="danger" size="sm" @click="openCancelModal">
            <Ban class="h-4 w-4" />
            <span>Cancelar</span>
          </AppButton>
        </div>

        <AppButton
          v-if="nextTransition"
          :loading="ordersStore.mutatingId === order.id"
          @click="handleAdvance"
        >
          <span>{{ nextTransition.label }}</span>
          <ArrowRight class="h-4 w-4" />
        </AppButton>
      </div>
    </template>
  </AppDrawer>

  <AppModal
    :open="cancelModalOpen"
    :title="`Cancelar Pedido #${order?.order_number ?? ''}`"
    @close="cancelModalOpen = false"
  >
    <div class="space-y-4">
      <div>
        <label class="mb-1.5 block text-xs font-semibold text-stone-700 dark:text-stone-300">
          Motivo do cancelamento
        </label>
        <textarea
          v-model="cancelReason"
          rows="2"
          placeholder="Ex.: Solicitado pelo cliente"
          class="w-full rounded-lg border border-stone-300 bg-white p-2.5 text-sm text-stone-900 focus:border-amber-600 focus:outline-none dark:border-stone-700 dark:bg-stone-900 dark:text-stone-100"
        />
      </div>

      <div v-if="requiresStockActionOnCancel" class="space-y-2">
        <p class="text-xs font-semibold text-stone-700 dark:text-stone-300">
          Tratamento de estoque (pedido já confirmado)
        </p>
        <label
          class="flex cursor-pointer items-start gap-2.5 rounded-xl border border-stone-200 p-3 dark:border-stone-700"
        >
          <input v-model="cancelStockAction" type="radio" value="restock" class="mt-0.5" />
          <div>
            <p class="text-sm font-semibold text-stone-900 dark:text-stone-100">
              Devolver ao estoque (restock)
            </p>
            <p class="text-xs text-stone-500">Estorna as quantidades para o saldo disponível.</p>
          </div>
        </label>

        <label
          :class="[
            'flex items-start gap-2.5 rounded-xl border p-3',
            allowsLossOnCancel
              ? 'cursor-pointer border-stone-200 dark:border-stone-700'
              : 'cursor-not-allowed border-stone-200/60 opacity-50 dark:border-stone-800',
          ]"
        >
          <input
            v-model="cancelStockAction"
            type="radio"
            value="loss"
            :disabled="!allowsLossOnCancel"
            class="mt-0.5"
          />
          <div>
            <p class="text-sm font-semibold text-stone-900 dark:text-stone-100">
              Registrar perda / descarte (loss)
            </p>
            <p class="text-xs text-stone-500">
              Permitido apenas quando o pedido já está em preparo, pronto ou saiu para entrega.
            </p>
          </div>
        </label>
      </div>

      <p v-else class="text-xs text-stone-500">
        Pedido ainda em status <strong>Novo</strong>: o cancelamento apenas libera a reserva de
        estoque.
      </p>

      <div class="flex justify-end gap-2 pt-2">
        <AppButton variant="ghost" @click="cancelModalOpen = false">Voltar</AppButton>
        <AppButton
          variant="danger"
          :loading="ordersStore.mutatingId === order?.id"
          @click="confirmCancel"
        >
          Confirmar cancelamento
        </AppButton>
      </div>
    </div>
  </AppModal>
</template>
