<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Users,
  Plus,
  Pencil,
  MapPin,
  ShieldAlert,
  Trash2,
  Star,
  Search,
  ChevronLeft,
  ChevronRight,
} from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppDrawer from '@/components/ui/AppDrawer.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import OrderStatusBadge from '@/components/ui/OrderStatusBadge.vue'
import {
  getDesktopBridge,
  type CustomerAddressResponse,
  type CustomerDetailResponse,
  type CustomerResponse,
  type OrderResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import { formatBRL, formatDateTimeBR } from '@/utils/format'

const auth = useAuthStore()
const ui = useUIStore()

const loading = ref(false)
const customers = ref<CustomerResponse[]>([])
const searchQuery = ref('')
const page = ref(1)
const totalPages = ref(1)

// Modal Cliente
const customerModalOpen = ref(false)
const editingCustomer = ref<CustomerResponse | null>(null)
const custName = ref('')
const custPhone = ref('')
const custEmail = ref('')
const custNotes = ref('')
const savingCustomer = ref(false)

// Drawer Detalhe Cliente
const drawerOpen = ref(false)
const selectedCustomer = ref<CustomerDetailResponse | null>(null)
const customerOrders = ref<OrderResponse[]>([])
const ordersPage = ref(1)
const ordersTotalPages = ref(1)

// Modal Endereço
const addressModalOpen = ref(false)
const editingAddress = ref<CustomerAddressResponse | null>(null)
const addrStreet = ref('')
const addrNumber = ref('')
const addrComplement = ref('')
const addrNeighborhood = ref('')
const addrCity = ref('São Paulo')
const addrState = ref('SP')
const addrZipCode = ref('')
const addrReference = ref('')
const addrIsDefault = ref(false)
const savingAddress = ref(false)

// Modal LGPD Anonimizar
const anonymizeModalOpen = ref(false)
const anonymizing = ref(false)

const isAdmin = computed(() => auth.isAdmin)

async function loadCustomers(targetPage = page.value): Promise<void> {
  loading.value = true
  try {
    const resp = await getDesktopBridge().listCustomers(targetPage, 20, searchQuery.value.trim())
    customers.value = resp.data ?? []
    page.value = resp.meta?.page ?? targetPage
    totalPages.value = Math.max(1, resp.meta?.total_pages ?? 1)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar clientes',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

async function openCustomerDrawer(customer: CustomerResponse): Promise<void> {
  drawerOpen.value = true
  ordersPage.value = 1
  try {
    const [detail, orders] = await Promise.all([
      getDesktopBridge().getCustomer(customer.id),
      getDesktopBridge().listCustomerOrders(customer.id, 1, 5),
    ])
    selectedCustomer.value = detail
    customerOrders.value = orders.data ?? []
    ordersTotalPages.value = Math.max(1, orders.meta?.total_pages ?? 1)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar detalhes do cliente',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function loadOrdersPage(nextPage: number): Promise<void> {
  if (!selectedCustomer.value) return
  try {
    const resp = await getDesktopBridge().listCustomerOrders(selectedCustomer.value.id, nextPage, 5)
    customerOrders.value = resp.data ?? []
    ordersPage.value = resp.meta?.page ?? nextPage
    ordersTotalPages.value = Math.max(1, resp.meta?.total_pages ?? 1)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar histórico',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function openCustomerModal(customer?: CustomerResponse): void {
  editingCustomer.value = customer ?? null
  custName.value = customer?.name ?? ''
  custPhone.value = customer?.phone ?? ''
  custEmail.value = customer?.email ?? ''
  custNotes.value = customer?.notes ?? ''
  customerModalOpen.value = true
}

async function saveCustomer(): Promise<void> {
  if (!custName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o nome do cliente' })
    return
  }
  savingCustomer.value = true
  try {
    if (editingCustomer.value) {
      await getDesktopBridge().updateCustomer(editingCustomer.value.id, {
        name: custName.value.trim(),
        phone: custPhone.value.trim(),
        email: custEmail.value.trim(),
        notes: custNotes.value.trim(),
      })
      ui.pushToast({ type: 'success', title: 'Cliente atualizado' })
      if (selectedCustomer.value?.id === editingCustomer.value.id) {
        selectedCustomer.value = await getDesktopBridge().getCustomer(editingCustomer.value.id)
      }
    } else {
      await getDesktopBridge().createCustomer({
        name: custName.value.trim(),
        phone: custPhone.value.trim(),
        email: custEmail.value.trim(),
        notes: custNotes.value.trim(),
      })
      ui.pushToast({ type: 'success', title: 'Cliente cadastrado' })
    }
    customerModalOpen.value = false
    await loadCustomers(page.value)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar cliente',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingCustomer.value = false
  }
}

function openAddressModal(addr?: CustomerAddressResponse): void {
  editingAddress.value = addr ?? null
  addrStreet.value = addr?.street ?? ''
  addrNumber.value = addr?.number ?? ''
  addrComplement.value = addr?.complement ?? ''
  addrNeighborhood.value = addr?.neighborhood ?? ''
  addrCity.value = addr?.city ?? 'São Paulo'
  addrState.value = addr?.state ?? 'SP'
  addrZipCode.value = addr?.zip_code ?? ''
  addrReference.value = addr?.reference ?? ''
  addrIsDefault.value = addr?.is_default ?? false
  addressModalOpen.value = true
}

async function saveAddress(): Promise<void> {
  if (!selectedCustomer.value || !addrStreet.value.trim() || !addrNumber.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Preencha rua e número do endereço' })
    return
  }
  savingAddress.value = true
  try {
    const cid = selectedCustomer.value.id
    if (editingAddress.value) {
      await getDesktopBridge().updateCustomerAddress(cid, editingAddress.value.id, {
        street: addrStreet.value.trim(),
        number: addrNumber.value.trim(),
        complement: addrComplement.value.trim(),
        neighborhood: addrNeighborhood.value.trim(),
        city: addrCity.value.trim(),
        state: addrState.value.trim(),
        zip_code: addrZipCode.value.trim(),
        reference: addrReference.value.trim(),
        is_default: addrIsDefault.value,
      })
      ui.pushToast({ type: 'success', title: 'Endereço atualizado' })
    } else {
      await getDesktopBridge().createCustomerAddress(cid, {
        street: addrStreet.value.trim(),
        number: addrNumber.value.trim(),
        complement: addrComplement.value.trim(),
        neighborhood: addrNeighborhood.value.trim(),
        city: addrCity.value.trim(),
        state: addrState.value.trim(),
        zip_code: addrZipCode.value.trim(),
        reference: addrReference.value.trim(),
        is_default: addrIsDefault.value,
      })
      ui.pushToast({ type: 'success', title: 'Endereço cadastrado' })
    }
    addressModalOpen.value = false
    selectedCustomer.value = await getDesktopBridge().getCustomer(cid)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar endereço',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingAddress.value = false
  }
}

async function setDefaultAddress(addr: CustomerAddressResponse): Promise<void> {
  if (!selectedCustomer.value) return
  try {
    await getDesktopBridge().updateCustomerAddress(selectedCustomer.value.id, addr.id, {
      is_default: true,
    })
    selectedCustomer.value = await getDesktopBridge().getCustomer(selectedCustomer.value.id)
    ui.pushToast({ type: 'success', title: 'Endereço padrão atualizado' })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao definir endereço padrão',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function removeAddress(addr: CustomerAddressResponse): Promise<void> {
  if (!selectedCustomer.value) return
  try {
    await getDesktopBridge().deleteCustomerAddress(selectedCustomer.value.id, addr.id)
    selectedCustomer.value = await getDesktopBridge().getCustomer(selectedCustomer.value.id)
    ui.pushToast({ type: 'success', title: 'Endereço removido' })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao remover endereço',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function confirmAnonymize(): Promise<void> {
  if (!selectedCustomer.value) return
  anonymizing.value = true
  try {
    await getDesktopBridge().anonymizeCustomer(selectedCustomer.value.id)
    ui.pushToast({
      type: 'warning',
      title: 'Cliente anonimizado (LGPD)',
      message: 'Dados pessoais removidos mantendo o histórico fiscal.',
    })
    anonymizeModalOpen.value = false
    selectedCustomer.value = await getDesktopBridge().getCustomer(selectedCustomer.value.id)
    await loadCustomers(page.value)
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao anonimizar cliente',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    anonymizing.value = false
  }
}

onMounted(() => {
  void loadCustomers(1)
})
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Clientes & Endereços</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Cadastro de compradores, múltiplos endereços de entrega, histórico e conformidade LGPD.
        </p>
      </div>
      <AppButton @click="openCustomerModal()">
        <Plus class="h-4 w-4" />
        <span>Novo Cliente</span>
      </AppButton>
    </div>

    <form
      class="flex flex-wrap items-end gap-3 rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
      @submit.prevent="loadCustomers(1)"
    >
      <div class="min-w-60 flex-1">
        <AppInput
          v-model="searchQuery"
          label="Buscar cliente"
          placeholder="Nome, telefone ou e-mail..."
        />
      </div>
      <AppButton type="submit" variant="secondary" :loading="loading">
        <Search class="h-4 w-4" />
        <span>Buscar</span>
      </AppButton>
    </form>

    <div
      class="overflow-x-auto rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
    >
      <table class="w-full text-left text-sm">
        <thead
          class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
        >
          <tr>
            <th class="px-4 py-3">Nome</th>
            <th class="px-4 py-3">Telefone</th>
            <th class="px-4 py-3">E-mail</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
          <tr v-if="customers.length === 0">
            <td colspan="5" class="px-4 py-8 text-center text-stone-500">
              Nenhum cliente encontrado.
            </td>
          </tr>
          <tr
            v-for="cust in customers"
            :key="cust.id"
            class="hover:bg-stone-50/70 dark:hover:bg-stone-800/40"
          >
            <td class="px-4 py-3 font-semibold text-stone-900 dark:text-stone-100">
              {{ cust.name }}
            </td>
            <td class="px-4 py-3 tabular-nums text-stone-600 dark:text-stone-300">
              {{ cust.phone || '—' }}
            </td>
            <td class="px-4 py-3 text-xs text-stone-500">{{ cust.email || '—' }}</td>
            <td class="px-4 py-3">
              <AppBadge :tone="cust.anonymized_at ? 'neutral' : 'emerald'">
                {{ cust.anonymized_at ? 'Anonimizado (LGPD)' : 'Ativo' }}
              </AppBadge>
            </td>
            <td class="px-4 py-3 text-right">
              <div class="inline-flex items-center gap-1">
                <AppButton variant="secondary" size="sm" @click="openCustomerDrawer(cust)">
                  <Users class="h-3.5 w-3.5" />
                  <span>Detalhes</span>
                </AppButton>
                <AppButton
                  v-if="!cust.anonymized_at"
                  variant="ghost"
                  size="sm"
                  @click="openCustomerModal(cust)"
                >
                  <Pencil class="h-3.5 w-3.5" />
                </AppButton>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <div
        class="flex items-center justify-between border-t border-stone-200 px-4 py-3 text-xs text-stone-500 dark:border-stone-800"
      >
        <span>Página {{ page }} de {{ totalPages }}</span>
        <div class="flex items-center gap-1.5">
          <AppButton
            variant="ghost"
            size="sm"
            :disabled="page <= 1"
            @click="loadCustomers(page - 1)"
          >
            <ChevronLeft class="h-4 w-4" />
          </AppButton>
          <AppButton
            variant="ghost"
            size="sm"
            :disabled="page >= totalPages"
            @click="loadCustomers(page + 1)"
          >
            <ChevronRight class="h-4 w-4" />
          </AppButton>
        </div>
      </div>
    </div>

    <!-- Drawer Detalhes Cliente -->
    <AppDrawer
      :open="drawerOpen"
      :title="selectedCustomer?.name ?? 'Cliente'"
      :subtitle="selectedCustomer?.phone || selectedCustomer?.email || ''"
      @close="drawerOpen = false"
    >
      <div v-if="selectedCustomer" class="space-y-6">
        <div class="rounded-xl bg-stone-50 p-4 text-xs dark:bg-stone-950/60">
          <p><strong>Telefone:</strong> {{ selectedCustomer.phone || '—' }}</p>
          <p class="mt-1"><strong>E-mail:</strong> {{ selectedCustomer.email || '—' }}</p>
          <p v-if="selectedCustomer.notes" class="mt-1">
            <strong>Observações:</strong> {{ selectedCustomer.notes }}
          </p>
          <div class="mt-3 flex flex-wrap gap-2">
            <AppButton
              v-if="!selectedCustomer.anonymized_at"
              variant="secondary"
              size="sm"
              @click="openCustomerModal(selectedCustomer)"
            >
              <Pencil class="h-3.5 w-3.5" />
              <span>Editar Dados</span>
            </AppButton>
            <AppButton
              v-if="isAdmin && !selectedCustomer.anonymized_at"
              variant="danger"
              size="sm"
              @click="anonymizeModalOpen = true"
            >
              <ShieldAlert class="h-3.5 w-3.5" />
              <span>Anonimizar (LGPD)</span>
            </AppButton>
          </div>
        </div>

        <!-- Endereços -->
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <h3
              class="flex items-center gap-1.5 text-sm font-bold text-stone-900 dark:text-stone-100"
            >
              <MapPin class="h-4 w-4 text-amber-700" />
              <span>Endereços ({{ selectedCustomer.addresses.length }})</span>
            </h3>
            <AppButton v-if="!selectedCustomer.anonymized_at" size="sm" @click="openAddressModal()">
              <Plus class="h-3.5 w-3.5" />
              <span>Adicionar Endereço</span>
            </AppButton>
          </div>

          <p v-if="selectedCustomer.addresses.length === 0" class="text-xs text-stone-500">
            Nenhum endereço cadastrado.
          </p>

          <div
            v-for="addr in selectedCustomer.addresses"
            :key="addr.id"
            class="flex items-start justify-between gap-3 rounded-xl border border-stone-200 p-3 text-xs dark:border-stone-800"
          >
            <div>
              <div class="flex items-center gap-2">
                <p class="font-semibold text-stone-900 dark:text-stone-100">
                  {{ addr.street }}, {{ addr.number }}
                </p>
                <AppBadge v-if="addr.is_default" tone="amber">Padrão</AppBadge>
              </div>
              <p class="text-stone-600 dark:text-stone-300">
                {{ addr.neighborhood }} — {{ addr.city }}/{{ addr.state }} · CEP {{ addr.zip_code }}
              </p>
              <p v-if="addr.reference" class="text-stone-500">Ref: {{ addr.reference }}</p>
            </div>
            <div class="flex items-center gap-1">
              <AppButton
                v-if="!addr.is_default"
                variant="ghost"
                size="sm"
                title="Definir como padrão"
                @click="setDefaultAddress(addr)"
              >
                <Star class="h-3.5 w-3.5 text-amber-600" />
              </AppButton>
              <AppButton variant="ghost" size="sm" @click="openAddressModal(addr)">
                <Pencil class="h-3.5 w-3.5" />
              </AppButton>
              <AppButton variant="ghost" size="sm" @click="removeAddress(addr)">
                <Trash2 class="h-3.5 w-3.5 text-rose-600" />
              </AppButton>
            </div>
          </div>
        </div>

        <!-- Histórico de Pedidos -->
        <div class="space-y-3">
          <h3 class="text-sm font-bold text-stone-900 dark:text-stone-100">Histórico de Pedidos</h3>
          <p v-if="customerOrders.length === 0" class="text-xs text-stone-500">
            Nenhum pedido registrado para este cliente.
          </p>
          <div v-else class="space-y-2">
            <div
              v-for="ord in customerOrders"
              :key="ord.id"
              class="flex items-center justify-between rounded-xl border border-stone-200 p-3 text-xs dark:border-stone-800"
            >
              <div>
                <p class="font-bold text-stone-900 dark:text-stone-100">
                  Pedido #{{ ord.order_number }}
                </p>
                <p class="text-stone-500">{{ formatDateTimeBR(ord.created_at) }}</p>
              </div>
              <div class="flex items-center gap-2">
                <OrderStatusBadge :status="ord.status" />
                <span class="font-bold tabular-nums">{{ formatBRL(ord.total_cents) }}</span>
              </div>
            </div>
            <div
              v-if="ordersTotalPages > 1"
              class="flex items-center justify-between pt-1 text-xs text-stone-500"
            >
              <span>Página {{ ordersPage }} de {{ ordersTotalPages }}</span>
              <div class="flex gap-1">
                <AppButton
                  variant="ghost"
                  size="sm"
                  :disabled="ordersPage <= 1"
                  @click="loadOrdersPage(ordersPage - 1)"
                >
                  Anterior
                </AppButton>
                <AppButton
                  variant="ghost"
                  size="sm"
                  :disabled="ordersPage >= ordersTotalPages"
                  @click="loadOrdersPage(ordersPage + 1)"
                >
                  Próxima
                </AppButton>
              </div>
            </div>
          </div>
        </div>
      </div>
    </AppDrawer>

    <!-- Modal Criar/Editar Cliente -->
    <AppModal
      :open="customerModalOpen"
      :title="editingCustomer ? 'Editar Cliente' : 'Novo Cliente'"
      @close="customerModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveCustomer">
        <AppInput v-model="custName" label="Nome completo" placeholder="Ex.: Ana Paula" />
        <AppInput v-model="custPhone" label="Telefone / WhatsApp" placeholder="11999998888" />
        <AppInput v-model="custEmail" label="E-mail" type="email" />
        <AppInput v-model="custNotes" label="Observações" />
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="customerModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingCustomer">Salvar Cliente</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Endereço -->
    <AppModal
      :open="addressModalOpen"
      :title="editingAddress ? 'Editar Endereço' : 'Novo Endereço'"
      @close="addressModalOpen = false"
    >
      <form class="space-y-3" @submit.prevent="saveAddress">
        <div class="grid grid-cols-3 gap-3">
          <div class="col-span-2">
            <AppInput v-model="addrStreet" label="Logradouro" placeholder="Rua das Flores" />
          </div>
          <AppInput v-model="addrNumber" label="Número" placeholder="123" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <AppInput v-model="addrComplement" label="Complemento" placeholder="Apto 42" />
          <AppInput v-model="addrNeighborhood" label="Bairro" placeholder="Centro" />
          <AppInput v-model="addrCity" label="Cidade" />
          <AppInput v-model="addrState" label="UF" placeholder="SP" />
          <AppInput v-model="addrZipCode" label="CEP" placeholder="01001-000" />
          <AppInput v-model="addrReference" label="Referência" />
        </div>
        <label class="flex items-center gap-2 text-sm text-stone-700 dark:text-stone-300">
          <input v-model="addrIsDefault" type="checkbox" />
          <span>Definir como endereço padrão</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="addressModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingAddress">Salvar Endereço</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Anonimizar LGPD -->
    <AppModal
      :open="anonymizeModalOpen"
      title="Confirmar Anonimização (LGPD)"
      @close="anonymizeModalOpen = false"
    >
      <div class="space-y-4 text-sm text-stone-700 dark:text-stone-300">
        <p>
          Esta ação é <strong>irreversível</strong>: nome, telefone, e-mail e endereços pessoais de
          <strong>{{ selectedCustomer?.name }}</strong> serão substituídos por registros anônimos
          conforme a LGPD, preservando apenas os totais fiscais de pedidos.
        </p>
        <div class="flex justify-end gap-2">
          <AppButton variant="ghost" @click="anonymizeModalOpen = false">Cancelar</AppButton>
          <AppButton variant="danger" :loading="anonymizing" @click="confirmAnonymize">
            Confirmar Anonimização
          </AppButton>
        </div>
      </div>
    </AppModal>
  </div>
</template>
