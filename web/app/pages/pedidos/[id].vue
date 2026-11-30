<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  CalendarClock,
  MapPin,
  MessageCircle,
  RefreshCw,
  ShieldAlert,
  XCircle,
} from 'lucide-vue-next'
import { toPublicApiError, usePublicApi } from '~/composables/usePublicApi'
import { useStoreInfoStore } from '~/stores/storeInfo'
import {
  deliveryStatusLabel,
  formatBRL,
  formatDateTimeBR,
  orderStatusLabel,
  orderTypeLabel,
  paymentMethodLabel,
  paymentStatusLabel,
  serviceTypeLabel,
} from '~/utils/format'

const TERMINAL_ORDER_STATUSES = new Set(['entregue', 'retirado', 'cancelado'])
const POLL_INTERVAL_MS = 10_000

const route = useRoute()
const api = usePublicApi()
const storeInfo = useStoreInfoStore()

const orderId = computed(() => String(route.params.id ?? ''))
const token = computed(() =>
  typeof route.query.token === 'string' ? route.query.token.trim() : '',
)

const {
  data: order,
  pending,
  error,
  refresh,
} = await useAsyncData(
  () => `public-order-${orderId.value}`,
  async () => {
    if (!orderId.value || !token.value) return null
    return await api.getOrder(orderId.value, token.value)
  },
  { watch: [orderId, token] },
)

const manualRefreshing = ref(false)
const cancelModalOpen = ref(false)
const cancelReason = ref('')
const cancelling = ref(false)
const cancelError = ref('')
let pollTimer: ReturnType<typeof setInterval> | null = null

const isTerminalStatus = computed(() =>
  order.value ? TERMINAL_ORDER_STATUSES.has(order.value.status) : false,
)

const canSelfCancel = computed(
  () =>
    Boolean(order.value) &&
    order.value!.status === 'novo' &&
    order.value!.payment_status !== 'pago',
)

const showContactToCancel = computed(
  () => Boolean(order.value) && !isTerminalStatus.value && !canSelfCancel.value,
)

const whatsappCancelUrl = computed(() => {
  const digits = (storeInfo.store?.whatsapp ?? '').replace(/\D+/g, '')
  if (!digits || !order.value) return ''
  const msg = encodeURIComponent(
    `Olá! Gostaria de falar sobre o pedido #${order.value.order_number}.`,
  )
  return `https://wa.me/${digits}?text=${msg}`
})

async function confirmSelfCancel(): Promise<void> {
  if (!order.value || !token.value || cancelling.value) return
  cancelling.value = true
  cancelError.value = ''
  try {
    const cancelled = await api.cancelOrder(order.value.id, token.value, cancelReason.value)
    order.value = cancelled
    cancelModalOpen.value = false
    cancelReason.value = ''
    stopPolling()
  } catch (err) {
    cancelError.value = toPublicApiError(err).message
  } finally {
    cancelling.value = false
  }
}

const errorInfo = computed(() => {
  if (!error.value) return null
  return toPublicApiError(error.value)
})

const showPixCard = computed(
  () =>
    Boolean(order.value) &&
    order.value!.payment_method === 'pix_online' &&
    order.value!.payment_status === 'pendente' &&
    order.value!.status !== 'cancelado' &&
    Boolean(order.value!.payment?.qr_code_payload),
)

async function refreshOrder(): Promise<void> {
  if (!token.value || manualRefreshing.value) return
  manualRefreshing.value = true
  try {
    await refresh()
  } finally {
    manualRefreshing.value = false
  }
}

function stopPolling(): void {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startPolling(): void {
  stopPolling()
  if (!token.value || isTerminalStatus.value || typeof document === 'undefined') return

  pollTimer = setInterval(() => {
    if (document.visibilityState === 'visible' && !isTerminalStatus.value) {
      void refreshOrder()
    }
  }, POLL_INTERVAL_MS)
}

function handleVisibilityChange(): void {
  if (document.visibilityState === 'visible' && !isTerminalStatus.value && token.value) {
    void refreshOrder()
  }
}

watch(isTerminalStatus, (terminal) => {
  if (terminal) {
    stopPolling()
  }
})

onMounted(() => {
  if (
    !order.value &&
    token.value &&
    errorInfo.value &&
    errorInfo.value.status !== 400 &&
    errorInfo.value.status !== 403 &&
    errorInfo.value.status !== 404
  ) {
    void refreshOrder()
  }
  startPolling()
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onUnmounted(() => {
  stopPolling()
  if (typeof document !== 'undefined') {
    document.removeEventListener('visibilitychange', handleVisibilityChange)
  }
})

useSeoMeta({
  title: () =>
    order.value
      ? `Pedido #${order.value.order_number} — ${storeInfo.storeName}`
      : `Acompanhar Pedido — ${storeInfo.storeName}`,
  robots: 'noindex, nofollow',
})

useHead({
  meta: [{ name: 'robots', content: 'noindex, nofollow' }],
})
</script>

<template>
  <div class="mx-auto max-w-4xl px-4 py-8 sm:px-6 sm:py-10">
    <div
      v-if="!token"
      class="rounded-3xl border border-linen-200 bg-white p-8 text-center"
      data-testid="missing-token-state"
    >
      <ShieldAlert class="mx-auto h-10 w-10 text-caramel-700" aria-hidden="true" />
      <h1 class="mt-4 font-display text-2xl font-bold text-cacao-900">
        Link de acompanhamento incompleto
      </h1>
      <p class="mt-2 text-sm text-cacao-700">
        Por segurança, este pedido só pode ser visualizado com o token de acesso incluído no link
        original.
      </p>
      <NuxtLink
        to="/cardapio"
        class="mt-6 inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-caramel-700"
      >
        Ir para o cardápio
      </NuxtLink>
    </div>

    <div v-else-if="pending && !order" class="space-y-4">
      <div class="h-28 animate-pulse rounded-3xl bg-white" />
      <div class="h-64 animate-pulse rounded-3xl bg-white" />
    </div>

    <div
      v-else-if="errorInfo && !order"
      role="alert"
      class="rounded-3xl border border-rose-200 bg-rose-50 p-8 text-center"
      data-testid="order-error-state"
    >
      <h1 class="font-display text-2xl font-bold text-rose-950">
        {{
          errorInfo.status === 403
            ? 'Token de acompanhamento inválido'
            : errorInfo.status === 404
              ? 'Pedido não encontrado'
              : 'Não foi possível carregar o pedido'
        }}
      </h1>
      <p class="mt-2 text-sm text-rose-900">{{ errorInfo.message }}</p>
      <div class="mt-6 flex justify-center gap-3">
        <NuxtLink
          to="/"
          class="inline-flex min-h-11 items-center rounded-xl bg-cacao-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-cacao-800"
        >
          Voltar ao início
        </NuxtLink>
        <button
          v-if="errorInfo.status !== 403 && errorInfo.status !== 404"
          type="button"
          class="inline-flex min-h-11 items-center rounded-xl border border-rose-300 bg-white px-5 py-2.5 text-sm font-semibold text-rose-900"
          @click="refreshOrder"
        >
          Tentar novamente
        </button>
      </div>
    </div>

    <div v-else-if="order" class="space-y-6" data-testid="order-tracking-view">
      <div
        class="flex flex-wrap items-start justify-between gap-4 rounded-3xl border border-linen-200 bg-white p-5 sm:p-6"
      >
        <div>
          <p class="text-xs font-semibold tracking-wider text-caramel-700 uppercase">
            Acompanhamento do pedido
          </p>
          <h1 class="mt-1 font-display text-3xl font-bold text-cacao-900">
            Pedido #{{ order.order_number }}
          </h1>
          <p class="mt-1 text-xs text-cacao-600">
            Realizado em {{ formatDateTimeBR(order.created_at) }} · {{ orderTypeLabel(order.type) }}
          </p>
          <p
            v-if="order.scheduled_for"
            class="mt-1 inline-flex items-center gap-1.5 text-xs font-semibold text-caramel-800"
          >
            <CalendarClock class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Agendado para {{ formatDateTimeBR(order.scheduled_for) }}</span>
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <span
            class="rounded-full bg-linen-100 px-3 py-1 text-xs font-semibold text-cacao-900"
            data-testid="order-status-badge"
          >
            Status: {{ orderStatusLabel(order.status) }}
          </span>
          <span
            class="rounded-full px-3 py-1 text-xs font-semibold"
            :class="
              order.payment_status === 'pago'
                ? 'bg-pistachio-100 text-pistachio-800'
                : 'bg-caramel-100 text-caramel-800'
            "
            data-testid="payment-status-badge"
          >
            Pagamento: {{ paymentStatusLabel(order.payment_status) }}
          </span>
          <button
            type="button"
            :disabled="manualRefreshing"
            class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-linen-300 bg-linen-50 px-3.5 py-2 text-xs font-semibold text-cacao-900 transition hover:bg-linen-100 disabled:opacity-60"
            data-testid="refresh-order-button"
            @click="refreshOrder"
          >
            <RefreshCw
              class="h-3.5 w-3.5"
              :class="manualRefreshing ? 'animate-spin' : ''"
              aria-hidden="true"
            />
            <span>Atualizar status</span>
          </button>
        </div>
      </div>

      <OrderTimeline
        :status="order.status"
        :order-type="order.type"
        :cancellation-reason="order.cancellation_reason"
      />

      <PixPaymentCard
        v-if="showPixCard && order.payment"
        :qr-code-payload="order.payment.qr_code_payload"
        :amount-cents="order.payment.amount_cents ?? order.total_cents"
        :expires-at="order.payment.expires_at ?? order.reservation_expires_at ?? null"
        :txid="order.payment.txid ?? null"
        :payment-status="order.payment.status"
        @expired="refreshOrder"
      />

      <div class="grid gap-6 md:grid-cols-12">
        <section class="rounded-3xl border border-linen-200 bg-white p-5 sm:p-6 md:col-span-7">
          <h2 class="font-display text-lg font-bold text-cacao-900">Itens do pedido</h2>
          <ul class="mt-4 divide-y divide-linen-200">
            <li
              v-for="item in order.items"
              :key="item.id"
              class="flex items-start justify-between gap-3 py-3 text-sm"
            >
              <div>
                <p class="font-semibold text-cacao-900">
                  {{ item.quantity }}x {{ item.product_name }}
                </p>
                <p class="text-xs text-cacao-600">
                  {{ item.variant_name }} · {{ serviceTypeLabel(item.service_type) }}
                </p>
                <p v-if="item.notes" class="mt-0.5 text-xs text-cacao-600 italic">
                  Obs.: {{ item.notes }}
                </p>
              </div>
              <span class="shrink-0 tabular-nums font-semibold text-cacao-900">
                {{ formatBRL(item.line_total_cents) }}
              </span>
            </li>
          </ul>

          <p v-if="order.notes" class="mt-4 rounded-2xl bg-linen-50 p-3 text-xs text-cacao-700">
            <strong>Observações:</strong> {{ order.notes }}
          </p>
        </section>

        <section
          class="space-y-4 rounded-3xl border border-linen-200 bg-white p-5 sm:p-6 md:col-span-5"
        >
          <h2 class="font-display text-lg font-bold text-cacao-900">Resumo e entrega</h2>

          <dl class="space-y-2 text-sm">
            <div class="flex justify-between text-cacao-700">
              <dt>Forma de pagamento</dt>
              <dd class="font-semibold text-cacao-900">
                {{ paymentMethodLabel(order.payment_method) }}
              </dd>
            </div>
            <div
              v-if="order.change_for_cents !== null && order.change_for_cents !== undefined"
              class="flex justify-between text-cacao-700"
            >
              <dt>Troco para</dt>
              <dd class="tabular-nums font-semibold text-cacao-900">
                {{ formatBRL(order.change_for_cents) }}
              </dd>
            </div>
            <div class="flex justify-between text-cacao-700">
              <dt>Subtotal</dt>
              <dd class="tabular-nums">{{ formatBRL(order.subtotal_cents) }}</dd>
            </div>
            <div class="flex justify-between text-cacao-700">
              <dt>Taxa de entrega</dt>
              <dd class="tabular-nums">{{ formatBRL(order.delivery_fee_cents) }}</dd>
            </div>
            <div v-if="order.discount_cents > 0" class="flex justify-between text-pistachio-800">
              <dt>Desconto</dt>
              <dd class="tabular-nums">-{{ formatBRL(order.discount_cents) }}</dd>
            </div>
            <div
              class="flex justify-between border-t border-linen-200 pt-2 text-base font-bold text-cacao-900"
            >
              <dt>Total</dt>
              <dd class="tabular-nums">{{ formatBRL(order.total_cents) }}</dd>
            </div>
          </dl>

          <div
            v-if="order.type === 'entrega' && order.delivery_address"
            class="rounded-2xl border border-linen-200 bg-linen-50 p-3.5 text-xs text-cacao-800"
          >
            <p class="flex items-center gap-1.5 font-semibold text-cacao-900">
              <MapPin class="h-3.5 w-3.5 text-caramel-700" aria-hidden="true" />
              <span>Endereço de entrega</span>
            </p>
            <p class="mt-1">
              {{ order.delivery_address.street }}, {{ order.delivery_address.number }}
              <span v-if="order.delivery_address.complement">
                — {{ order.delivery_address.complement }}
              </span>
            </p>
            <p>
              {{ order.delivery_address.neighborhood }} · {{ order.delivery_address.city }}/{{
                order.delivery_address.state
              }}
              · CEP {{ order.delivery_address.zip_code }}
            </p>
            <p v-if="order.delivery" class="mt-2 font-semibold text-caramel-800">
              Status da entrega: {{ deliveryStatusLabel(order.delivery.status) }}
              <span v-if="order.delivery.estimated_minutes">
                (~{{ order.delivery.estimated_minutes }} min)
              </span>
            </p>
          </div>

          <div
            v-if="canSelfCancel"
            class="rounded-2xl border border-rose-200 bg-rose-50/60 p-4 text-xs text-cacao-800"
          >
            <p class="font-semibold text-cacao-900">Precisa cancelar este pedido?</p>
            <p class="mt-1 text-cacao-700">
              Como o pedido ainda aguarda confirmação, você pode cancelá-lo agora mesmo.
            </p>
            <button
              type="button"
              class="mt-3 inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-rose-300 bg-white px-4 py-2 text-xs font-semibold text-rose-700 transition hover:bg-rose-50"
              data-testid="open-cancel-order-button"
              @click="cancelModalOpen = true"
            >
              <XCircle class="h-4 w-4" aria-hidden="true" />
              <span>Cancelar pedido</span>
            </button>
          </div>

          <div
            v-else-if="showContactToCancel"
            class="rounded-2xl border border-linen-200 bg-linen-50 p-4 text-xs text-cacao-800"
            data-testid="contact-to-cancel-box"
          >
            <p class="font-semibold text-cacao-900">Pedido já confirmado pela cozinha</p>
            <p class="mt-1 text-cacao-700">
              Para solicitar alterações ou cancelamento após a confirmação, fale diretamente com a
              nossa equipe.
            </p>
            <a
              v-if="whatsappCancelUrl"
              :href="whatsappCancelUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="mt-3 inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-pistachio-600 px-4 py-2 text-xs font-semibold text-white transition hover:bg-pistachio-700"
              data-testid="whatsapp-cancel-link"
            >
              <MessageCircle class="h-4 w-4" aria-hidden="true" />
              <span>Falar no WhatsApp</span>
            </a>
          </div>
        </section>
      </div>

      <div
        v-if="cancelModalOpen"
        role="dialog"
        aria-modal="true"
        aria-labelledby="cancel-modal-title"
        class="fixed inset-0 z-50 flex items-center justify-center bg-cacao-950/50 p-4"
        data-testid="cancel-order-modal"
      >
        <div class="w-full max-w-md rounded-3xl border border-linen-200 bg-white p-6 shadow-xl">
          <h2 id="cancel-modal-title" class="font-display text-lg font-bold text-cacao-900">
            Cancelar pedido #{{ order.order_number }}?
          </h2>
          <p class="mt-1 text-sm text-cacao-700">
            Esta ação cancela seu pedido imediatamente e libera os itens reservados.
          </p>

          <label class="mt-4 block text-xs font-semibold text-cacao-800" for="cancel-reason-input">
            Motivo (opcional)
          </label>
          <textarea
            id="cancel-reason-input"
            v-model="cancelReason"
            rows="3"
            maxlength="500"
            placeholder="Ex.: Mudei o endereço ou desisti da compra"
            class="mt-1.5 w-full rounded-xl border border-linen-300 bg-linen-50 px-3 py-2 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
            data-testid="cancel-reason-input"
          />

          <p
            v-if="cancelError"
            class="mt-3 rounded-xl border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-800"
            data-testid="cancel-order-error"
          >
            {{ cancelError }}
          </p>

          <div class="mt-5 flex items-center justify-end gap-2.5">
            <button
              type="button"
              :disabled="cancelling"
              class="inline-flex min-h-11 items-center rounded-xl border border-linen-300 px-4 py-2 text-xs font-semibold text-cacao-800 hover:bg-linen-100 disabled:opacity-60"
              @click="cancelModalOpen = false"
            >
              Voltar
            </button>
            <button
              type="button"
              :disabled="cancelling"
              class="inline-flex min-h-11 items-center rounded-xl bg-rose-600 px-4 py-2 text-xs font-semibold text-white hover:bg-rose-700 disabled:opacity-60"
              data-testid="confirm-cancel-order-button"
              @click="confirmSelfCancel"
            >
              {{ cancelling ? 'Cancelando...' : 'Confirmar cancelamento' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
