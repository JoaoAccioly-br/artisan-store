<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { z } from 'zod'
import { Plus, Minus, Trash2, Search, MapPin, ShoppingBag, CheckCircle2 } from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import CurrencyInput from '@/components/ui/CurrencyInput.vue'
import {
  getDesktopBridge,
  type AdminOrderOrigin,
  type CategoryResponse,
  type CustomerResponse,
  type OrderType,
  type PaymentMethod,
  type ProductResponse,
  type ProductVariantResponse,
} from '@/api/bridge'
import { useOrdersStore } from '@/stores/orders'
import { useUIStore } from '@/stores/ui'
import { formatBRL } from '@/utils/format'

interface CartItem {
  product: ProductResponse
  variant: ProductVariantResponse
  quantity: number
  notes: string
}

const router = useRouter()
const ordersStore = useOrdersStore()
const ui = useUIStore()

const loadingCatalog = ref(false)
const submitting = ref(false)
const quotingDelivery = ref(false)

const categories = ref<CategoryResponse[]>([])
const products = ref<ProductResponse[]>([])
const selectedCategoryId = ref<string>('all')
const productSearch = ref('')

const cart = ref<CartItem[]>([])
const origin = ref<AdminOrderOrigin>('balcao')
const orderType = ref<OrderType>('retirada')

const customerSearch = ref('')
const customerResults = ref<CustomerResponse[]>([])
const selectedCustomerId = ref<string | null>(null)
const customerName = ref('Cliente Balcão')
const customerPhone = ref('')
const customerEmail = ref('')

const street = ref('')
const addressNumber = ref('')
const complement = ref('')
const neighborhood = ref('')
const city = ref('São Paulo')
const stateUF = ref('SP')
const zipCode = ref('')
const reference = ref('')
const quoteNote = ref('')

const deliveryFeeCents = ref(0)
const discountCents = ref(0)
const paymentMethod = ref<PaymentMethod>('pagamento_retirada')
const changeForCents = ref(0)
const orderNotes = ref('')
const validationError = ref('')

const originOptions = [
  { value: 'balcao', label: 'Balcão' },
  { value: 'telefone', label: 'Telefone' },
  { value: 'whatsapp', label: 'WhatsApp' },
]

const paymentOptions = computed(() => {
  if (orderType.value === 'retirada') {
    return [
      { value: 'pagamento_retirada', label: 'Pagamento na Retirada' },
      { value: 'pix_online', label: 'Pix Online' },
    ]
  }
  return [
    { value: 'pix_online', label: 'Pix Online' },
    { value: 'cartao_entrega', label: 'Cartão na Entrega' },
    { value: 'dinheiro_entrega', label: 'Dinheiro na Entrega' },
  ]
})

watch(orderType, (next) => {
  if (next === 'retirada') {
    deliveryFeeCents.value = 0
    quoteNote.value = ''
    if (paymentMethod.value === 'cartao_entrega' || paymentMethod.value === 'dinheiro_entrega') {
      paymentMethod.value = 'pagamento_retirada'
    }
  } else if (paymentMethod.value === 'pagamento_retirada') {
    paymentMethod.value = 'pix_online'
  }
})

const supportsChange = computed(
  () => paymentMethod.value === 'dinheiro_entrega' || paymentMethod.value === 'pagamento_retirada',
)

const filteredProducts = computed(() => {
  const q = productSearch.value.trim().toLowerCase()
  return products.value.filter((p) => {
    if (!p.active) return false
    if (selectedCategoryId.value !== 'all' && p.category_id !== selectedCategoryId.value)
      return false
    if (q) {
      const inName = p.name.toLowerCase().includes(q)
      const inVariant = p.variants.some((v) => v.name.toLowerCase().includes(q))
      if (!inName && !inVariant) return false
    }
    return true
  })
})

const subtotalCents = computed(() =>
  cart.value.reduce((sum, item) => sum + item.variant.price_cents * item.quantity, 0),
)

const effectiveDeliveryCents = computed(() =>
  orderType.value === 'entrega' ? deliveryFeeCents.value : 0,
)

const totalCents = computed(() =>
  Math.max(0, subtotalCents.value + effectiveDeliveryCents.value - discountCents.value),
)

const changeDueCents = computed(() => {
  if (!supportsChange.value || changeForCents.value <= totalCents.value) return 0
  return changeForCents.value - totalCents.value
})

async function loadCatalog(): Promise<void> {
  loadingCatalog.value = true
  try {
    const [catResp, prodResp] = await Promise.all([
      getDesktopBridge().listCategories(1, 100, true),
      getDesktopBridge().listProducts(1, 100, '', true),
    ])
    categories.value = catResp.data
    products.value = prodResp.data
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar catálogo',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loadingCatalog.value = false
  }
}

onMounted(loadCatalog)

async function searchCustomers(): Promise<void> {
  const q = customerSearch.value.trim()
  if (q.length < 2) {
    customerResults.value = []
    return
  }
  try {
    const resp = await getDesktopBridge().listCustomers(1, 8, q)
    customerResults.value = resp.data
  } catch {
    customerResults.value = []
  }
}

function selectCustomer(c: CustomerResponse): void {
  selectedCustomerId.value = c.id
  customerName.value = c.name
  customerPhone.value = c.phone
  customerEmail.value = c.email
  customerResults.value = []
  customerSearch.value = ''
}

function isOutOfStock(product: ProductResponse, variant: ProductVariantResponse): boolean {
  return product.service_type === 'pronta_entrega' && variant.available_stock <= 0
}

function addVariantToCart(product: ProductResponse, variant: ProductVariantResponse): void {
  if (isOutOfStock(product, variant)) return
  const existing = cart.value.find((c) => c.variant.id === variant.id)
  if (existing) {
    if (product.service_type === 'pronta_entrega' && existing.quantity >= variant.available_stock) {
      ui.pushToast({
        type: 'warning',
        title: 'Limite de estoque atingido',
        message: `${product.name} (${variant.name}) possui apenas ${variant.available_stock} disponíveis.`,
      })
      return
    }
    existing.quantity += 1
    return
  }
  cart.value.push({ product, variant, quantity: 1, notes: '' })
}

function updateQty(variantId: string, delta: number): void {
  const idx = cart.value.findIndex((c) => c.variant.id === variantId)
  const item = idx !== -1 ? cart.value[idx] : undefined
  if (!item) return
  const next = item.quantity + delta
  if (next <= 0) {
    cart.value.splice(idx, 1)
    return
  }
  if (item.product.service_type === 'pronta_entrega' && next > item.variant.available_stock) {
    return
  }
  item.quantity = next
}

async function handleQuoteDelivery(): Promise<void> {
  quotingDelivery.value = true
  quoteNote.value = ''
  try {
    const quote = await getDesktopBridge().quoteDelivery({
      zip_code: zipCode.value.trim() || undefined,
      neighborhood: neighborhood.value.trim() || undefined,
    })
    deliveryFeeCents.value = quote.fee_cents
    quoteNote.value = `Zona: ${quote.neighborhood} • Tempo estimado: ~${quote.estimated_minutes} min`
  } catch (err) {
    quoteNote.value =
      err instanceof Error ? err.message : 'Endereço fora das zonas de entrega cadastradas.'
  } finally {
    quotingDelivery.value = false
  }
}

const addressSchema = z.object({
  street: z.string().trim().min(2, 'Informe a rua de entrega'),
  number: z.string().trim().min(1, 'Informe o número'),
  neighborhood: z.string().trim().min(2, 'Informe o bairro'),
  city: z.string().trim().min(2, 'Informe a cidade'),
  state: z.string().trim().length(2, 'UF deve ter 2 letras'),
  zip_code: z.string().trim().min(8, 'CEP inválido'),
})

async function handleSubmitOrder(): Promise<void> {
  validationError.value = ''

  if (cart.value.length === 0) {
    validationError.value = 'Adicione ao menos um produto ao pedido.'
    return
  }
  if (customerName.value.trim().length < 2) {
    validationError.value = 'Informe o nome do cliente (mínimo 2 caracteres).'
    return
  }

  let deliveryAddress = undefined
  if (orderType.value === 'entrega') {
    const parsedAddr = addressSchema.safeParse({
      street: street.value,
      number: addressNumber.value,
      neighborhood: neighborhood.value,
      city: city.value,
      state: stateUF.value.toUpperCase(),
      zip_code: zipCode.value,
    })
    if (!parsedAddr.success) {
      validationError.value = parsedAddr.error.issues[0]?.message ?? 'Endereço inválido'
      return
    }
    deliveryAddress = {
      ...parsedAddr.data,
      complement: complement.value.trim() || undefined,
      reference: reference.value.trim() || undefined,
    }
  }

  if (supportsChange.value && changeForCents.value > 0 && changeForCents.value < totalCents.value) {
    validationError.value = 'O valor para troco deve ser maior ou igual ao total do pedido.'
    return
  }

  submitting.value = true
  try {
    const created = await getDesktopBridge().createOrder({
      origin: origin.value,
      type: orderType.value,
      customer_id: selectedCustomerId.value ?? undefined,
      customer_name: customerName.value.trim(),
      customer_phone: customerPhone.value.trim() || undefined,
      customer_email: customerEmail.value.trim() || undefined,
      delivery_address: deliveryAddress,
      payment_method: paymentMethod.value,
      change_for_cents:
        supportsChange.value && changeForCents.value > 0 ? changeForCents.value : undefined,
      delivery_fee_cents: effectiveDeliveryCents.value,
      discount_cents: discountCents.value,
      notes: orderNotes.value.trim() || undefined,
      items: cart.value.map((item) => ({
        product_variant_id: item.variant.id,
        quantity: item.quantity,
        notes: item.notes.trim() || undefined,
      })),
    })

    ordersStore.upsertOrder(created)
    ui.pushToast({
      type: 'success',
      title: `Pedido #${created.order_number} criado!`,
      message: `Total: ${formatBRL(created.total_cents)}`,
    })

    cart.value = []
    discountCents.value = 0
    changeForCents.value = 0
    orderNotes.value = ''
    await router.push('/orders')
  } catch (err) {
    validationError.value = err instanceof Error ? err.message : 'Não foi possível criar o pedido.'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="grid h-full min-h-0 grid-cols-1 gap-5 lg:grid-cols-12">
    <!-- Coluna esquerda: Catálogo rápido -->
    <section class="flex min-h-0 flex-col gap-3 lg:col-span-7">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Novo Pedido (PDV)</h1>
          <p class="text-xs text-stone-500 dark:text-stone-400">
            Selecione os produtos e variantes para montar o pedido
          </p>
        </div>

        <div class="relative w-64">
          <Search
            class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-stone-400"
          />
          <input
            v-model="productSearch"
            type="text"
            placeholder="Buscar produto ou variante..."
            class="h-10 w-full rounded-lg border border-stone-300 bg-white pr-3 pl-9 text-sm text-stone-900 placeholder:text-stone-400 focus:border-amber-600 focus:outline-none dark:border-stone-700 dark:bg-stone-900 dark:text-stone-100"
          />
        </div>
      </div>

      <div class="flex flex-wrap gap-1.5">
        <button
          type="button"
          :class="[
            'rounded-full px-3 py-1 text-xs font-semibold transition-colors cursor-pointer',
            selectedCategoryId === 'all'
              ? 'bg-amber-700 text-white'
              : 'bg-stone-200/80 text-stone-700 hover:bg-stone-300/80 dark:bg-stone-800 dark:text-stone-300',
          ]"
          @click="selectedCategoryId = 'all'"
        >
          Todos
        </button>
        <button
          v-for="cat in categories"
          :key="cat.id"
          type="button"
          :class="[
            'rounded-full px-3 py-1 text-xs font-semibold transition-colors cursor-pointer',
            selectedCategoryId === cat.id
              ? 'bg-amber-700 text-white'
              : 'bg-stone-200/80 text-stone-700 hover:bg-stone-300/80 dark:bg-stone-800 dark:text-stone-300',
          ]"
          @click="selectedCategoryId = cat.id"
        >
          {{ cat.name }}
        </button>
      </div>

      <div class="flex-1 space-y-3 overflow-y-auto pr-1">
        <div v-if="loadingCatalog" class="py-10 text-center text-sm text-stone-500">
          Carregando cardápio...
        </div>

        <div
          v-for="product in filteredProducts"
          :key="product.id"
          class="rounded-2xl border border-stone-200 bg-white p-4 shadow-2xs dark:border-stone-800 dark:bg-stone-900"
        >
          <div class="flex items-center justify-between gap-2">
            <div>
              <h3 class="text-sm font-bold text-stone-900 dark:text-stone-100">
                {{ product.name }}
              </h3>
              <p v-if="product.description" class="text-xs text-stone-500 line-clamp-1">
                {{ product.description }}
              </p>
            </div>
            <AppBadge :tone="product.service_type === 'pronta_entrega' ? 'emerald' : 'amber'">
              {{ product.service_type === 'pronta_entrega' ? 'Pronta entrega' : 'Sob encomenda' }}
            </AppBadge>
          </div>

          <div class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <button
              v-for="variant in product.variants.filter((v) => v.active)"
              :key="variant.id"
              type="button"
              :disabled="isOutOfStock(product, variant)"
              :data-variant-id="variant.id"
              class="flex items-center justify-between rounded-xl border border-stone-200 px-3 py-2.5 text-left transition-colors hover:border-amber-600 hover:bg-amber-50/50 disabled:cursor-not-allowed disabled:opacity-45 dark:border-stone-700 dark:hover:bg-amber-950/30 cursor-pointer"
              @click="addVariantToCart(product, variant)"
            >
              <div class="min-w-0 pr-2">
                <p class="truncate text-sm font-semibold text-stone-900 dark:text-stone-100">
                  {{ variant.name }}
                </p>
                <p class="text-[11px] text-stone-500">
                  <template v-if="product.service_type === 'pronta_entrega'">
                    Disponível: {{ variant.available_stock }} un
                  </template>
                  <template v-else>Produção sob demanda</template>
                </p>
              </div>
              <span
                class="shrink-0 text-sm font-bold tabular-nums text-amber-800 dark:text-amber-400"
              >
                {{ formatBRL(variant.price_cents) }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Coluna direita: Carrinho & Checkout Balcão -->
    <section
      class="flex min-h-0 flex-col rounded-2xl border border-stone-200 bg-white shadow-sm dark:border-stone-800 dark:bg-stone-900 lg:col-span-5"
    >
      <div class="flex-1 space-y-4 overflow-y-auto p-4">
        <div class="grid grid-cols-2 gap-3">
          <AppSelect v-model="origin" label="Origem" :options="originOptions" />
          <div class="flex flex-col gap-1.5">
            <span class="text-xs font-semibold tracking-wide text-stone-700 dark:text-stone-300">
              Tipo de pedido
            </span>
            <div class="grid h-10 grid-cols-2 rounded-lg bg-stone-100 p-1 dark:bg-stone-800">
              <button
                type="button"
                :class="[
                  'rounded-md text-xs font-semibold transition-colors cursor-pointer',
                  orderType === 'retirada'
                    ? 'bg-white text-stone-900 shadow-2xs dark:bg-stone-900 dark:text-stone-100'
                    : 'text-stone-600 dark:text-stone-400',
                ]"
                @click="orderType = 'retirada'"
              >
                Retirada
              </button>
              <button
                type="button"
                :class="[
                  'rounded-md text-xs font-semibold transition-colors cursor-pointer',
                  orderType === 'entrega'
                    ? 'bg-white text-stone-900 shadow-2xs dark:bg-stone-900 dark:text-stone-100'
                    : 'text-stone-600 dark:text-stone-400',
                ]"
                @click="orderType = 'entrega'"
              >
                Entrega
              </button>
            </div>
          </div>
        </div>

        <!-- Carrinho -->
        <div class="space-y-2 rounded-xl border border-stone-200 p-3 dark:border-stone-800">
          <div class="flex items-center justify-between">
            <h2
              class="flex items-center gap-1.5 text-xs font-bold tracking-wide text-stone-600 uppercase"
            >
              <ShoppingBag class="h-3.5 w-3.5" />
              <span>Itens ({{ cart.length }})</span>
            </h2>
          </div>

          <p v-if="cart.length === 0" class="py-4 text-center text-xs text-stone-400">
            Clique nos produtos ao lado para adicionar ao pedido.
          </p>

          <div
            v-for="item in cart"
            :key="item.variant.id"
            class="space-y-1.5 border-t border-stone-100 pt-2 dark:border-stone-800"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate text-sm font-semibold text-stone-900 dark:text-stone-100">
                  {{ item.product.name }} — {{ item.variant.name }}
                </p>
                <p class="text-xs tabular-nums text-stone-500">
                  {{ formatBRL(item.variant.price_cents) }} un
                </p>
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="flex h-7 w-7 items-center justify-center rounded-md border border-stone-300 text-stone-700 hover:bg-stone-100 dark:border-stone-700 dark:text-stone-300 cursor-pointer"
                  aria-label="Diminuir quantidade"
                  @click="updateQty(item.variant.id, -1)"
                >
                  <Minus class="h-3.5 w-3.5" />
                </button>
                <span class="w-6 text-center text-sm font-bold tabular-nums">{{
                  item.quantity
                }}</span>
                <button
                  type="button"
                  class="flex h-7 w-7 items-center justify-center rounded-md border border-stone-300 text-stone-700 hover:bg-stone-100 dark:border-stone-700 dark:text-stone-300 cursor-pointer"
                  aria-label="Aumentar quantidade"
                  @click="updateQty(item.variant.id, 1)"
                >
                  <Plus class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  class="ml-1 rounded p-1 text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
                  aria-label="Remover item"
                  @click="updateQty(item.variant.id, -item.quantity)"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
            <input
              v-model="item.notes"
              type="text"
              placeholder="Observação do item (opcional)"
              class="h-8 w-full rounded-md border border-stone-200 bg-stone-50 px-2.5 text-xs text-stone-800 focus:border-amber-600 focus:outline-none dark:border-stone-700 dark:bg-stone-950 dark:text-stone-200"
            />
          </div>
        </div>

        <!-- Cliente -->
        <div class="space-y-2.5 rounded-xl border border-stone-200 p-3 dark:border-stone-800">
          <div class="flex items-center justify-between">
            <h2 class="text-xs font-bold tracking-wide text-stone-600 uppercase">Cliente</h2>
            <span v-if="selectedCustomerId" class="text-[11px] font-medium text-emerald-700">
              Cliente vinculado
            </span>
          </div>
          <div class="relative">
            <input
              v-model="customerSearch"
              type="text"
              placeholder="Buscar cliente existente (nome ou telefone)..."
              class="h-9 w-full rounded-lg border border-stone-300 bg-white px-3 text-xs text-stone-900 focus:border-amber-600 focus:outline-none dark:border-stone-700 dark:bg-stone-900 dark:text-stone-100"
              @input="searchCustomers"
            />
            <div
              v-if="customerResults.length > 0"
              class="absolute z-20 mt-1 max-h-40 w-full overflow-y-auto rounded-lg border border-stone-200 bg-white shadow-lg dark:border-stone-700 dark:bg-stone-900"
            >
              <button
                v-for="c in customerResults"
                :key="c.id"
                type="button"
                class="flex w-full items-center justify-between px-3 py-2 text-left text-xs hover:bg-amber-50 dark:hover:bg-stone-800 cursor-pointer"
                @click="selectCustomer(c)"
              >
                <span class="font-semibold">{{ c.name }}</span>
                <span class="text-stone-500">{{ c.phone }}</span>
              </button>
            </div>
          </div>
          <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <AppInput v-model="customerName" label="Nome *" placeholder="Cliente Balcão" />
            <AppInput v-model="customerPhone" label="Telefone" placeholder="(11) 99999-8888" />
          </div>
        </div>

        <!-- Endereço e cotação (quando entrega) -->
        <div
          v-if="orderType === 'entrega'"
          class="space-y-2.5 rounded-xl border border-stone-200 p-3 dark:border-stone-800"
        >
          <div class="flex items-center justify-between">
            <h2
              class="flex items-center gap-1.5 text-xs font-bold tracking-wide text-stone-600 uppercase"
            >
              <MapPin class="h-3.5 w-3.5" />
              <span>Endereço de Entrega</span>
            </h2>
            <AppButton
              size="sm"
              variant="secondary"
              :loading="quotingDelivery"
              @click="handleQuoteDelivery"
            >
              Calcular Frete
            </AppButton>
          </div>
          <p v-if="quoteNote" class="text-xs font-medium text-amber-800 dark:text-amber-300">
            {{ quoteNote }}
          </p>
          <div class="grid grid-cols-3 gap-2">
            <div class="col-span-2">
              <AppInput v-model="street" label="Rua *" placeholder="Rua das Flores" />
            </div>
            <AppInput v-model="addressNumber" label="Número *" placeholder="123" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <AppInput v-model="neighborhood" label="Bairro *" placeholder="Centro" />
            <AppInput v-model="zipCode" label="CEP *" placeholder="01001-000" />
          </div>
          <div class="grid grid-cols-3 gap-2">
            <div class="col-span-2">
              <AppInput v-model="city" label="Cidade *" placeholder="São Paulo" />
            </div>
            <AppInput v-model="stateUF" label="UF *" placeholder="SP" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <AppInput v-model="complement" label="Complemento" placeholder="Apto 42" />
            <AppInput v-model="reference" label="Referência" placeholder="Próximo à praça" />
          </div>
        </div>

        <!-- Valores e Pagamento -->
        <div class="space-y-3 rounded-xl border border-stone-200 p-3 dark:border-stone-800">
          <div class="grid grid-cols-2 gap-2">
            <CurrencyInput
              v-if="orderType === 'entrega'"
              id="delivery-fee-input"
              v-model="deliveryFeeCents"
              label="Taxa de entrega"
            />
            <CurrencyInput id="discount-input" v-model="discountCents" label="Desconto" />
          </div>

          <AppSelect v-model="paymentMethod" label="Forma de pagamento" :options="paymentOptions" />

          <div v-if="supportsChange" class="space-y-1">
            <CurrencyInput
              id="change-for-input"
              v-model="changeForCents"
              label="Troco para (opcional)"
            />
            <p
              v-if="changeDueCents > 0"
              class="text-xs font-semibold text-amber-800 dark:text-amber-300"
            >
              Troco a devolver: {{ formatBRL(changeDueCents) }}
            </p>
          </div>

          <AppInput
            v-model="orderNotes"
            label="Observações gerais"
            placeholder="Ex.: Embalar para presente"
          />
        </div>
      </div>

      <!-- Rodapé fixo de totais -->
      <div
        class="border-t border-stone-200 bg-stone-50/90 p-4 dark:border-stone-800 dark:bg-stone-950/60"
      >
        <div
          v-if="validationError"
          role="alert"
          class="mb-3 rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
        >
          {{ validationError }}
        </div>

        <div class="mb-3 space-y-1 text-xs text-stone-600 dark:text-stone-400">
          <div class="flex justify-between">
            <span>Subtotal</span>
            <span class="tabular-nums">{{ formatBRL(subtotalCents) }}</span>
          </div>
          <div v-if="effectiveDeliveryCents > 0" class="flex justify-between">
            <span>Entrega</span>
            <span class="tabular-nums">{{ formatBRL(effectiveDeliveryCents) }}</span>
          </div>
          <div
            v-if="discountCents > 0"
            class="flex justify-between text-emerald-700 dark:text-emerald-400"
          >
            <span>Desconto</span>
            <span class="tabular-nums">-{{ formatBRL(discountCents) }}</span>
          </div>
          <div
            class="flex justify-between pt-1 text-base font-extrabold text-stone-900 dark:text-stone-100"
          >
            <span>Total</span>
            <span class="tabular-nums">{{ formatBRL(totalCents) }}</span>
          </div>
        </div>

        <AppButton class="w-full" size="lg" :loading="submitting" @click="handleSubmitOrder">
          <CheckCircle2 class="h-5 w-5" />
          <span>Finalizar Pedido</span>
        </AppButton>
      </div>
    </section>
  </div>
</template>
