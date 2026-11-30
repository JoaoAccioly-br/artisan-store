<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  AlertTriangle,
  ArrowLeft,
  CalendarClock,
  CheckCircle2,
  MapPin,
  ShieldCheck,
  ShoppingBag,
  Store,
  Truck,
} from 'lucide-vue-next'
import type { CreatePublicOrderRequest, DeliveryQuoteResponse } from '~/composables/usePublicApi'
import { PublicApiError, toPublicApiError, usePublicApi } from '~/composables/usePublicApi'
import { useCartStore, type CartReconciliationNotice } from '~/stores/cart'
import { useStoreInfoStore } from '~/stores/storeInfo'
import {
  filterPaymentMethodsForOrderType,
  validateCheckoutInput,
  type CheckoutFormInput,
} from '~/utils/checkout'
import {
  formatBRL,
  formatCEP,
  formatPhoneBR,
  normalizeCEPDigits,
  normalizePhoneDigits,
  paymentMethodLabel,
  serviceTypeLabel,
  type OrderType,
  type PaymentMethod,
} from '~/utils/format'
import { resolveOrderIdempotencyKey, type IdempotencyKeyState } from '~/utils/idempotency'

const api = usePublicApi()
const cart = useCartStore()
const storeInfo = useStoreInfoStore()

const reconciliationNotices = ref<CartReconciliationNotice[]>([])
const reconciling = ref(false)

const deliveryQuote = ref<DeliveryQuoteResponse | null>(null)
const quoteLoading = ref(false)
const quoteError = ref('')
const lastQuotedSignature = ref('')

const submitLoading = ref(false)
const submitError = ref('')
const fieldErrors = ref<Record<string, string>>({})
const idempotencyState = ref<IdempotencyKeyState | null>(null)

const form = reactive<CheckoutFormInput>({
  type: 'entrega',
  customer_name: '',
  customer_phone: '',
  customer_email: '',
  delivery_address: {
    street: '',
    number: '',
    complement: '',
    neighborhood: '',
    city: '',
    state: 'SP',
    zip_code: '',
    reference: '',
  },
  payment_method: 'pix_online',
  change_for_cents: null,
  notes: '',
  is_scheduled: false,
  scheduled_for: '',
})

const availablePaymentMethods = computed<PaymentMethod[]>(() =>
  filterPaymentMethodsForOrderType(storeInfo.acceptedPaymentMethods, form.type),
)

const isClosedAndBlocked = computed(
  () => Boolean(storeInfo.store) && !storeInfo.isOpenNow && !storeInfo.allowScheduling,
)

const requiresScheduling = computed(
  () => Boolean(storeInfo.store) && !storeInfo.isOpenNow && storeInfo.allowScheduling,
)

const deliveryFeeCents = computed(() => {
  if (form.type === 'retirada') return 0
  return deliveryQuote.value?.fee_cents ?? 0
})

const totalCents = computed(() => cart.subtotalCents + deliveryFeeCents.value)

const estimatedChangeCents = computed(() => {
  if (
    form.payment_method !== 'dinheiro_entrega' ||
    form.change_for_cents === null ||
    form.change_for_cents < totalCents.value
  ) {
    return null
  }
  return form.change_for_cents - totalCents.value
})

const currentQuoteSignature = computed(() => {
  const cep = normalizeCEPDigits(form.delivery_address.zip_code)
  const neighborhood = form.delivery_address.neighborhood.trim().toLowerCase()
  return `${cep}::${neighborhood}`
})

const minScheduleLocal = computed(() => {
  const nowPlus = new Date(Date.now() + 30 * 60_000)
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'America/Sao_Paulo',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).formatToParts(nowPlus)

  const getPart = (type: string): string => parts.find((p) => p.type === type)?.value ?? '00'
  return `${getPart('year')}-${getPart('month')}-${getPart('day')}T${getPart('hour')}:${getPart('minute')}`
})

watch(
  availablePaymentMethods,
  (methods) => {
    if (methods.length > 0 && !methods.includes(form.payment_method)) {
      form.payment_method = methods[0]!
    }
  },
  { immediate: true },
)

watch(
  () => form.type,
  (nextType) => {
    if (nextType === 'retirada') {
      quoteError.value = ''
    }
    if (form.payment_method !== 'dinheiro_entrega') {
      form.change_for_cents = null
    }
  },
)

watch(
  () => form.payment_method,
  (method) => {
    if (method !== 'dinheiro_entrega') {
      form.change_for_cents = null
      delete fieldErrors.value.change_for_cents
    }
  },
)

watch(
  requiresScheduling,
  (required) => {
    if (required) {
      form.is_scheduled = true
    }
  },
  { immediate: true },
)

function setOrderType(type: OrderType): void {
  form.type = type
}

function handlePhoneInput(event: Event): void {
  const target = event.target as HTMLInputElement
  const formatted = formatPhoneBR(target.value)
  form.customer_phone = formatted
  target.value = formatted
}

function handleCepInput(event: Event): void {
  const target = event.target as HTMLInputElement
  const formatted = formatCEP(target.value)
  form.delivery_address.zip_code = formatted
  target.value = formatted
  quoteError.value = ''

  if (normalizeCEPDigits(formatted).length === 8) {
    void fetchDeliveryQuote()
  } else {
    deliveryQuote.value = null
    lastQuotedSignature.value = ''
  }
}

async function fetchDeliveryQuote(): Promise<DeliveryQuoteResponse | null> {
  const zipDigits = normalizeCEPDigits(form.delivery_address.zip_code)
  const neighborhood = form.delivery_address.neighborhood.trim()
  if (zipDigits.length !== 8 && !neighborhood) {
    quoteError.value = 'Informe um CEP válido com 8 dígitos para calcular o frete.'
    deliveryQuote.value = null
    return null
  }

  quoteLoading.value = true
  quoteError.value = ''
  try {
    const quote = await api.quoteDelivery({
      zip_code: zipDigits ? formatCEP(zipDigits) : undefined,
      neighborhood: neighborhood || undefined,
    })
    deliveryQuote.value = quote
    lastQuotedSignature.value = currentQuoteSignature.value
    if (!form.delivery_address.neighborhood.trim() && quote.neighborhood) {
      form.delivery_address.neighborhood = quote.neighborhood
      lastQuotedSignature.value = currentQuoteSignature.value
    }
    return quote
  } catch (err) {
    deliveryQuote.value = null
    lastQuotedSignature.value = ''
    const apiErr = toPublicApiError(err)
    quoteError.value = apiErr.message
    return null
  } finally {
    quoteLoading.value = false
  }
}

async function handleSubmit(): Promise<void> {
  submitError.value = ''
  fieldErrors.value = {}

  if (cart.isEmpty) {
    submitError.value = 'Sua sacola está vazia.'
    return
  }

  if (form.type === 'entrega') {
    const hasFreshQuote =
      Boolean(deliveryQuote.value) && lastQuotedSignature.value === currentQuoteSignature.value
    if (!hasFreshQuote) {
      const quote = await fetchDeliveryQuote()
      if (!quote) {
        submitError.value =
          quoteError.value || 'Não foi possível calcular o frete para o endereço informado.'
        return
      }
    }
  }

  const validation = validateCheckoutInput(form, {
    isOpenNow: storeInfo.isOpenNow,
    allowScheduling: storeInfo.allowScheduling,
    acceptedPaymentMethods: storeInfo.acceptedPaymentMethods,
    totalCents: totalCents.value,
  })

  if (!validation.success) {
    fieldErrors.value = validation.errors
    submitError.value = 'Verifique os campos destacados antes de concluir seu pedido.'
    return
  }

  idempotencyState.value = resolveOrderIdempotencyKey(idempotencyState.value, cart.items)

  const payload: CreatePublicOrderRequest = {
    type: form.type,
    customer_name: form.customer_name.trim(),
    customer_phone: normalizePhoneDigits(form.customer_phone),
    customer_email: form.customer_email.trim() || undefined,
    delivery_address:
      form.type === 'entrega'
        ? {
            street: form.delivery_address.street.trim(),
            number: form.delivery_address.number.trim(),
            complement: form.delivery_address.complement.trim() || undefined,
            neighborhood: form.delivery_address.neighborhood.trim(),
            city: form.delivery_address.city.trim(),
            state: form.delivery_address.state.trim().toUpperCase(),
            zip_code: formatCEP(form.delivery_address.zip_code),
            reference: form.delivery_address.reference.trim() || undefined,
          }
        : undefined,
    payment_method: form.payment_method,
    change_for_cents: form.payment_method === 'dinheiro_entrega' ? form.change_for_cents : null,
    notes: form.notes.trim() || undefined,
    scheduled_for: validation.scheduledForIso,
    items: cart.items.map((item) => ({
      product_variant_id: item.productVariantId,
      quantity: item.quantity,
      notes: item.notes || undefined,
    })),
  }

  submitLoading.value = true
  try {
    const order = await api.createOrder(idempotencyState.value.key, payload)
    cart.saveRecentOrder({
      orderId: order.id,
      orderNumber: order.order_number,
      publicToken: order.public_token,
      createdAt: order.created_at,
    })
    cart.clear()
    await navigateTo(`/pedidos/${order.id}?token=${encodeURIComponent(order.public_token)}`)
  } catch (err) {
    const apiErr = err instanceof PublicApiError ? err : toPublicApiError(err)
    if (apiErr.hasReason('IDEMPOTENCY_KEY_CONFLICT')) {
      // Gera nova chave apenas se a API sinalizar divergência de payload com chave anterior.
      idempotencyState.value = null
    }
    if (apiErr.hasReason('DELIVERY_ZONE_NOT_COVERED')) {
      quoteError.value = apiErr.message
    }
    submitError.value = apiErr.message
  } finally {
    submitLoading.value = false
  }
}

onMounted(async () => {
  cart.hydrate()
  await storeInfo.fetchStore(true)

  if (!cart.isEmpty) {
    reconciling.value = true
    try {
      const freshMenu = await api.getMenu()
      reconciliationNotices.value = cart.reconcileWithMenu(freshMenu)
    } catch {
      // Se o menu falhar temporariamente, a validação definitiva acontecerá no servidor ao enviar o pedido.
    } finally {
      reconciling.value = false
    }
  }
})

useSeoMeta({
  title: () => `Finalizar Pedido — ${storeInfo.storeName}`,
  robots: 'noindex, nofollow',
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
      <div class="mb-6 flex items-center justify-between gap-4">
        <div>
          <NuxtLink
            to="/cardapio"
            class="inline-flex min-h-10 items-center gap-1.5 text-xs font-semibold text-cacao-700 hover:text-caramel-700"
          >
            <ArrowLeft class="h-4 w-4" aria-hidden="true" />
            <span>Continuar comprando</span>
          </NuxtLink>
          <h1 class="mt-1 font-display text-3xl font-bold text-cacao-900">Finalizar pedido</h1>
        </div>
      </div>

      <div
        v-if="cart.hydrated && cart.isEmpty"
        class="rounded-3xl border border-linen-200 bg-white p-10 text-center"
        data-testid="checkout-empty-cart"
      >
        <ShoppingBag class="mx-auto h-10 w-10 text-caramel-600" aria-hidden="true" />
        <h2 class="mt-4 font-display text-2xl font-bold text-cacao-900">Sua sacola está vazia</h2>
        <p class="mt-2 text-sm text-cacao-700">
          Adicione doces do nosso cardápio antes de finalizar o pedido.
        </p>
        <NuxtLink
          to="/cardapio"
          class="mt-6 inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-6 py-2.5 text-sm font-semibold text-white hover:bg-caramel-700"
        >
          Explorar cardápio
        </NuxtLink>
      </div>

      <form v-else novalidate class="grid gap-8 lg:grid-cols-12" @submit.prevent="handleSubmit">
        <div class="space-y-6 lg:col-span-7">
          <div
            v-if="reconciliationNotices.length > 0"
            role="status"
            class="rounded-3xl border border-caramel-500/40 bg-caramel-50 p-4"
            data-testid="reconciliation-notices"
          >
            <div class="flex items-start gap-2.5">
              <AlertTriangle class="mt-0.5 h-5 w-5 shrink-0 text-caramel-700" aria-hidden="true" />
              <div>
                <p class="text-sm font-bold text-cacao-900">
                  Atualizamos sua sacola com o cardápio vigente
                </p>
                <ul class="mt-1.5 list-disc space-y-1 pl-4 text-xs text-cacao-800">
                  <li v-for="(notice, idx) in reconciliationNotices" :key="idx">
                    {{ notice.message }}
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <div
            v-if="isClosedAndBlocked"
            role="alert"
            class="rounded-3xl border border-rose-200 bg-rose-50 p-5 text-rose-900"
            data-testid="checkout-closed-blocked"
          >
            <p class="font-semibold">A loja está fechada e não aceita agendamentos no momento</p>
            <p class="mt-1 text-sm text-rose-800">
              Você pode manter os itens salvos na sacola e voltar quando estivermos abertos.
            </p>
          </div>

          <section class="rounded-3xl border border-linen-200 bg-white p-5 sm:p-6">
            <h2 class="font-display text-xl font-bold text-cacao-900">1. Seus dados</h2>
            <div class="mt-4 grid gap-4 sm:grid-cols-2">
              <div class="sm:col-span-2">
                <label for="customer-name" class="block text-sm font-semibold text-cacao-900">
                  Nome completo *
                </label>
                <input
                  id="customer-name"
                  v-model="form.customer_name"
                  type="text"
                  autocomplete="name"
                  required
                  placeholder="Ex.: Ana Souza"
                  :aria-invalid="Boolean(fieldErrors.customer_name)"
                  class="mt-1.5 min-h-11 w-full rounded-xl border px-3.5 py-2.5 text-sm text-cacao-900 focus:outline-none"
                  :class="
                    fieldErrors.customer_name
                      ? 'border-rose-600 focus:border-rose-700'
                      : 'border-linen-300 focus:border-caramel-600'
                  "
                  data-testid="customer-name-input"
                />
                <p v-if="fieldErrors.customer_name" class="mt-1 text-xs font-medium text-rose-700">
                  {{ fieldErrors.customer_name }}
                </p>
              </div>

              <div>
                <label for="customer-phone" class="block text-sm font-semibold text-cacao-900">
                  Telefone / WhatsApp *
                </label>
                <input
                  id="customer-phone"
                  :value="form.customer_phone"
                  type="tel"
                  autocomplete="tel"
                  required
                  placeholder="(11) 99999-8888"
                  :aria-invalid="Boolean(fieldErrors.customer_phone)"
                  class="mt-1.5 min-h-11 w-full rounded-xl border px-3.5 py-2.5 text-sm text-cacao-900 focus:outline-none"
                  :class="
                    fieldErrors.customer_phone
                      ? 'border-rose-600 focus:border-rose-700'
                      : 'border-linen-300 focus:border-caramel-600'
                  "
                  data-testid="customer-phone-input"
                  @input="handlePhoneInput"
                />
                <p v-if="fieldErrors.customer_phone" class="mt-1 text-xs font-medium text-rose-700">
                  {{ fieldErrors.customer_phone }}
                </p>
              </div>

              <div>
                <label for="customer-email" class="block text-sm font-semibold text-cacao-900">
                  E-mail (opcional)
                </label>
                <input
                  id="customer-email"
                  v-model="form.customer_email"
                  type="email"
                  autocomplete="email"
                  placeholder="ana@exemplo.com"
                  :aria-invalid="Boolean(fieldErrors.customer_email)"
                  class="mt-1.5 min-h-11 w-full rounded-xl border px-3.5 py-2.5 text-sm text-cacao-900 focus:outline-none"
                  :class="
                    fieldErrors.customer_email
                      ? 'border-rose-600 focus:border-rose-700'
                      : 'border-linen-300 focus:border-caramel-600'
                  "
                  data-testid="customer-email-input"
                />
                <p v-if="fieldErrors.customer_email" class="mt-1 text-xs font-medium text-rose-700">
                  {{ fieldErrors.customer_email }}
                </p>
              </div>
            </div>
          </section>

          <section class="rounded-3xl border border-linen-200 bg-white p-5 sm:p-6">
            <h2 class="font-display text-xl font-bold text-cacao-900">2. Entrega ou retirada</h2>

            <div class="mt-4 grid grid-cols-2 gap-3" role="group" aria-label="Tipo de pedido">
              <button
                type="button"
                class="flex min-h-12 items-center justify-center gap-2 rounded-2xl border px-4 py-3 text-sm font-semibold transition"
                :class="
                  form.type === 'entrega'
                    ? 'border-caramel-600 bg-caramel-50 text-caramel-800 ring-2 ring-caramel-600/20'
                    : 'border-linen-200 bg-linen-50 text-cacao-800 hover:bg-linen-100'
                "
                data-testid="order-type-entrega"
                @click="setOrderType('entrega')"
              >
                <Truck class="h-4 w-4" aria-hidden="true" />
                <span>Entrega</span>
              </button>

              <button
                type="button"
                class="flex min-h-12 items-center justify-center gap-2 rounded-2xl border px-4 py-3 text-sm font-semibold transition"
                :class="
                  form.type === 'retirada'
                    ? 'border-caramel-600 bg-caramel-50 text-caramel-800 ring-2 ring-caramel-600/20'
                    : 'border-linen-200 bg-linen-50 text-cacao-800 hover:bg-linen-100'
                "
                data-testid="order-type-retirada"
                @click="setOrderType('retirada')"
              >
                <Store class="h-4 w-4" aria-hidden="true" />
                <span>Retirada no balcão</span>
              </button>
            </div>

            <div v-if="form.type === 'entrega'" class="mt-5 space-y-4">
              <div class="flex flex-col gap-3 sm:flex-row sm:items-end">
                <div class="flex-1">
                  <label for="addr-zip" class="block text-sm font-semibold text-cacao-900">
                    CEP *
                  </label>
                  <input
                    id="addr-zip"
                    :value="form.delivery_address.zip_code"
                    type="text"
                    inputmode="numeric"
                    autocomplete="postal-code"
                    placeholder="01001-000"
                    maxlength="9"
                    :aria-invalid="Boolean(fieldErrors['delivery_address.zip_code'] || quoteError)"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm tabular-nums text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-zip-input"
                    @input="handleCepInput"
                  />
                </div>
                <button
                  type="button"
                  :disabled="quoteLoading"
                  class="inline-flex min-h-11 items-center justify-center rounded-xl bg-cacao-900 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-cacao-800 disabled:opacity-60"
                  data-testid="quote-delivery-button"
                  @click="fetchDeliveryQuote"
                >
                  {{ quoteLoading ? 'Calculando...' : 'Calcular frete' }}
                </button>
              </div>
              <p
                v-if="fieldErrors['delivery_address.zip_code']"
                class="text-xs font-medium text-rose-700"
              >
                {{ fieldErrors['delivery_address.zip_code'] }}
              </p>

              <div
                v-if="deliveryQuote"
                class="flex items-center justify-between rounded-2xl border border-pistachio-700/30 bg-pistachio-50 px-4 py-3 text-sm text-pistachio-800"
                data-testid="delivery-quote-result"
              >
                <span class="flex items-center gap-2 font-semibold">
                  <CheckCircle2 class="h-4 w-4 shrink-0" aria-hidden="true" />
                  <span>
                    Zona: {{ deliveryQuote.neighborhood }} · ~{{ deliveryQuote.estimated_minutes }}
                    min
                  </span>
                </span>
                <span class="tabular-nums font-bold">
                  {{ formatBRL(deliveryQuote.fee_cents) }}
                </span>
              </div>

              <p
                v-if="quoteError"
                role="alert"
                class="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-semibold text-rose-800"
                data-testid="delivery-quote-error"
              >
                {{ quoteError }}
              </p>

              <div class="grid gap-4 sm:grid-cols-12">
                <div class="sm:col-span-8">
                  <label for="addr-street" class="block text-sm font-semibold text-cacao-900">
                    Rua / Avenida *
                  </label>
                  <input
                    id="addr-street"
                    v-model="form.delivery_address.street"
                    type="text"
                    autocomplete="address-line1"
                    placeholder="Rua das Flores"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-street-input"
                  />
                  <p
                    v-if="fieldErrors['delivery_address.street']"
                    class="mt-1 text-xs font-medium text-rose-700"
                  >
                    {{ fieldErrors['delivery_address.street'] }}
                  </p>
                </div>

                <div class="sm:col-span-4">
                  <label for="addr-number" class="block text-sm font-semibold text-cacao-900">
                    Número *
                  </label>
                  <input
                    id="addr-number"
                    v-model="form.delivery_address.number"
                    type="text"
                    placeholder="123"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-number-input"
                  />
                  <p
                    v-if="fieldErrors['delivery_address.number']"
                    class="mt-1 text-xs font-medium text-rose-700"
                  >
                    {{ fieldErrors['delivery_address.number'] }}
                  </p>
                </div>

                <div class="sm:col-span-6">
                  <label for="addr-complement" class="block text-sm font-semibold text-cacao-900">
                    Complemento
                  </label>
                  <input
                    id="addr-complement"
                    v-model="form.delivery_address.complement"
                    type="text"
                    placeholder="Apto 42"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-complement-input"
                  />
                </div>

                <div class="sm:col-span-6">
                  <label for="addr-neighborhood" class="block text-sm font-semibold text-cacao-900">
                    Bairro *
                  </label>
                  <input
                    id="addr-neighborhood"
                    v-model="form.delivery_address.neighborhood"
                    type="text"
                    placeholder="Centro"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-neighborhood-input"
                  />
                  <p
                    v-if="fieldErrors['delivery_address.neighborhood']"
                    class="mt-1 text-xs font-medium text-rose-700"
                  >
                    {{ fieldErrors['delivery_address.neighborhood'] }}
                  </p>
                </div>

                <div class="sm:col-span-8">
                  <label for="addr-city" class="block text-sm font-semibold text-cacao-900">
                    Cidade *
                  </label>
                  <input
                    id="addr-city"
                    v-model="form.delivery_address.city"
                    type="text"
                    autocomplete="address-level2"
                    placeholder="São Paulo"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-city-input"
                  />
                  <p
                    v-if="fieldErrors['delivery_address.city']"
                    class="mt-1 text-xs font-medium text-rose-700"
                  >
                    {{ fieldErrors['delivery_address.city'] }}
                  </p>
                </div>

                <div class="sm:col-span-4">
                  <label for="addr-state" class="block text-sm font-semibold text-cacao-900">
                    UF *
                  </label>
                  <input
                    id="addr-state"
                    v-model="form.delivery_address.state"
                    type="text"
                    maxlength="2"
                    placeholder="SP"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm uppercase text-cacao-900 focus:border-caramel-600 focus:outline-none"
                    data-testid="address-state-input"
                  />
                  <p
                    v-if="fieldErrors['delivery_address.state']"
                    class="mt-1 text-xs font-medium text-rose-700"
                  >
                    {{ fieldErrors['delivery_address.state'] }}
                  </p>
                </div>

                <div class="sm:col-span-12">
                  <label for="addr-reference" class="block text-sm font-semibold text-cacao-900">
                    Ponto de referência (opcional)
                  </label>
                  <input
                    id="addr-reference"
                    v-model="form.delivery_address.reference"
                    type="text"
                    placeholder="Próximo à praça central"
                    class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 px-3.5 py-2.5 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none"
                  />
                </div>
              </div>
            </div>

            <div
              v-else
              class="mt-5 rounded-2xl border border-linen-200 bg-linen-50 p-4 text-sm text-cacao-800"
            >
              <p class="flex items-start gap-2 font-semibold text-cacao-900">
                <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-caramel-700" aria-hidden="true" />
                <span>Retirada sem custo de entrega</span>
              </p>
              <p v-if="storeInfo.store?.address_line" class="mt-1 text-xs text-cacao-700">
                Endereço da loja: {{ storeInfo.store.address_line }}
              </p>
            </div>

            <div v-if="storeInfo.allowScheduling" class="mt-5 border-t border-linen-200 pt-5">
              <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-2">
                  <CalendarClock class="h-4 w-4 text-caramel-700" aria-hidden="true" />
                  <span class="text-sm font-semibold text-cacao-900">
                    {{
                      requiresScheduling
                        ? 'Agendamento obrigatório (loja fechada)'
                        : 'Agendar para data e horário específicos'
                    }}
                  </span>
                </div>
                <label
                  v-if="!requiresScheduling"
                  class="inline-flex min-h-11 cursor-pointer items-center gap-2 text-xs font-semibold text-cacao-800"
                >
                  <input
                    v-model="form.is_scheduled"
                    type="checkbox"
                    class="h-4 w-4 accent-caramel-600"
                    data-testid="schedule-toggle"
                  />
                  <span>Agendar</span>
                </label>
              </div>

              <div v-if="requiresScheduling || form.is_scheduled" class="mt-3">
                <label for="scheduled-for" class="block text-xs font-semibold text-cacao-700">
                  Data e hora desejada (horário de Brasília) *
                </label>
                <input
                  id="scheduled-for"
                  v-model="form.scheduled_for"
                  type="datetime-local"
                  :min="minScheduleLocal"
                  class="mt-1.5 min-h-11 w-full rounded-xl border border-linen-300 bg-white px-3.5 py-2 text-sm text-cacao-900 focus:border-caramel-600 focus:outline-none sm:max-w-xs"
                  data-testid="scheduled-for-input"
                />
                <p v-if="fieldErrors.scheduled_for" class="mt-1 text-xs font-medium text-rose-700">
                  {{ fieldErrors.scheduled_for }}
                </p>
              </div>
            </div>
          </section>

          <section class="rounded-3xl border border-linen-200 bg-white p-5 sm:p-6">
            <h2 class="font-display text-xl font-bold text-cacao-900">3. Forma de pagamento</h2>

            <div
              class="mt-4 grid gap-2.5 sm:grid-cols-2"
              role="radiogroup"
              aria-label="Forma de pagamento"
            >
              <button
                v-for="method in availablePaymentMethods"
                :key="method"
                type="button"
                role="radio"
                :aria-checked="form.payment_method === method"
                class="flex min-h-12 items-center justify-between rounded-2xl border px-4 py-3 text-left text-sm font-semibold transition"
                :class="
                  form.payment_method === method
                    ? 'border-caramel-600 bg-caramel-50 text-caramel-800 ring-2 ring-caramel-600/20'
                    : 'border-linen-200 bg-white text-cacao-800 hover:bg-linen-50'
                "
                :data-testid="`payment-method-${method}`"
                @click="form.payment_method = method"
              >
                <span>{{ paymentMethodLabel(method) }}</span>
              </button>
            </div>
            <p v-if="fieldErrors.payment_method" class="mt-2 text-xs font-medium text-rose-700">
              {{ fieldErrors.payment_method }}
            </p>

            <div
              v-if="form.payment_method === 'dinheiro_entrega'"
              class="mt-4 rounded-2xl border border-linen-200 bg-linen-50 p-4"
            >
              <CurrencyCentsInput
                id="change-for-cents"
                v-model="form.change_for_cents"
                label="Troco para quanto? (opcional)"
                placeholder="Deixe vazio se não precisar de troco"
                :error="fieldErrors.change_for_cents"
                data-testid="change-for-input"
              />
              <p
                v-if="estimatedChangeCents !== null"
                class="mt-2 text-xs font-semibold text-pistachio-800"
              >
                Troco estimado para levar:
                <span class="tabular-nums">{{ formatBRL(estimatedChangeCents) }}</span>
              </p>
            </div>

            <div class="mt-4">
              <label for="order-notes" class="block text-sm font-semibold text-cacao-900">
                Observações gerais do pedido (opcional)
              </label>
              <textarea
                id="order-notes"
                v-model="form.notes"
                rows="2"
                maxlength="400"
                placeholder="Ex.: Interfone 42, entregar na portaria..."
                class="mt-1.5 w-full rounded-2xl border border-linen-300 bg-white px-3.5 py-2.5 text-sm text-cacao-900 placeholder:text-cacao-600 focus:border-caramel-600 focus:outline-none"
                data-testid="order-notes-input"
              />
            </div>
          </section>
        </div>

        <aside class="lg:col-span-5">
          <div
            class="sticky top-24 rounded-3xl border border-linen-200 bg-white p-5 shadow-xs sm:p-6"
          >
            <h2 class="font-display text-xl font-bold text-cacao-900">Resumo do pedido</h2>

            <ul class="mt-4 divide-y divide-linen-200">
              <li
                v-for="item in cart.items"
                :key="`${item.productVariantId}::${item.notes}`"
                class="flex items-start justify-between gap-3 py-3 text-sm"
              >
                <div class="min-w-0">
                  <p class="font-semibold text-cacao-900">
                    {{ item.quantity }}x {{ item.productName }}
                  </p>
                  <p class="text-xs text-cacao-600">
                    {{ item.variantName }} · {{ serviceTypeLabel(item.serviceType) }}
                  </p>
                  <p v-if="item.notes" class="mt-0.5 text-xs text-cacao-600 italic">
                    Obs.: {{ item.notes }}
                  </p>
                </div>
                <span class="shrink-0 tabular-nums font-semibold text-cacao-900">
                  {{ formatBRL(item.unitPriceCents * item.quantity) }}
                </span>
              </li>
            </ul>

            <dl class="mt-4 space-y-2 border-t border-linen-200 pt-4 text-sm">
              <div class="flex items-center justify-between text-cacao-700">
                <dt>Subtotal</dt>
                <dd class="tabular-nums font-medium text-cacao-900">
                  {{ formatBRL(cart.subtotalCents) }}
                </dd>
              </div>
              <div class="flex items-center justify-between text-cacao-700">
                <dt>Entrega</dt>
                <dd class="tabular-nums font-medium text-cacao-900">
                  <template v-if="form.type === 'retirada'">Grátis (Retirada)</template>
                  <template v-else-if="deliveryQuote">
                    {{ formatBRL(deliveryQuote.fee_cents) }}
                  </template>
                  <template v-else>A calcular</template>
                </dd>
              </div>
              <div
                class="flex items-center justify-between border-t border-linen-200 pt-3 text-base font-bold text-cacao-900"
              >
                <dt>Total</dt>
                <dd class="tabular-nums text-lg" data-testid="checkout-total">
                  {{ formatBRL(totalCents) }}
                </dd>
              </div>
            </dl>

            <p
              v-if="submitError"
              role="alert"
              class="mt-4 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-semibold text-rose-800"
              data-testid="checkout-submit-error"
            >
              {{ submitError }}
            </p>

            <button
              type="submit"
              :disabled="submitLoading || reconciling || isClosedAndBlocked"
              class="mt-5 inline-flex min-h-12 w-full items-center justify-center rounded-2xl bg-caramel-600 px-6 py-3.5 text-sm font-semibold text-white shadow-sm transition hover:bg-caramel-700 disabled:cursor-not-allowed disabled:bg-linen-300 disabled:text-cacao-700"
              data-testid="submit-order-button"
            >
              {{ submitLoading ? 'Enviando pedido...' : 'Finalizar pedido' }}
            </button>

            <p class="mt-3 flex items-center justify-center gap-1.5 text-xs text-cacao-600">
              <ShieldCheck class="h-4 w-4 text-pistachio-700" aria-hidden="true" />
              <span>
                Seus dados são usados apenas para este pedido.
                <NuxtLink to="/privacidade" class="underline hover:text-cacao-900">
                  Política de Privacidade
                </NuxtLink>
              </span>
            </p>
          </div>
        </aside>
      </form>
    </div>
  </div>
</template>
