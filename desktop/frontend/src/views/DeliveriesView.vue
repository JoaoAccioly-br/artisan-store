<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Truck,
  UserCheck,
  Navigation,
  CheckCircle2,
  AlertTriangle,
  RefreshCw,
  Banknote,
  MapPin,
  Phone,
  RotateCcw,
} from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import {
  getDesktopBridge,
  type DeliveryResponse,
  type DeliveryStatus,
  type UserResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import {
  deliveryStatusLabel,
  formatBRL,
  formatDateTimeBR,
  paymentMethodLabel,
  paymentStatusLabel,
} from '@/utils/format'

const auth = useAuthStore()
const ui = useUIStore()

const loading = ref(false)
const deliveries = ref<DeliveryResponse[]>([])
const drivers = ref<UserResponse[]>([])
const statusFilter = ref<DeliveryStatus | ''>('')
const driverFilter = ref('')

const assignModalOpen = ref(false)
const assignTarget = ref<DeliveryResponse | null>(null)
const selectedDriverId = ref('')
const assigning = ref(false)

const failModalOpen = ref(false)
const failTarget = ref<DeliveryResponse | null>(null)
const failureReason = ref('')
const failError = ref('')
const updatingId = ref<string | null>(null)

const isDriverOnly = computed(() => auth.role === 'entregador')
const canAssignDriver = computed(() => auth.hasRole('admin', 'atendente'))

const statusOptions = [
  { value: '', label: 'Todos os status' },
  { value: 'pendente', label: 'Pendente' },
  { value: 'atribuida', label: 'Atribuída' },
  { value: 'em_rota', label: 'Em Rota' },
  { value: 'entregue', label: 'Entregue' },
  { value: 'falhou', label: 'Falhou' },
]

const driverFilterOptions = computed(() => [
  { value: '', label: 'Todos os entregadores' },
  ...drivers.value.map((d) => ({ value: d.id, label: d.name })),
])

const assignDriverOptions = computed(() => [
  { value: '', label: 'Selecione um entregador...' },
  ...drivers.value.map((d) => ({
    value: d.id,
    label: `${d.name} (${d.role === 'admin' ? 'Admin' : 'Entregador'})`,
  })),
])

function statusTone(status: DeliveryStatus): 'neutral' | 'amber' | 'sky' | 'emerald' | 'rose' {
  switch (status) {
    case 'pendente':
      return 'amber'
    case 'atribuida':
      return 'sky'
    case 'em_rota':
      return 'sky'
    case 'entregue':
      return 'emerald'
    case 'falhou':
      return 'rose'
    default:
      return 'neutral'
  }
}

function formatAddress(d: DeliveryResponse): string {
  const addr = d.address_snapshot
  const comp = addr.complement ? `, ${addr.complement}` : ''
  return `${addr.street}, ${addr.number}${comp} — ${addr.neighborhood}, ${addr.city}/${addr.state} (CEP ${addr.zip_code})`
}

function changeDueCents(d: DeliveryResponse): number {
  if (d.change_for_cents == null || d.change_for_cents <= d.total_cents) return 0
  return d.change_for_cents - d.total_cents
}

async function loadDrivers(): Promise<void> {
  if (!auth.isAdmin) return
  try {
    const resp = await getDesktopBridge().listUsers(1, 100)
    drivers.value = (resp.data ?? []).filter(
      (u) => u.active && (u.role === 'entregador' || u.role === 'admin'),
    )
  } catch {
    drivers.value = []
  }
}

async function loadDeliveries(): Promise<void> {
  loading.value = true
  try {
    const resp = await getDesktopBridge().listDeliveries({
      page: 1,
      page_size: 100,
      status: statusFilter.value,
      driver_id: !isDriverOnly.value ? driverFilter.value : '',
    })
    deliveries.value = resp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar entregas',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

function openAssignModal(delivery: DeliveryResponse): void {
  assignTarget.value = delivery
  selectedDriverId.value = delivery.driver_id ?? drivers.value[0]?.id ?? ''
  assignModalOpen.value = true
}

async function submitAssignDriver(): Promise<void> {
  if (!assignTarget.value || !selectedDriverId.value) return
  assigning.value = true
  try {
    await getDesktopBridge().assignDeliveryDriver(assignTarget.value.id, {
      driver_id: selectedDriverId.value,
    })
    ui.pushToast({
      type: 'success',
      title: 'Entregador atribuído',
      message: `Pedido #${assignTarget.value.order_number} pronto para saída.`,
    })
    assignModalOpen.value = false
    await loadDeliveries()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao atribuir entregador',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    assigning.value = false
  }
}

async function advanceStatus(
  delivery: DeliveryResponse,
  nextStatus: DeliveryStatus,
): Promise<void> {
  updatingId.value = delivery.id
  try {
    await getDesktopBridge().updateDeliveryStatus(delivery.id, { status: nextStatus })
    ui.pushToast({
      type: 'success',
      title: 'Status atualizado',
      message: `Entrega #${delivery.order_number} marcada como ${deliveryStatusLabel(nextStatus)}.`,
    })
    await loadDeliveries()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao atualizar entrega',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    updatingId.value = null
  }
}

function openFailModal(delivery: DeliveryResponse): void {
  failTarget.value = delivery
  failureReason.value = ''
  failError.value = ''
  failModalOpen.value = true
}

async function submitFailDelivery(): Promise<void> {
  if (!failTarget.value) return
  const reason = failureReason.value.trim()
  if (!reason) {
    failError.value = 'Informe o motivo da falha na entrega.'
    return
  }
  updatingId.value = failTarget.value.id
  try {
    await getDesktopBridge().updateDeliveryStatus(failTarget.value.id, {
      status: 'falhou',
      failure_reason: reason,
    })
    ui.pushToast({
      type: 'warning',
      title: 'Falha registrada',
      message: `Pedido #${failTarget.value.order_number} marcado como falhou.`,
    })
    failModalOpen.value = false
    await loadDeliveries()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao registrar falha',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    updatingId.value = null
  }
}

onMounted(async () => {
  await Promise.all([loadDrivers(), loadDeliveries()])
})
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Gestão de Entregas</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          {{
            isDriverOnly
              ? 'Suas entregas atribuídas e disponíveis para rota.'
              : 'Atribuição de entregadores, acompanhamento de rota e conferência de cobrança.'
          }}
        </p>
      </div>
      <AppButton variant="secondary" :loading="loading" @click="loadDeliveries">
        <RefreshCw class="h-4 w-4" />
        <span>Atualizar</span>
      </AppButton>
    </div>

    <!-- Filtros -->
    <div
      class="grid grid-cols-1 gap-3 rounded-2xl border border-stone-200 bg-white p-4 sm:grid-cols-3 dark:border-stone-800 dark:bg-stone-900"
    >
      <AppSelect
        v-model="statusFilter"
        label="Status da entrega"
        :options="statusOptions"
        @update:model-value="loadDeliveries"
      />
      <AppSelect
        v-if="!isDriverOnly"
        v-model="driverFilter"
        label="Entregador"
        :options="driverFilterOptions"
        @update:model-value="loadDeliveries"
      />
      <div class="flex items-end">
        <AppButton
          variant="ghost"
          size="sm"
          @click="
            () => {
              statusFilter = ''
              driverFilter = ''
              void loadDeliveries()
            }
          "
        >
          Limpar filtros
        </AppButton>
      </div>
    </div>

    <!-- Lista de Entregas -->
    <div
      v-if="loading && deliveries.length === 0"
      class="rounded-2xl border border-stone-200 bg-white p-10 text-center text-sm text-stone-500 dark:border-stone-800 dark:bg-stone-900"
    >
      Carregando entregas...
    </div>

    <div
      v-else-if="deliveries.length === 0"
      class="rounded-2xl border border-dashed border-stone-300 bg-white p-10 text-center text-sm text-stone-500 dark:border-stone-700 dark:bg-stone-900"
    >
      Nenhuma entrega encontrada para os filtros selecionados.
    </div>

    <div v-else class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <article
        v-for="delivery in deliveries"
        :key="delivery.id"
        class="flex flex-col justify-between gap-4 rounded-2xl border border-stone-200 bg-white p-5 shadow-2xs dark:border-stone-800 dark:bg-stone-900"
      >
        <div class="space-y-3">
          <div class="flex items-start justify-between gap-3">
            <div>
              <div class="flex items-center gap-2">
                <span class="text-base font-bold text-stone-900 dark:text-stone-100">
                  Pedido #{{ delivery.order_number }}
                </span>
                <AppBadge :tone="statusTone(delivery.status)">
                  {{ deliveryStatusLabel(delivery.status) }}
                </AppBadge>
              </div>
              <p class="mt-0.5 text-sm font-medium text-stone-800 dark:text-stone-200">
                {{ delivery.customer_name }}
              </p>
              <p class="flex items-center gap-1 text-xs text-stone-500 dark:text-stone-400">
                <Phone class="h-3.5 w-3.5" />
                <span>{{ delivery.customer_phone }}</span>
              </p>
            </div>
            <div class="text-right text-xs text-stone-500 dark:text-stone-400">
              <p class="font-semibold text-stone-900 tabular-nums dark:text-stone-100">
                Total: {{ formatBRL(delivery.total_cents) }}
              </p>
              <p>Taxa: {{ formatBRL(delivery.fee_cents) }}</p>
              <p v-if="delivery.estimated_minutes">~{{ delivery.estimated_minutes }} min</p>
            </div>
          </div>

          <div
            class="flex items-start gap-2 rounded-xl bg-stone-50 p-3 text-xs text-stone-700 dark:bg-stone-950/60 dark:text-stone-300"
          >
            <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-amber-700 dark:text-amber-400" />
            <div>
              <p>{{ formatAddress(delivery) }}</p>
              <p
                v-if="delivery.address_snapshot.reference"
                class="mt-0.5 text-stone-500 dark:text-stone-400"
              >
                Ref: {{ delivery.address_snapshot.reference }}
              </p>
            </div>
          </div>

          <!-- Destaque de Cobrança e Troco -->
          <div
            :class="[
              'flex flex-wrap items-center justify-between gap-2 rounded-xl border px-3.5 py-2.5 text-xs font-semibold',
              delivery.payment_status === 'pago'
                ? 'border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-200'
                : 'border-amber-300 bg-amber-50 text-amber-950 dark:border-amber-800 dark:bg-amber-950/40 dark:text-amber-100',
            ]"
          >
            <div class="flex items-center gap-2">
              <Banknote class="h-4 w-4 shrink-0" />
              <span>
                {{ paymentMethodLabel(delivery.payment_method) }} ({{
                  paymentStatusLabel(delivery.payment_status)
                }})
              </span>
            </div>
            <div class="tabular-nums">
              <span v-if="delivery.payment_status === 'pago'">Pago online — não cobrar</span>
              <span v-else-if="delivery.payment_method === 'dinheiro_entrega'">
                Cobrar {{ formatBRL(delivery.total_cents) }}
                <template v-if="delivery.change_for_cents">
                  · Troco p/ {{ formatBRL(delivery.change_for_cents) }} (Levar
                  {{ formatBRL(changeDueCents(delivery)) }})
                </template>
              </span>
              <span v-else>Cobrar {{ formatBRL(delivery.total_cents) }} na entrega</span>
            </div>
          </div>

          <div
            class="flex flex-wrap items-center justify-between gap-2 text-xs text-stone-500 dark:text-stone-400"
          >
            <span class="flex items-center gap-1.5">
              <Truck class="h-3.5 w-3.5" />
              <span>Entregador: {{ delivery.driver_name || 'Não atribuído' }}</span>
            </span>
            <span v-if="delivery.dispatched_at">
              Saída: {{ formatDateTimeBR(delivery.dispatched_at) }}
            </span>
            <span v-else-if="delivery.delivered_at">
              Entregue: {{ formatDateTimeBR(delivery.delivered_at) }}
            </span>
          </div>

          <div
            v-if="delivery.failure_reason"
            class="rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-900 dark:bg-rose-950/50 dark:text-rose-200"
          >
            <strong>Motivo da falha:</strong> {{ delivery.failure_reason }}
          </div>
        </div>

        <!-- Ações -->
        <div
          class="flex flex-wrap items-center justify-end gap-2 border-t border-stone-100 pt-3 dark:border-stone-800"
        >
          <AppButton
            v-if="
              canAssignDriver &&
              (delivery.status === 'pendente' ||
                delivery.status === 'atribuida' ||
                delivery.status === 'falhou')
            "
            variant="secondary"
            size="sm"
            @click="openAssignModal(delivery)"
          >
            <RotateCcw v-if="delivery.status === 'falhou'" class="h-3.5 w-3.5" />
            <UserCheck v-else class="h-3.5 w-3.5" />
            <span>
              {{
                delivery.status === 'falhou'
                  ? 'Reenviar / Atribuir'
                  : delivery.driver_id
                    ? 'Trocar Entregador'
                    : 'Atribuir Entregador'
              }}
            </span>
          </AppButton>

          <AppButton
            v-if="delivery.status === 'atribuida'"
            size="sm"
            :loading="updatingId === delivery.id"
            @click="advanceStatus(delivery, 'em_rota')"
          >
            <Navigation class="h-3.5 w-3.5" />
            <span>Iniciar Rota</span>
          </AppButton>

          <AppButton
            v-if="delivery.status === 'em_rota'"
            variant="success"
            size="sm"
            :loading="updatingId === delivery.id"
            @click="advanceStatus(delivery, 'entregue')"
          >
            <CheckCircle2 class="h-3.5 w-3.5" />
            <span>Marcar Entregue</span>
          </AppButton>

          <AppButton
            v-if="
              delivery.status === 'pendente' ||
              delivery.status === 'atribuida' ||
              delivery.status === 'em_rota'
            "
            variant="danger"
            size="sm"
            :loading="updatingId === delivery.id"
            @click="openFailModal(delivery)"
          >
            <AlertTriangle class="h-3.5 w-3.5" />
            <span>Falhou</span>
          </AppButton>
        </div>
      </article>
    </div>

    <!-- Modal: Atribuir Entregador -->
    <AppModal
      :open="assignModalOpen"
      :title="`Atribuir Entregador — Pedido #${assignTarget?.order_number ?? ''}`"
      @close="assignModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="submitAssignDriver">
        <AppSelect
          v-if="drivers.length > 0"
          v-model="selectedDriverId"
          label="Entregador responsável"
          :options="assignDriverOptions"
        />
        <AppInput
          v-else
          v-model="selectedDriverId"
          label="ID do entregador (UUID)"
          placeholder="Informe o UUID do entregador"
        />

        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="assignModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :disabled="!selectedDriverId" :loading="assigning">
            Confirmar Atribuição
          </AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal: Registrar Falha -->
    <AppModal
      :open="failModalOpen"
      :title="`Registrar Falha — Pedido #${failTarget?.order_number ?? ''}`"
      @close="failModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="submitFailDelivery">
        <AppInput
          id="failure-reason-input"
          v-model="failureReason"
          label="Motivo da falha"
          placeholder="Ex.: Cliente ausente no endereço"
          :error="failError"
        />
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="failModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" variant="danger" :loading="updatingId === failTarget?.id">
            Confirmar Falha
          </AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
