<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  AlertTriangle,
  Boxes,
  Factory,
  ArrowLeftRight,
  Truck,
  Plus,
  Pencil,
  Trash2,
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
  type AdjustmentDirection,
  type ManualStockMovementType,
  type MaterialInputUnit,
  type MaterialResponse,
  type ProductionBatchResponse,
  type ProductResponse,
  type RecipeResponse,
  type StockAlertsResponse,
  type StockMovementResponse,
  type StockTargetType,
  type SupplierResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useRealtimeStore } from '@/stores/realtime'
import { useUIStore } from '@/stores/ui'
import {
  formatBRL,
  formatDateTimeBR,
  formatMilliInput,
  formatMilliQuantity,
  parseDecimalToMilli,
  stockMovementTypeLabel,
} from '@/utils/format'

const auth = useAuthStore()
const realtime = useRealtimeStore()
const ui = useUIStore()

const activeTab = ref<'materials' | 'suppliers' | 'movements' | 'production'>('materials')
const loading = ref(false)

const alerts = ref<StockAlertsResponse>({ materials: [], variants: [] })
const materials = ref<MaterialResponse[]>([])
const suppliers = ref<SupplierResponse[]>([])
const movements = ref<StockMovementResponse[]>([])
const batches = ref<ProductionBatchResponse[]>([])
const readyProducts = ref<ProductResponse[]>([])

const matSearch = ref('')
const matLowStockOnly = ref(false)
const movTypeFilter = ref('')

// Material Modal
const materialModalOpen = ref(false)
const editingMaterial = ref<MaterialResponse | null>(null)
const matName = ref('')
const matSupplierId = ref('')
const matUnit = ref<MaterialInputUnit>('kg')
const matMinStockStr = ref('0')
const matInitialStockStr = ref('0')
const matInitialCostCents = ref(0)
const matActive = ref(true)
const savingMaterial = ref(false)

// Fornecedor Modal
const supplierModalOpen = ref(false)
const editingSupplier = ref<SupplierResponse | null>(null)
const supName = ref('')
const supContact = ref('')
const supPhone = ref('')
const supEmail = ref('')
const supNotes = ref('')
const supActive = ref(true)
const savingSupplier = ref(false)

// Movimentação Modal
const movementModalOpen = ref(false)
const movTargetType = ref<StockTargetType>('material')
const movTargetId = ref('')
const movType = ref<ManualStockMovementType>('entrada_compra')
const movDirection = ref<AdjustmentDirection>('in')
const movQuantityStr = ref('1')
const movUnit = ref<MaterialInputUnit>('kg')
const movTotalCostCents = ref(0)
const movReason = ref('')
const savingMovement = ref(false)

// Lotes de Produção
const batchVariantId = ref('')
const batchQuantityStr = ref('1')
const batchNotes = ref('')
const batchRecipe = ref<RecipeResponse | null>(null)
const batchRecipeLoading = ref(false)
const creatingBatch = ref(false)

const isAdmin = computed(() => auth.isAdmin)

const totalAlertsCount = computed(
  () => (alerts.value.materials?.length ?? 0) + (alerts.value.variants?.length ?? 0),
)

const filteredMaterials = computed(() => {
  const q = matSearch.value.trim().toLowerCase()
  return materials.value.filter((m) => {
    if (matLowStockOnly.value && !m.low_stock) return false
    if (q && !m.name.toLowerCase().includes(q)) return false
    return true
  })
})

const filteredMovements = computed(() => {
  if (!movTypeFilter.value) return movements.value
  return movements.value.filter((m) => m.movement_type === movTypeFilter.value)
})

const supplierOptions = computed(() => [
  { value: '', label: 'Sem fornecedor padrão' },
  ...suppliers.value.map((s) => ({ value: s.id, label: s.name })),
])

const readyVariants = computed(() =>
  readyProducts.value
    .filter((p) => p.service_type === 'pronta_entrega')
    .flatMap((p) =>
      p.variants.map((v) => ({
        id: v.id,
        label: `${p.name} — ${v.name} (Est: ${v.current_stock})`,
      })),
    ),
)

const readyVariantOptions = computed(() => [
  { value: '', label: 'Selecione uma variante pronta-entrega...' },
  ...readyVariants.value.map((v) => ({ value: v.id, label: v.label })),
])

const materialUnitOptions = computed(() => {
  if (editingMaterial.value) {
    const base = editingMaterial.value.base_unit
    if (base === 'g')
      return [
        { value: 'g', label: 'Gramas (g)' },
        { value: 'kg', label: 'Quilogramas (kg)' },
      ]
    if (base === 'ml')
      return [
        { value: 'ml', label: 'Mililitros (ml)' },
        { value: 'l', label: 'Litros (L)' },
      ]
    return [{ value: 'un', label: 'Unidade (un)' }]
  }
  return [
    { value: 'kg', label: 'Quilogramas (kg)' },
    { value: 'g', label: 'Gramas (g)' },
    { value: 'l', label: 'Litros (L)' },
    { value: 'ml', label: 'Mililitros (ml)' },
    { value: 'un', label: 'Unidades (un)' },
  ]
})

const movTypeOptions = computed(() => {
  if (!isAdmin.value) {
    return [{ value: 'perda', label: 'Perda / Descarte' }]
  }
  return [
    { value: 'entrada_compra', label: 'Entrada de Compra' },
    { value: 'ajuste', label: 'Ajuste Manual' },
    { value: 'perda', label: 'Perda / Descarte' },
  ]
})

const movTargetOptions = computed(() => {
  if (movTargetType.value === 'material') {
    return materials.value.map((m) => ({ value: m.id, label: `${m.name} (${m.base_unit})` }))
  }
  return readyVariants.value.map((v) => ({ value: v.id, label: v.label }))
})

const selectedMovMaterial = computed(() =>
  movTargetType.value === 'material'
    ? materials.value.find((m) => m.id === movTargetId.value)
    : undefined,
)

const movUnitOptions = computed(() => {
  const base = selectedMovMaterial.value?.base_unit ?? 'g'
  if (base === 'g')
    return [
      { value: 'kg', label: 'kg' },
      { value: 'g', label: 'g' },
    ]
  if (base === 'ml')
    return [
      { value: 'l', label: 'L' },
      { value: 'ml', label: 'ml' },
    ]
  return [{ value: 'un', label: 'un' }]
})

const batchQtyNum = computed(() => Math.max(0, Number.parseInt(batchQuantityStr.value, 10) || 0))

const batchIngredientPreview = computed(() => {
  const rec = batchRecipe.value
  const qty = batchQtyNum.value
  if (!rec || qty <= 0 || rec.yield_units <= 0) return []
  return rec.items.map((item) => {
    const requiredMilli = Math.floor(
      (item.quantity_milli * qty + rec.yield_units - 1) / rec.yield_units,
    )
    const mat = materials.value.find((m) => m.id === item.material_id)
    const availableMilli = mat?.available_stock_milli ?? 0
    return {
      ...item,
      requiredMilli,
      availableMilli,
      sufficient: availableMilli >= requiredMilli,
    }
  })
})

function supplierNameById(id?: string | null): string {
  if (!id) return '—'
  return suppliers.value.find((s) => s.id === id)?.name ?? '—'
}

function formatCostPerDisplayUnit(mat: MaterialResponse): string {
  if (mat.avg_unit_cost_micro_cents <= 0) return 'R$ 0,00'
  if (mat.base_unit === 'g' || mat.base_unit === 'ml') {
    const centsPerMajor = Math.floor((mat.avg_unit_cost_micro_cents + 500) / 1000)
    return `${formatBRL(centsPerMajor)} / ${mat.base_unit === 'g' ? 'kg' : 'L'}`
  }
  return `${formatBRL(mat.avg_unit_cost_cents)} / un`
}

async function loadAll(): Promise<void> {
  loading.value = true
  try {
    const [alertsResp, matsResp, supsResp, movsResp, batchesResp, prodsResp] = await Promise.all([
      getDesktopBridge().listStockAlerts(),
      getDesktopBridge().listMaterials({ page: 1, page_size: 100 }),
      getDesktopBridge().listSuppliers({ page: 1, page_size: 100 }),
      getDesktopBridge().listStockMovements({ page: 1, page_size: 100 }),
      getDesktopBridge().listProductionBatches({ page: 1, page_size: 50 }),
      getDesktopBridge().listProducts(1, 100, '', true),
    ])
    alerts.value = alertsResp
    materials.value = matsResp.data ?? []
    suppliers.value = supsResp.data ?? []
    movements.value = movsResp.data ?? []
    batches.value = batchesResp.data ?? []
    readyProducts.value = prodsResp.data ?? []
    await realtime.loadStockAlerts()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar estoque',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

function openMaterialModal(mat?: MaterialResponse): void {
  editingMaterial.value = mat ?? null
  matName.value = mat?.name ?? ''
  matSupplierId.value = mat?.supplier_id ?? ''
  matUnit.value = mat ? mat.base_unit : 'kg'
  matMinStockStr.value = mat ? formatMilliInput(mat.min_stock_milli) : '0'
  matInitialStockStr.value = '0'
  matInitialCostCents.value = 0
  matActive.value = mat?.active ?? true
  materialModalOpen.value = true
}

async function saveMaterial(): Promise<void> {
  if (!matName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o nome do insumo' })
    return
  }
  savingMaterial.value = true
  try {
    const minStockMilli = parseDecimalToMilli(matMinStockStr.value)
    if (editingMaterial.value) {
      await getDesktopBridge().updateMaterial(editingMaterial.value.id, {
        name: matName.value.trim(),
        supplier_id: matSupplierId.value || null,
        clear_supplier: !matSupplierId.value,
        min_stock_milli: minStockMilli,
        unit: matUnit.value,
        active: matActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Insumo atualizado' })
    } else {
      const initialMilli = parseDecimalToMilli(matInitialStockStr.value)
      await getDesktopBridge().createMaterial({
        name: matName.value.trim(),
        supplier_id: matSupplierId.value || null,
        unit: matUnit.value,
        min_stock_milli: minStockMilli,
        initial_stock_milli: initialMilli,
        initial_total_cost_cents: initialMilli > 0 ? matInitialCostCents.value : 0,
        active: matActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Insumo cadastrado' })
    }
    materialModalOpen.value = false
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar insumo',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingMaterial.value = false
  }
}

async function removeMaterial(mat: MaterialResponse): Promise<void> {
  try {
    await getDesktopBridge().deleteMaterial(mat.id)
    ui.pushToast({ type: 'success', title: 'Insumo removido' })
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover o insumo',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function openSupplierModal(sup?: SupplierResponse): void {
  editingSupplier.value = sup ?? null
  supName.value = sup?.name ?? ''
  supContact.value = sup?.contact_name ?? ''
  supPhone.value = sup?.phone ?? ''
  supEmail.value = sup?.email ?? ''
  supNotes.value = sup?.notes ?? ''
  supActive.value = sup?.active ?? true
  supplierModalOpen.value = true
}

async function saveSupplier(): Promise<void> {
  if (!supName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe a razão social/nome do fornecedor' })
    return
  }
  savingSupplier.value = true
  try {
    if (editingSupplier.value) {
      await getDesktopBridge().updateSupplier(editingSupplier.value.id, {
        name: supName.value.trim(),
        contact_name: supContact.value.trim(),
        phone: supPhone.value.trim(),
        email: supEmail.value.trim(),
        notes: supNotes.value.trim(),
        active: supActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Fornecedor atualizado' })
    } else {
      await getDesktopBridge().createSupplier({
        name: supName.value.trim(),
        contact_name: supContact.value.trim(),
        phone: supPhone.value.trim(),
        email: supEmail.value.trim(),
        notes: supNotes.value.trim(),
        active: supActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Fornecedor cadastrado' })
    }
    supplierModalOpen.value = false
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar fornecedor',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingSupplier.value = false
  }
}

async function removeSupplier(sup: SupplierResponse): Promise<void> {
  try {
    await getDesktopBridge().deleteSupplier(sup.id)
    ui.pushToast({ type: 'success', title: 'Fornecedor removido' })
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover o fornecedor',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function syncMovDefaults(): void {
  if (movTargetType.value === 'material') {
    movTargetId.value = materials.value[0]?.id ?? ''
    const base = materials.value[0]?.base_unit ?? 'g'
    movUnit.value = base === 'g' ? 'kg' : base === 'ml' ? 'l' : 'un'
  } else {
    movTargetId.value = readyVariants.value[0]?.id ?? ''
    if (movType.value === 'entrada_compra') {
      movType.value = isAdmin.value ? 'ajuste' : 'perda'
    }
  }
}

function openMovementModal(): void {
  movTargetType.value = 'material'
  movType.value = isAdmin.value ? 'entrada_compra' : 'perda'
  movDirection.value = 'in'
  movQuantityStr.value = '1'
  movTotalCostCents.value = 0
  movReason.value = ''
  syncMovDefaults()
  movementModalOpen.value = true
}

function handleMovMaterialChange(): void {
  const mat = selectedMovMaterial.value
  if (mat) {
    movUnit.value = mat.base_unit === 'g' ? 'kg' : mat.base_unit === 'ml' ? 'l' : 'un'
  }
}

async function saveMovement(): Promise<void> {
  if (!movTargetId.value) return
  savingMovement.value = true
  try {
    const isMat = movTargetType.value === 'material'
    const qty = isMat
      ? parseDecimalToMilli(movQuantityStr.value)
      : Math.max(0, Number.parseInt(movQuantityStr.value, 10) || 0)

    await getDesktopBridge().createStockMovement({
      target_type: movTargetType.value,
      target_id: movTargetId.value,
      movement_type: movType.value,
      adjustment_direction: movType.value === 'ajuste' ? movDirection.value : undefined,
      quantity: qty,
      unit: isMat ? movUnit.value : undefined,
      total_cost_cents: movType.value === 'entrada_compra' ? movTotalCostCents.value : undefined,
      reason: movReason.value.trim() || undefined,
    })
    ui.pushToast({ type: 'success', title: 'Movimentação registrada' })
    movementModalOpen.value = false
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao registrar movimentação',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingMovement.value = false
  }
}

async function loadBatchRecipe(): Promise<void> {
  if (!batchVariantId.value) {
    batchRecipe.value = null
    return
  }
  batchRecipeLoading.value = true
  try {
    batchRecipe.value = await getDesktopBridge().getRecipe(batchVariantId.value, null)
  } catch {
    batchRecipe.value = null
  } finally {
    batchRecipeLoading.value = false
  }
}

async function submitProductionBatch(): Promise<void> {
  if (!batchVariantId.value || batchQtyNum.value <= 0) {
    ui.pushToast({ type: 'warning', title: 'Selecione a variante e informe uma quantidade > 0' })
    return
  }
  creatingBatch.value = true
  try {
    await getDesktopBridge().createProductionBatch({
      product_variant_id: batchVariantId.value,
      quantity_produced: batchQtyNum.value,
      notes: batchNotes.value.trim() || undefined,
    })
    ui.pushToast({
      type: 'success',
      title: 'Lote de produção registrado',
      message: 'Insumos baixados e estoque do produto atualizado.',
    })
    batchNotes.value = ''
    await loadAll()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao registrar lote de produção',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    creatingBatch.value = false
  }
}

onMounted(loadAll)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">
          Estoque, Insumos & Produção
        </h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Controle de matéria-prima, custo médio ponderado, fornecedores e lotes de produção.
        </p>
      </div>
      <AppButton variant="secondary" :loading="loading" @click="loadAll">
        <RefreshCw class="h-4 w-4" />
        <span>Atualizar</span>
      </AppButton>
    </div>

    <!-- Banner Persistente de Alertas de Estoque Baixo -->
    <div
      v-if="totalAlertsCount > 0"
      class="rounded-2xl border border-rose-300 bg-rose-50 p-4 text-rose-950 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-100"
    >
      <div class="flex items-center gap-2 text-sm font-bold">
        <AlertTriangle class="h-4 w-4 text-rose-600 dark:text-rose-400" />
        <span>{{ totalAlertsCount }} item(ns) com estoque abaixo ou igual ao mínimo</span>
      </div>
      <div class="mt-2 flex flex-wrap gap-2">
        <span
          v-for="m in alerts.materials"
          :key="`mat-${m.target_id}`"
          class="rounded-full border border-rose-300 bg-white px-2.5 py-0.5 text-xs font-medium dark:border-rose-800 dark:bg-stone-900"
        >
          {{ m.name }}: {{ formatMilliQuantity(m.available, m.unit) }} (mín.
          {{ formatMilliQuantity(m.min_stock, m.unit) }})
        </span>
        <span
          v-for="v in alerts.variants"
          :key="`var-${v.target_id}`"
          class="rounded-full border border-amber-300 bg-white px-2.5 py-0.5 text-xs font-medium dark:border-amber-800 dark:bg-stone-900"
        >
          {{ v.name }}: {{ v.available }} {{ v.unit }} (mín. {{ v.min_stock }})
        </span>
      </div>
    </div>

    <!-- Sub-abas -->
    <div class="flex flex-wrap gap-2 border-b border-stone-200 dark:border-stone-800">
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'materials'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'materials'"
      >
        <Boxes class="h-4 w-4" />
        <span>Materiais</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'suppliers'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'suppliers'"
      >
        <Truck class="h-4 w-4" />
        <span>Fornecedores</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'movements'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'movements'"
      >
        <ArrowLeftRight class="h-4 w-4" />
        <span>Movimentações</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'production'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'production'"
      >
        <Factory class="h-4 w-4" />
        <span>Lotes de Produção</span>
      </button>
    </div>

    <!-- ABA: MATERIAIS -->
    <div v-if="activeTab === 'materials'" class="space-y-4">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3">
          <AppInput v-model="matSearch" label="Buscar insumo" placeholder="Nome do material..." />
          <label
            class="mt-5 flex items-center gap-2 text-xs font-medium text-stone-700 dark:text-stone-300"
          >
            <input v-model="matLowStockOnly" type="checkbox" />
            <span>Somente estoque baixo</span>
          </label>
        </div>
        <AppButton v-if="isAdmin" @click="openMaterialModal()">
          <Plus class="h-4 w-4" />
          <span>Novo Material</span>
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
              <th class="px-4 py-3">Insumo</th>
              <th class="px-4 py-3">Fornecedor</th>
              <th class="px-4 py-3">Disponível</th>
              <th class="px-4 py-3">Mínimo</th>
              <th class="px-4 py-3">Custo Médio</th>
              <th class="px-4 py-3">Status</th>
              <th v-if="isAdmin" class="px-4 py-3 text-right">Ações</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="filteredMaterials.length === 0">
              <td :colspan="isAdmin ? 7 : 6" class="px-4 py-8 text-center text-stone-500">
                Nenhum insumo encontrado.
              </td>
            </tr>
            <tr v-for="mat in filteredMaterials" :key="mat.id">
              <td class="px-4 py-3 font-semibold text-stone-900 dark:text-stone-100">
                {{ mat.name }}
              </td>
              <td class="px-4 py-3 text-xs text-stone-500">
                {{ supplierNameById(mat.supplier_id) }}
              </td>
              <td class="px-4 py-3 tabular-nums">
                {{ formatMilliQuantity(mat.available_stock_milli, mat.base_unit) }}
              </td>
              <td class="px-4 py-3 tabular-nums text-stone-500">
                {{ formatMilliQuantity(mat.min_stock_milli, mat.base_unit) }}
              </td>
              <td class="px-4 py-3 tabular-nums">{{ formatCostPerDisplayUnit(mat) }}</td>
              <td class="px-4 py-3">
                <AppBadge :tone="mat.low_stock ? 'rose' : 'emerald'">
                  {{ mat.low_stock ? 'Baixo' : 'Normal' }}
                </AppBadge>
              </td>
              <td v-if="isAdmin" class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1">
                  <AppButton variant="ghost" size="sm" @click="openMaterialModal(mat)">
                    <Pencil class="h-3.5 w-3.5" />
                  </AppButton>
                  <AppButton variant="ghost" size="sm" @click="removeMaterial(mat)">
                    <Trash2 class="h-3.5 w-3.5 text-rose-600" />
                  </AppButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ABA: FORNECEDORES -->
    <div v-else-if="activeTab === 'suppliers'" class="space-y-4">
      <div class="flex justify-end">
        <AppButton v-if="isAdmin" @click="openSupplierModal()">
          <Plus class="h-4 w-4" />
          <span>Novo Fornecedor</span>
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
              <th class="px-4 py-3">Contato</th>
              <th class="px-4 py-3">Telefone / E-mail</th>
              <th class="px-4 py-3">Status</th>
              <th v-if="isAdmin" class="px-4 py-3 text-right">Ações</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="suppliers.length === 0">
              <td :colspan="isAdmin ? 5 : 4" class="px-4 py-8 text-center text-stone-500">
                Nenhum fornecedor cadastrado.
              </td>
            </tr>
            <tr v-for="sup in suppliers" :key="sup.id">
              <td class="px-4 py-3 font-semibold text-stone-900 dark:text-stone-100">
                {{ sup.name }}
              </td>
              <td class="px-4 py-3 text-xs text-stone-600 dark:text-stone-300">
                {{ sup.contact_name || '—' }}
              </td>
              <td class="px-4 py-3 text-xs text-stone-500">
                {{ [sup.phone, sup.email].filter(Boolean).join(' · ') || '—' }}
              </td>
              <td class="px-4 py-3">
                <AppBadge :tone="sup.active ? 'emerald' : 'neutral'">
                  {{ sup.active ? 'Ativo' : 'Inativo' }}
                </AppBadge>
              </td>
              <td v-if="isAdmin" class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1">
                  <AppButton variant="ghost" size="sm" @click="openSupplierModal(sup)">
                    <Pencil class="h-3.5 w-3.5" />
                  </AppButton>
                  <AppButton variant="ghost" size="sm" @click="removeSupplier(sup)">
                    <Trash2 class="h-3.5 w-3.5 text-rose-600" />
                  </AppButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ABA: MOVIMENTAÇÕES -->
    <div v-else-if="activeTab === 'movements'" class="space-y-4">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div class="w-64">
          <AppSelect
            v-model="movTypeFilter"
            label="Filtrar tipo"
            :options="[
              { value: '', label: 'Todos os tipos' },
              { value: 'entrada_compra', label: 'Entrada (Compra)' },
              { value: 'ajuste', label: 'Ajuste' },
              { value: 'perda', label: 'Perda / Descarte' },
              { value: 'saida_producao', label: 'Saída (Produção)' },
              { value: 'entrada_producao', label: 'Entrada (Produção)' },
              { value: 'saida_pedido', label: 'Saída (Pedido)' },
            ]"
          />
        </div>
        <AppButton @click="openMovementModal">
          <Plus class="h-4 w-4" />
          <span>Registrar Movimentação</span>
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
              <th class="px-4 py-3">Data</th>
              <th class="px-4 py-3">Tipo</th>
              <th class="px-4 py-3">Alvo</th>
              <th class="px-4 py-3">Variação</th>
              <th class="px-4 py-3">Custo Total</th>
              <th class="px-4 py-3">Motivo / Autor</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="filteredMovements.length === 0">
              <td colspan="6" class="px-4 py-8 text-center text-stone-500">
                Nenhuma movimentação registrada.
              </td>
            </tr>
            <tr v-for="mov in filteredMovements" :key="mov.id">
              <td class="px-4 py-3 text-xs text-stone-500 tabular-nums">
                {{ formatDateTimeBR(mov.created_at) }}
              </td>
              <td class="px-4 py-3">
                <AppBadge :tone="mov.quantity_delta >= 0 ? 'emerald' : 'amber'">
                  {{ stockMovementTypeLabel(mov.movement_type) }}
                </AppBadge>
              </td>
              <td class="px-4 py-3 text-xs">
                {{ mov.target_type === 'material' ? 'Insumo' : 'Variante' }}
              </td>
              <td class="px-4 py-3 font-semibold tabular-nums">
                {{ mov.quantity_delta > 0 ? `+${mov.quantity_delta}` : mov.quantity_delta }}
              </td>
              <td class="px-4 py-3 tabular-nums">
                {{ mov.total_cost_cents != null ? formatBRL(mov.total_cost_cents) : '—' }}
              </td>
              <td class="px-4 py-3 text-xs text-stone-600 dark:text-stone-300">
                {{ mov.reason || '—' }} · {{ mov.created_by_name }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ABA: LOTES DE PRODUÇÃO -->
    <div v-else class="grid grid-cols-1 gap-5 lg:grid-cols-5">
      <div
        class="space-y-4 rounded-2xl border border-stone-200 bg-white p-5 lg:col-span-2 dark:border-stone-800 dark:bg-stone-900"
      >
        <h2 class="text-base font-bold text-stone-900 dark:text-stone-100">
          Registrar Lote de Produção
        </h2>
        <form class="space-y-4" @submit.prevent="submitProductionBatch">
          <AppSelect
            v-model="batchVariantId"
            label="Produto / Variante (Pronta Entrega)"
            :options="readyVariantOptions"
            @update:model-value="loadBatchRecipe"
          />
          <AppInput
            v-model="batchQuantityStr"
            label="Quantidade produzida (unidades)"
            type="number"
          />
          <AppInput
            v-model="batchNotes"
            label="Observações (opcional)"
            placeholder="Ex.: Fornada da manhã"
          />

          <div
            v-if="batchVariantId"
            class="rounded-xl border border-stone-200 bg-stone-50 p-3 text-xs dark:border-stone-800 dark:bg-stone-950/60"
          >
            <p class="font-bold text-stone-700 dark:text-stone-200">Prévia de Consumo de Insumos</p>
            <p v-if="batchRecipeLoading" class="mt-2 text-stone-500">Carregando receita...</p>
            <p v-else-if="!batchRecipe" class="mt-2 text-rose-600">
              Nenhuma ficha técnica cadastrada para esta variante.
            </p>
            <ul v-else class="mt-2 space-y-1.5">
              <li
                v-for="item in batchIngredientPreview"
                :key="item.id"
                class="flex items-center justify-between"
              >
                <span>{{ item.material_name }}</span>
                <span
                  :class="[
                    'font-semibold tabular-nums',
                    item.sufficient ? 'text-emerald-700 dark:text-emerald-400' : 'text-rose-600',
                  ]"
                >
                  {{ formatMilliQuantity(item.requiredMilli, item.base_unit) }} / disp.
                  {{ formatMilliQuantity(item.availableMilli, item.base_unit) }}
                </span>
              </li>
            </ul>
          </div>

          <AppButton
            type="submit"
            class="w-full"
            :disabled="!batchVariantId || !batchRecipe || batchQtyNum <= 0"
            :loading="creatingBatch"
          >
            <Factory class="h-4 w-4" />
            <span>Confirmar Produção</span>
          </AppButton>
        </form>
      </div>

      <div
        class="overflow-x-auto rounded-2xl border border-stone-200 bg-white lg:col-span-3 dark:border-stone-800 dark:bg-stone-900"
      >
        <table class="w-full text-left text-sm">
          <thead
            class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
          >
            <tr>
              <th class="px-4 py-3">Data</th>
              <th class="px-4 py-3">Produto / Variante</th>
              <th class="px-4 py-3">Qtd</th>
              <th class="px-4 py-3">Custo Insumos</th>
              <th class="px-4 py-3">Responsável</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="batches.length === 0">
              <td colspan="5" class="px-4 py-8 text-center text-stone-500">
                Nenhum lote de produção registrado.
              </td>
            </tr>
            <tr v-for="b in batches" :key="b.id">
              <td class="px-4 py-3 text-xs text-stone-500 tabular-nums">
                {{ formatDateTimeBR(b.created_at) }}
              </td>
              <td class="px-4 py-3 font-medium">{{ b.product_name }} — {{ b.variant_name }}</td>
              <td class="px-4 py-3 font-bold tabular-nums">{{ b.quantity_produced }}</td>
              <td class="px-4 py-3 tabular-nums">
                {{ formatBRL(b.total_material_cost_cents) }}
              </td>
              <td class="px-4 py-3 text-xs text-stone-500">{{ b.produced_by_name }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Material -->
    <AppModal
      :open="materialModalOpen"
      :title="editingMaterial ? 'Editar Material' : 'Novo Material'"
      @close="materialModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveMaterial">
        <AppInput v-model="matName" label="Nome do insumo" placeholder="Ex.: Chocolate Belga 70%" />
        <AppSelect v-model="matSupplierId" label="Fornecedor padrão" :options="supplierOptions" />
        <div class="grid grid-cols-2 gap-3">
          <AppSelect v-model="matUnit" label="Unidade" :options="materialUnitOptions" />
          <AppInput
            v-model="matMinStockStr"
            :label="`Estoque mínimo (${matUnit})`"
            placeholder="Ex.: 1,5"
          />
        </div>
        <div v-if="!editingMaterial" class="grid grid-cols-2 gap-3">
          <AppInput
            v-model="matInitialStockStr"
            :label="`Saldo inicial (${matUnit})`"
            placeholder="Ex.: 5"
          />
          <CurrencyInput v-model="matInitialCostCents" label="Custo total inicial" />
        </div>
        <label class="flex items-center gap-2 text-sm text-stone-700 dark:text-stone-300">
          <input v-model="matActive" type="checkbox" />
          <span>Insumo ativo</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="materialModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingMaterial">Salvar Material</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Fornecedor -->
    <AppModal
      :open="supplierModalOpen"
      :title="editingSupplier ? 'Editar Fornecedor' : 'Novo Fornecedor'"
      @close="supplierModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveSupplier">
        <AppInput v-model="supName" label="Nome / Razão Social" placeholder="Cacau Sul Ltda" />
        <div class="grid grid-cols-2 gap-3">
          <AppInput v-model="supContact" label="Contato" placeholder="Nome do vendedor" />
          <AppInput v-model="supPhone" label="Telefone" placeholder="(11) 99999-0000" />
        </div>
        <AppInput v-model="supEmail" label="E-mail" type="email" />
        <AppInput v-model="supNotes" label="Observações" />
        <label class="flex items-center gap-2 text-sm text-stone-700 dark:text-stone-300">
          <input v-model="supActive" type="checkbox" />
          <span>Fornecedor ativo</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="supplierModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingSupplier">Salvar Fornecedor</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Movimentação -->
    <AppModal
      :open="movementModalOpen"
      title="Nova Movimentação de Estoque"
      @close="movementModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveMovement">
        <div class="grid grid-cols-2 gap-3">
          <AppSelect
            v-model="movTargetType"
            label="Alvo"
            :options="[
              { value: 'material', label: 'Insumo (Material)' },
              { value: 'product_variant', label: 'Produto Pronta Entrega' },
            ]"
            @update:model-value="syncMovDefaults"
          />
          <AppSelect v-model="movType" label="Tipo" :options="movTypeOptions" />
        </div>

        <AppSelect
          v-model="movTargetId"
          :label="movTargetType === 'material' ? 'Insumo' : 'Variante'"
          :options="movTargetOptions"
          @update:model-value="handleMovMaterialChange"
        />

        <div class="grid grid-cols-2 gap-3">
          <AppInput
            v-model="movQuantityStr"
            :label="movTargetType === 'material' ? `Quantidade (${movUnit})` : 'Quantidade (un)'"
          />
          <AppSelect
            v-if="movTargetType === 'material'"
            v-model="movUnit"
            label="Unidade"
            :options="movUnitOptions"
          />
          <AppSelect
            v-if="movType === 'ajuste'"
            v-model="movDirection"
            label="Direção do ajuste"
            :options="[
              { value: 'in', label: 'Entrada (+)' },
              { value: 'out', label: 'Saída (-)' },
            ]"
          />
        </div>

        <CurrencyInput
          v-if="movType === 'entrada_compra'"
          v-model="movTotalCostCents"
          label="Valor total da compra"
        />
        <AppInput
          v-model="movReason"
          label="Motivo / Nota fiscal"
          placeholder="Ex.: NF 1234 ou inventário"
        />

        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="movementModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingMovement">Registrar</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
