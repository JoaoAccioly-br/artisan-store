<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Store,
  MapPin,
  Printer,
  Users,
  Plus,
  Pencil,
  Trash2,
  Save,
  RefreshCw,
} from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import CurrencyInput from '@/components/ui/CurrencyInput.vue'
import {
  getDesktopBridge,
  type DaySchedule,
  type DeliveryZoneResponse,
  type OpeningHours,
  type PaymentMethod,
  type PrinterConfig,
  type StoreManualStatus,
  type UserResponse,
  type UserRole,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import { formatBRL, userRoleLabel } from '@/utils/format'

type WeekdayKey = keyof OpeningHours

const WEEKDAYS: Array<{ key: WeekdayKey; label: string }> = [
  { key: 'monday', label: 'Segunda-feira' },
  { key: 'tuesday', label: 'Terça-feira' },
  { key: 'wednesday', label: 'Quarta-feira' },
  { key: 'thursday', label: 'Quinta-feira' },
  { key: 'friday', label: 'Sexta-feira' },
  { key: 'saturday', label: 'Sábado' },
  { key: 'sunday', label: 'Domingo' },
]

const PAYMENT_OPTIONS: Array<{ value: PaymentMethod; label: string }> = [
  { value: 'pix_online', label: 'Pix Online' },
  { value: 'cartao_entrega', label: 'Cartão na Entrega' },
  { value: 'dinheiro_entrega', label: 'Dinheiro na Entrega' },
  { value: 'pagamento_retirada', label: 'Pagamento na Retirada' },
]

function emptyHours(): OpeningHours {
  const day = (): DaySchedule => ({ open: '09:00', close: '18:00', closed: false })
  return {
    monday: day(),
    tuesday: day(),
    wednesday: day(),
    thursday: day(),
    friday: day(),
    saturday: day(),
    sunday: { open: '09:00', close: '14:00', closed: true },
  }
}

const auth = useAuthStore()
const ui = useUIStore()

const activeTab = ref<'store' | 'zones' | 'printer' | 'users'>('store')
const loading = ref(false)
const isAdmin = computed(() => auth.isAdmin)

// Loja & Horários
const storeName = ref('')
const storeDesc = ref('')
const storePhone = ref('')
const storeWhatsapp = ref('')
const storeEmail = ref('')
const storeAddress = ref('')
const manualStatus = ref<StoreManualStatus>('auto')
const pixTtlStr = ref('15')
const allowScheduling = ref(true)
const autoHideOutOfStock = ref(false)
const acceptedMethods = ref<PaymentMethod[]>(['pix_online'])
const openingHours = ref<OpeningHours>(emptyHours())
const savingStore = ref(false)

// Zonas de Entrega
const zones = ref<DeliveryZoneResponse[]>([])
const zoneModalOpen = ref(false)
const editingZone = ref<DeliveryZoneResponse | null>(null)
const zoneNeighborhood = ref('')
const zoneCepStart = ref('')
const zoneCepEnd = ref('')
const zoneFeeCents = ref(0)
const zoneEstimatedMin = ref('40')
const zoneActive = ref(true)
const savingZone = ref(false)

// Impressora & Conexão
const printerMode = ref<'html' | 'escpos'>('html')
const printerHost = ref('')
const printerPortStr = ref('9100')
const printerStoreName = ref('')
const apiBaseUrl = ref('http://localhost:8080')
const savingPrinter = ref(false)
const testingPrint = ref(false)

// Usuários (Admin only)
const users = ref<UserResponse[]>([])
const userModalOpen = ref(false)
const editingUser = ref<UserResponse | null>(null)
const userName = ref('')
const userEmail = ref('')
const userRole = ref<UserRole>('atendente')
const userPassword = ref('')
const userActive = ref(true)
const savingUser = ref(false)

function togglePaymentMethod(method: PaymentMethod): void {
  if (!isAdmin.value) return
  if (acceptedMethods.value.includes(method)) {
    acceptedMethods.value = acceptedMethods.value.filter((m) => m !== method)
  } else {
    acceptedMethods.value = [...acceptedMethods.value, method]
  }
}

async function loadAll(): Promise<void> {
  loading.value = true
  try {
    const [settings, zonesResp, printerCfg, currentUrl] = await Promise.all([
      getDesktopBridge().getStoreSettings(),
      getDesktopBridge().listDeliveryZones(1, 100, null),
      getDesktopBridge().getPrinterConfig(),
      getDesktopBridge().getAPIBaseURL(),
    ])

    applyStoreSettings(settings)

    zones.value = zonesResp.data ?? []

    printerMode.value = printerCfg.mode
    printerHost.value = printerCfg.host
    printerPortStr.value = String(printerCfg.port || 9100)
    printerStoreName.value = printerCfg.store_name
    apiBaseUrl.value = currentUrl

    if (isAdmin.value) {
      const usersResp = await getDesktopBridge().listUsers(1, 100)
      users.value = usersResp.data ?? []
    }
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar configurações',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

function applyStoreSettings(settings: {
  store_name: string
  description: string
  phone: string
  whatsapp: string
  email: string
  address_line: string
  manual_status: StoreManualStatus
  pix_reservation_ttl_minutes: number
  allow_scheduling: boolean
  auto_hide_out_of_stock: boolean
  accepted_payment_methods?: PaymentMethod[]
  opening_hours?: OpeningHours
}): void {
  storeName.value = settings.store_name
  storeDesc.value = settings.description
  storePhone.value = settings.phone
  storeWhatsapp.value = settings.whatsapp
  storeEmail.value = settings.email
  storeAddress.value = settings.address_line
  manualStatus.value = settings.manual_status
  pixTtlStr.value = String(settings.pix_reservation_ttl_minutes)
  allowScheduling.value = settings.allow_scheduling
  autoHideOutOfStock.value = settings.auto_hide_out_of_stock
  acceptedMethods.value = [...(settings.accepted_payment_methods ?? [])]
  openingHours.value = structuredClone({
    ...emptyHours(),
    ...(settings.opening_hours ?? {}),
  })
}

async function saveStoreSettings(): Promise<void> {
  if (!isAdmin.value) return
  savingStore.value = true
  try {
    const updated = await getDesktopBridge().updateStoreSettings({
      store_name: storeName.value.trim(),
      description: storeDesc.value.trim(),
      phone: storePhone.value.trim(),
      whatsapp: storeWhatsapp.value.trim(),
      email: storeEmail.value.trim(),
      address_line: storeAddress.value.trim(),
      manual_status: manualStatus.value,
      pix_reservation_ttl_minutes: Number.parseInt(pixTtlStr.value, 10) || 15,
      allow_scheduling: allowScheduling.value,
      auto_hide_out_of_stock: autoHideOutOfStock.value,
      accepted_payment_methods: acceptedMethods.value,
      opening_hours: openingHours.value,
    })
    if (updated) {
      applyStoreSettings(updated)
    }
    ui.pushToast({ type: 'success', title: 'Configurações da loja salvas' })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar loja',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingStore.value = false
  }
}

function openZoneModal(zone?: DeliveryZoneResponse): void {
  editingZone.value = zone ?? null
  zoneNeighborhood.value = zone?.neighborhood ?? ''
  zoneCepStart.value = zone?.cep_start ?? ''
  zoneCepEnd.value = zone?.cep_end ?? ''
  zoneFeeCents.value = zone?.fee_cents ?? 0
  zoneEstimatedMin.value = String(zone?.estimated_minutes ?? 40)
  zoneActive.value = zone?.active ?? true
  zoneModalOpen.value = true
}

async function saveZone(): Promise<void> {
  if (!zoneNeighborhood.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o bairro da zona de entrega' })
    return
  }
  savingZone.value = true
  try {
    const est = Number.parseInt(zoneEstimatedMin.value, 10) || 30
    if (editingZone.value) {
      await getDesktopBridge().updateDeliveryZone(editingZone.value.id, {
        neighborhood: zoneNeighborhood.value.trim(),
        cep_start: zoneCepStart.value.trim(),
        cep_end: zoneCepEnd.value.trim(),
        fee_cents: zoneFeeCents.value,
        estimated_minutes: est,
        active: zoneActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Zona atualizada' })
    } else {
      await getDesktopBridge().createDeliveryZone({
        neighborhood: zoneNeighborhood.value.trim(),
        cep_start: zoneCepStart.value.trim(),
        cep_end: zoneCepEnd.value.trim(),
        fee_cents: zoneFeeCents.value,
        estimated_minutes: est,
        active: zoneActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Zona criada' })
    }
    zoneModalOpen.value = false
    const resp = await getDesktopBridge().listDeliveryZones(1, 100, null)
    zones.value = resp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar zona',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingZone.value = false
  }
}

async function removeZone(zone: DeliveryZoneResponse): Promise<void> {
  try {
    await getDesktopBridge().deleteDeliveryZone(zone.id)
    ui.pushToast({ type: 'success', title: 'Zona removida' })
    const resp = await getDesktopBridge().listDeliveryZones(1, 100, null)
    zones.value = resp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover a zona',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function savePrinterAndConnection(): Promise<void> {
  savingPrinter.value = true
  try {
    const cfg: PrinterConfig = {
      mode: printerMode.value,
      host: printerHost.value.trim(),
      port: Number.parseInt(printerPortStr.value, 10) || 9100,
      paper_width: 80,
      store_name: printerStoreName.value.trim(),
    }
    await getDesktopBridge().savePrinterConfig(cfg)
    if (apiBaseUrl.value.trim()) {
      await auth.updateAPIBaseURL(apiBaseUrl.value)
    }
    ui.pushToast({ type: 'success', title: 'Configurações locais salvas' })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar configurações locais',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingPrinter.value = false
  }
}

async function handleTestPrint(): Promise<void> {
  testingPrint.value = true
  try {
    await getDesktopBridge().testPrintESCPOS()
    ui.pushToast({ type: 'success', title: 'Teste enviado para a impressora térmica' })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha no teste de impressão',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    testingPrint.value = false
  }
}

function openUserModal(u?: UserResponse): void {
  editingUser.value = u ?? null
  userName.value = u?.name ?? ''
  userEmail.value = u?.email ?? ''
  userRole.value = u?.role ?? 'atendente'
  userPassword.value = ''
  userActive.value = u?.active ?? true
  userModalOpen.value = true
}

async function saveUser(): Promise<void> {
  if (!userName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o nome do funcionário' })
    return
  }
  savingUser.value = true
  try {
    if (editingUser.value) {
      await getDesktopBridge().updateUser(editingUser.value.id, {
        name: userName.value.trim(),
        role: userRole.value,
        active: userActive.value,
        password: userPassword.value.trim() || undefined,
      })
      ui.pushToast({ type: 'success', title: 'Usuário atualizado' })
    } else {
      await getDesktopBridge().createUser({
        name: userName.value.trim(),
        email: userEmail.value.trim(),
        role: userRole.value,
        password: userPassword.value,
      })
      ui.pushToast({ type: 'success', title: 'Usuário cadastrado' })
    }
    userModalOpen.value = false
    const usersResp = await getDesktopBridge().listUsers(1, 100)
    users.value = usersResp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar usuário',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingUser.value = false
  }
}

onMounted(loadAll)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Configurações</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Dados da loja, horários, taxas de entrega, impressora 80mm e equipe.
        </p>
      </div>
      <AppButton variant="secondary" :loading="loading" @click="loadAll">
        <RefreshCw class="h-4 w-4" />
        <span>Recarregar</span>
      </AppButton>
    </div>

    <!-- Abas -->
    <div class="flex flex-wrap gap-2 border-b border-stone-200 dark:border-stone-800">
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'store'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'store'"
      >
        <Store class="h-4 w-4" />
        <span>Loja & Horários</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'zones'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'zones'"
      >
        <MapPin class="h-4 w-4" />
        <span>Zonas de Entrega</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'printer'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'printer'"
      >
        <Printer class="h-4 w-4" />
        <span>Impressora & Conexão</span>
      </button>
      <button
        v-if="isAdmin"
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'users'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'users'"
      >
        <Users class="h-4 w-4" />
        <span>Usuários</span>
      </button>
    </div>

    <!-- ABA LOJA & HORÁRIOS -->
    <form
      v-if="activeTab === 'store'"
      class="space-y-5 rounded-2xl border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900"
      @submit.prevent="saveStoreSettings"
    >
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <AppInput v-model="storeName" label="Nome da loja" :disabled="!isAdmin" />
        <AppInput v-model="storePhone" label="Telefone" :disabled="!isAdmin" />
        <AppInput v-model="storeWhatsapp" label="WhatsApp" :disabled="!isAdmin" />
        <AppInput v-model="storeEmail" label="E-mail" :disabled="!isAdmin" />
        <div class="sm:col-span-2">
          <AppInput v-model="storeAddress" label="Endereço da loja" :disabled="!isAdmin" />
        </div>
        <div class="sm:col-span-2">
          <AppInput v-model="storeDesc" label="Descrição pública" :disabled="!isAdmin" />
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <AppSelect
          v-model="manualStatus"
          label="Status manual da loja"
          :disabled="!isAdmin"
          :options="[
            { value: 'auto', label: 'Automático (pelos horários)' },
            { value: 'open', label: 'Sempre Aberto' },
            { value: 'closed', label: 'Fechado Temporariamente' },
          ]"
        />
        <AppInput
          v-model="pixTtlStr"
          label="TTL reserva Pix (minutos)"
          type="number"
          :disabled="!isAdmin"
        />
        <div class="flex flex-col justify-center gap-2 pt-3 text-sm">
          <label class="flex items-center gap-2">
            <input v-model="allowScheduling" type="checkbox" :disabled="!isAdmin" />
            <span>Permitir pedidos agendados</span>
          </label>
          <label class="flex items-center gap-2">
            <input v-model="autoHideOutOfStock" type="checkbox" :disabled="!isAdmin" />
            <span>Ocultar esgotados na loja online</span>
          </label>
        </div>
      </div>

      <div class="space-y-2">
        <p class="text-xs font-bold uppercase tracking-wide text-stone-500">
          Formas de Pagamento Aceitas
        </p>
        <div class="flex flex-wrap gap-4 text-sm">
          <label v-for="opt in PAYMENT_OPTIONS" :key="opt.value" class="flex items-center gap-2">
            <input
              type="checkbox"
              :checked="acceptedMethods.includes(opt.value)"
              :disabled="!isAdmin"
              @change="togglePaymentMethod(opt.value)"
            />
            <span>{{ opt.label }}</span>
          </label>
        </div>
      </div>

      <div class="space-y-2">
        <p class="text-xs font-bold uppercase tracking-wide text-stone-500">
          Horários de Funcionamento Semanais
        </p>
        <div class="grid grid-cols-1 gap-2 md:grid-cols-2">
          <div
            v-for="day in WEEKDAYS"
            :key="day.key"
            class="flex items-center justify-between gap-2 rounded-xl border border-stone-200 px-3 py-2 text-xs dark:border-stone-800"
          >
            <span class="w-28 font-semibold">{{ day.label }}</span>
            <input
              v-model="openingHours[day.key].open"
              type="time"
              :disabled="!isAdmin || openingHours[day.key].closed"
              class="rounded border border-stone-300 px-2 py-1 dark:border-stone-700 dark:bg-stone-950"
            />
            <span>às</span>
            <input
              v-model="openingHours[day.key].close"
              type="time"
              :disabled="!isAdmin || openingHours[day.key].closed"
              class="rounded border border-stone-300 px-2 py-1 dark:border-stone-700 dark:bg-stone-950"
            />
            <label class="flex items-center gap-1">
              <input v-model="openingHours[day.key].closed" type="checkbox" :disabled="!isAdmin" />
              <span>Fechado</span>
            </label>
          </div>
        </div>
      </div>

      <div v-if="isAdmin" class="flex justify-end">
        <AppButton type="submit" :loading="savingStore">
          <Save class="h-4 w-4" />
          <span>Salvar Configurações da Loja</span>
        </AppButton>
      </div>
    </form>

    <!-- ABA ZONAS DE ENTREGA -->
    <div v-else-if="activeTab === 'zones'" class="space-y-4">
      <div class="flex justify-end">
        <AppButton v-if="isAdmin" @click="openZoneModal()">
          <Plus class="h-4 w-4" />
          <span>Nova Zona de Entrega</span>
        </AppButton>
      </div>

      <div
        class="overflow-x-auto rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
      >
        <table class="w-full text-left text-sm">
          <thead
            class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
          >
            <tr>
              <th class="px-4 py-3">Bairro</th>
              <th class="px-4 py-3">Faixa CEP</th>
              <th class="px-4 py-3">Taxa</th>
              <th class="px-4 py-3">Tempo Estimado</th>
              <th class="px-4 py-3">Status</th>
              <th v-if="isAdmin" class="px-4 py-3 text-right">Ações</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="zones.length === 0">
              <td :colspan="isAdmin ? 6 : 5" class="px-4 py-8 text-center text-stone-500">
                Nenhuma zona de entrega cadastrada.
              </td>
            </tr>
            <tr v-for="z in zones" :key="z.id">
              <td class="px-4 py-3 font-semibold">{{ z.neighborhood }}</td>
              <td class="px-4 py-3 font-mono text-xs text-stone-500">
                {{ z.cep_start || '—' }} a {{ z.cep_end || '—' }}
              </td>
              <td class="px-4 py-3 font-semibold tabular-nums">{{ formatBRL(z.fee_cents) }}</td>
              <td class="px-4 py-3 tabular-nums">{{ z.estimated_minutes }} min</td>
              <td class="px-4 py-3">
                <AppBadge :tone="z.active ? 'emerald' : 'neutral'">
                  {{ z.active ? 'Ativa' : 'Inativa' }}
                </AppBadge>
              </td>
              <td v-if="isAdmin" class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1">
                  <AppButton variant="ghost" size="sm" @click="openZoneModal(z)">
                    <Pencil class="h-3.5 w-3.5" />
                  </AppButton>
                  <AppButton variant="ghost" size="sm" @click="removeZone(z)">
                    <Trash2 class="h-3.5 w-3.5 text-rose-600" />
                  </AppButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ABA IMPRESSORA & CONEXÃO -->
    <form
      v-else-if="activeTab === 'printer'"
      class="space-y-5 rounded-2xl border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900"
      @submit.prevent="savePrinterAndConnection"
    >
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <AppSelect
          v-model="printerMode"
          label="Modo de impressão 80mm"
          :options="[
            { value: 'html', label: 'HTML / PDF (Diálogo do Sistema)' },
            { value: 'escpos', label: 'ESC/POS Direto (TCP Rede)' },
          ]"
        />
        <AppInput
          v-model="printerStoreName"
          label="Nome exibido no cabeçalho da comanda"
          placeholder="Artisan Store"
        />
        <AppInput
          v-model="printerHost"
          label="IP / Host da impressora TCP"
          placeholder="192.168.0.50"
        />
        <AppInput v-model="printerPortStr" label="Porta TCP" type="number" placeholder="9100" />
        <div class="sm:col-span-2">
          <AppInput
            v-model="apiBaseUrl"
            label="URL base da API central"
            placeholder="http://localhost:8080"
          />
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3">
        <AppButton variant="secondary" :loading="testingPrint" @click="handleTestPrint">
          <Printer class="h-4 w-4" />
          <span>Testar Impressão</span>
        </AppButton>

        <AppButton type="submit" :loading="savingPrinter">
          <Save class="h-4 w-4" />
          <span>Salvar Impressora & Conexão</span>
        </AppButton>
      </div>
    </form>

    <!-- ABA USUÁRIOS (ADMIN) -->
    <div v-else-if="activeTab === 'users' && isAdmin" class="space-y-4">
      <div class="flex justify-end">
        <AppButton @click="openUserModal()">
          <Plus class="h-4 w-4" />
          <span>Novo Usuário</span>
        </AppButton>
      </div>

      <div
        class="overflow-x-auto rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
      >
        <table class="w-full text-left text-sm">
          <thead
            class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
          >
            <tr>
              <th class="px-4 py-3">Nome</th>
              <th class="px-4 py-3">E-mail</th>
              <th class="px-4 py-3">Papel</th>
              <th class="px-4 py-3">Status</th>
              <th class="px-4 py-3 text-right">Ações</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-for="u in users" :key="u.id">
              <td class="px-4 py-3 font-semibold">{{ u.name }}</td>
              <td class="px-4 py-3 text-xs text-stone-500">{{ u.email }}</td>
              <td class="px-4 py-3">
                <AppBadge tone="sky">{{ userRoleLabel(u.role) }}</AppBadge>
              </td>
              <td class="px-4 py-3">
                <AppBadge :tone="u.active ? 'emerald' : 'neutral'">
                  {{ u.active ? 'Ativo' : 'Inativo' }}
                </AppBadge>
              </td>
              <td class="px-4 py-3 text-right">
                <AppButton variant="ghost" size="sm" @click="openUserModal(u)">
                  <Pencil class="h-3.5 w-3.5" />
                </AppButton>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Zona -->
    <AppModal
      :open="zoneModalOpen"
      :title="editingZone ? 'Editar Zona de Entrega' : 'Nova Zona de Entrega'"
      @close="zoneModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveZone">
        <AppInput v-model="zoneNeighborhood" label="Bairro" placeholder="Centro" />
        <div class="grid grid-cols-2 gap-3">
          <AppInput v-model="zoneCepStart" label="CEP inicial" placeholder="01000-000" />
          <AppInput v-model="zoneCepEnd" label="CEP final" placeholder="01999-999" />
          <CurrencyInput v-model="zoneFeeCents" label="Taxa de entrega" />
          <AppInput v-model="zoneEstimatedMin" label="Tempo estimado (min)" type="number" />
        </div>
        <label class="flex items-center gap-2 text-sm">
          <input v-model="zoneActive" type="checkbox" />
          <span>Zona ativa</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="zoneModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingZone">Salvar Zona</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Usuário -->
    <AppModal
      :open="userModalOpen"
      :title="editingUser ? 'Editar Usuário' : 'Novo Usuário'"
      @close="userModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveUser">
        <AppInput v-model="userName" label="Nome" placeholder="Carlos Atendente" />
        <AppInput
          v-if="!editingUser"
          v-model="userEmail"
          label="E-mail"
          type="email"
          placeholder="carlos@doceria.com"
        />
        <AppSelect
          v-model="userRole"
          label="Papel"
          :options="[
            { value: 'admin', label: 'Administrador' },
            { value: 'atendente', label: 'Atendente' },
            { value: 'cozinha', label: 'Cozinha' },
            { value: 'entregador', label: 'Entregador' },
          ]"
        />
        <AppInput
          v-model="userPassword"
          :label="editingUser ? 'Nova senha (opcional)' : 'Senha inicial'"
          type="password"
          placeholder="Mínimo 8 caracteres"
        />
        <label v-if="editingUser" class="flex items-center gap-2 text-sm">
          <input v-model="userActive" type="checkbox" />
          <span>Usuário ativo</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="userModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingUser">Salvar Usuário</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
