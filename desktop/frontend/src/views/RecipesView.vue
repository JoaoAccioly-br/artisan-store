<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { BookOpen, Plus, Trash2, Save, Calculator, RefreshCw } from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import CurrencyInput from '@/components/ui/CurrencyInput.vue'
import {
  getDesktopBridge,
  type MaterialInputUnit,
  type MaterialResponse,
  type ProductResponse,
  type RecipeResponse,
} from '@/api/bridge'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import { formatBpsPercent, formatBRL, formatMilliInput, parseDecimalToMilli } from '@/utils/format'

interface EditableIngredientRow {
  material_id: string
  quantityStr: string
  unit: MaterialInputUnit
}

const auth = useAuthStore()
const ui = useUIStore()

const loading = ref(false)
const saving = ref(false)
const products = ref<ProductResponse[]>([])
const materials = ref<MaterialResponse[]>([])
const recipes = ref<RecipeResponse[]>([])

const selectedVariantId = ref('')
const currentRecipe = ref<RecipeResponse | null>(null)
const yieldUnitsStr = ref('1')
const recipeNotes = ref('')
const rows = ref<EditableIngredientRow[]>([])

// Simulador de Margem (100% aritmética inteira)
const targetMarginPctStr = ref('50')
const simulatedPriceCents = ref(0)

const allVariants = computed(() =>
  products.value.flatMap((p) =>
    p.variants.map((v) => ({
      id: v.id,
      productId: p.id,
      productName: p.name,
      variantName: v.name,
      priceCents: v.price_cents,
      hasRecipe: recipes.value.some((r) => r.product_variant_id === v.id),
    })),
  ),
)

const variantOptions = computed(() => [
  { value: '', label: 'Selecione uma variante de produto...' },
  ...allVariants.value.map((v) => ({
    value: v.id,
    label: `${v.productName} — ${v.variantName} (${formatBRL(v.priceCents)})${v.hasRecipe ? ' ✓' : ''}`,
  })),
])

const selectedVariantInfo = computed(() =>
  allVariants.value.find((v) => v.id === selectedVariantId.value),
)

const materialOptions = computed(() =>
  materials.value.map((m) => ({
    value: m.id,
    label: `${m.name} (${m.base_unit})`,
  })),
)

function unitOptionsForMaterial(materialId: string) {
  const base = materials.value.find((m) => m.id === materialId)?.base_unit ?? 'g'
  if (base === 'g') {
    return [
      { value: 'g', label: 'g' },
      { value: 'kg', label: 'kg' },
    ]
  }
  if (base === 'ml') {
    return [
      { value: 'ml', label: 'ml' },
      { value: 'l', label: 'L' },
    ]
  }
  return [{ value: 'un', label: 'un' }]
}

function unitFactor(unit: MaterialInputUnit): number {
  return unit === 'kg' || unit === 'l' ? 1000 : 1
}

// Prévia local inteira do custo do lote e custo unitário enquanto edita a receita.
const liveCostSummary = computed(() => {
  const yieldUnits = Math.max(1, Number.parseInt(yieldUnitsStr.value, 10) || 1)
  let totalMicros = 0n

  for (const row of rows.value) {
    const mat = materials.value.find((m) => m.id === row.material_id)
    if (!mat) continue
    const qtyMilli = parseDecimalToMilli(row.quantityStr) * unitFactor(row.unit)
    if (qtyMilli <= 0 || mat.avg_unit_cost_micro_cents <= 0) continue
    const num = BigInt(qtyMilli) * BigInt(mat.avg_unit_cost_micro_cents)
    const itemMicros = (num + 500n) / 1000n
    totalMicros += itemMicros
  }

  const microScale = 1_000_000n
  const batchCostCents = Number((totalMicros + microScale / 2n) / microScale)
  const unitMicros = (totalMicros + BigInt(yieldUnits) / 2n) / BigInt(yieldUnits)
  const unitCostCents = Number((unitMicros + microScale / 2n) / microScale)

  return { batchCostCents, unitCostCents }
})

const effectiveUnitCostCents = computed(() => {
  if (rows.value.length > 0) return liveCostSummary.value.unitCostCents
  return currentRecipe.value?.unit_cost_cents ?? 0
})

const targetMarginBps = computed(() => {
  const parsed = Number.parseInt(targetMarginPctStr.value.replace(/\D/g, ''), 10)
  if (!Number.isFinite(parsed)) return 0
  return Math.min(9500, Math.max(0, parsed * 100))
})

const suggestedPriceCents = computed(() => {
  const cost = effectiveUnitCostCents.value
  const bps = targetMarginBps.value
  const den = 10_000 - bps
  if (den <= 0 || cost <= 0) return 0
  return Math.floor((cost * 10_000 + Math.floor(den / 2)) / den)
})

const simulatedProfitCents = computed(
  () => simulatedPriceCents.value - effectiveUnitCostCents.value,
)

const simulatedMarginBps = computed(() => {
  const price = simulatedPriceCents.value
  if (price <= 0) return 0
  const profit = simulatedProfitCents.value
  const half = Math.floor(price / 2)
  const adjusted = profit >= 0 ? profit * 10_000 + half : profit * 10_000 - half
  return Math.trunc(adjusted / price)
})

async function loadInitial(): Promise<void> {
  loading.value = true
  try {
    const [prodsResp, matsResp, recsResp] = await Promise.all([
      getDesktopBridge().listProducts(1, 100, '', null),
      getDesktopBridge().listMaterials({ page: 1, page_size: 100 }),
      getDesktopBridge().listRecipes(1, 100, null),
    ])
    products.value = prodsResp.data ?? []
    materials.value = matsResp.data ?? []
    recipes.value = recsResp.data ?? []

    const firstRecipe = recsResp.data?.[0]
    if (!selectedVariantId.value && firstRecipe) {
      selectedVariantId.value = firstRecipe.product_variant_id
      await loadSelectedRecipe()
    }
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar receitas',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

async function loadSelectedRecipe(): Promise<void> {
  if (!selectedVariantId.value) {
    currentRecipe.value = null
    rows.value = []
    return
  }

  const variantInfo = selectedVariantInfo.value
  simulatedPriceCents.value = variantInfo?.priceCents ?? 0

  try {
    const rec = await getDesktopBridge().getRecipe(selectedVariantId.value, targetMarginBps.value)
    currentRecipe.value = rec
    yieldUnitsStr.value = String(rec.yield_units)
    recipeNotes.value = rec.notes ?? ''
    rows.value = rec.items.map((item) => ({
      material_id: item.material_id,
      quantityStr: formatMilliInput(item.quantity_milli),
      unit: item.base_unit,
    }))
    simulatedPriceCents.value = rec.variant_price_cents
  } catch {
    currentRecipe.value = null
    yieldUnitsStr.value = '1'
    recipeNotes.value = ''
    rows.value = []
  }
}

function addIngredientRow(): void {
  const firstMat = materials.value[0]
  if (!firstMat) {
    ui.pushToast({ type: 'warning', title: 'Cadastre insumos antes de montar uma receita' })
    return
  }
  rows.value.push({
    material_id: firstMat.id,
    quantityStr: '100',
    unit: firstMat.base_unit,
  })
}

function onRowMaterialChange(idx: number): void {
  const row = rows.value[idx]
  if (!row) return
  const mat = materials.value.find((m) => m.id === row.material_id)
  if (mat) {
    row.unit = mat.base_unit
  }
}

function removeIngredientRow(idx: number): void {
  rows.value.splice(idx, 1)
}

async function saveRecipe(): Promise<void> {
  if (!selectedVariantId.value) return
  const yieldUnits = Number.parseInt(yieldUnitsStr.value, 10) || 0
  if (yieldUnits <= 0 || rows.value.length === 0) {
    ui.pushToast({
      type: 'warning',
      title: 'Informe rendimento positivo e ao menos 1 ingrediente',
    })
    return
  }

  saving.value = true
  try {
    const saved = await getDesktopBridge().upsertRecipe(selectedVariantId.value, {
      yield_units: yieldUnits,
      notes: recipeNotes.value.trim(),
      items: rows.value.map((row, index) => ({
        material_id: row.material_id,
        quantity_milli: parseDecimalToMilli(row.quantityStr),
        unit: row.unit,
        sort_order: index,
      })),
    })
    currentRecipe.value = saved
    ui.pushToast({ type: 'success', title: 'Ficha técnica salva' })
    const recsResp = await getDesktopBridge().listRecipes(1, 100, null)
    recipes.value = recsResp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar ficha técnica',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    saving.value = false
  }
}

async function removeRecipe(): Promise<void> {
  if (!selectedVariantId.value || !currentRecipe.value) return
  try {
    await getDesktopBridge().deleteRecipe(selectedVariantId.value)
    currentRecipe.value = null
    rows.value = []
    ui.pushToast({ type: 'success', title: 'Ficha técnica removida' })
    const recsResp = await getDesktopBridge().listRecipes(1, 100, null)
    recipes.value = recsResp.data ?? []
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao remover receita',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function applySimulatedPrice(): Promise<void> {
  if (!selectedVariantInfo.value || simulatedPriceCents.value <= 0) return
  try {
    await getDesktopBridge().updateProductVariant(
      selectedVariantInfo.value.productId,
      selectedVariantInfo.value.id,
      { price_cents: simulatedPriceCents.value },
    )
    ui.pushToast({
      type: 'success',
      title: 'Preço da variante atualizado',
      message: `Novo preço: ${formatBRL(simulatedPriceCents.value)}`,
    })
    await loadInitial()
    await loadSelectedRecipe()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao atualizar preço da variante',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

onMounted(loadInitial)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">
          Receitas & Simulador de Margem
        </h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Composição de ingredientes, custo unitário exato e simulação de precificação.
        </p>
      </div>
      <AppButton variant="secondary" :loading="loading" @click="loadInitial">
        <RefreshCw class="h-4 w-4" />
        <span>Atualizar</span>
      </AppButton>
    </div>

    <div
      class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
    >
      <AppSelect
        v-model="selectedVariantId"
        label="Selecione o Produto / Variante"
        :options="variantOptions"
        @update:model-value="loadSelectedRecipe"
      />
    </div>

    <div
      v-if="!selectedVariantId"
      class="rounded-2xl border border-dashed border-stone-300 bg-white p-10 text-center text-sm text-stone-500 dark:border-stone-700 dark:bg-stone-900"
    >
      Escolha uma variante acima para visualizar ou editar sua ficha técnica.
    </div>

    <div v-else class="grid grid-cols-1 gap-5 lg:grid-cols-5">
      <!-- Editor de Receita -->
      <section
        class="space-y-4 rounded-2xl border border-stone-200 bg-white p-5 lg:col-span-3 dark:border-stone-800 dark:bg-stone-900"
      >
        <div class="flex items-center justify-between">
          <h2
            class="flex items-center gap-2 text-base font-bold text-stone-900 dark:text-stone-100"
          >
            <BookOpen class="h-4 w-4 text-amber-700" />
            <span>Ficha Técnica</span>
          </h2>
          <AppBadge v-if="currentRecipe" tone="emerald">Salva</AppBadge>
          <AppBadge v-else tone="amber">Nova Receita</AppBadge>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <AppInput
            v-model="yieldUnitsStr"
            label="Rendimento (un/lote)"
            type="number"
            placeholder="Ex.: 10"
          />
          <div class="sm:col-span-2">
            <AppInput
              v-model="recipeNotes"
              label="Modo de preparo / Observações"
              placeholder="Ex.: Temperagem a 31ºC"
            />
          </div>
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <p class="text-xs font-bold uppercase tracking-wide text-stone-600 dark:text-stone-400">
              Ingredientes
            </p>
            <AppButton variant="secondary" size="sm" @click="addIngredientRow">
              <Plus class="h-3.5 w-3.5" />
              <span>Adicionar Ingrediente</span>
            </AppButton>
          </div>

          <div
            v-if="rows.length === 0"
            class="rounded-xl border border-dashed border-stone-300 p-6 text-center text-xs text-stone-500 dark:border-stone-700"
          >
            Nenhum ingrediente adicionado ainda.
          </div>

          <div
            v-for="(row, idx) in rows"
            :key="idx"
            class="grid grid-cols-12 items-end gap-2 rounded-xl border border-stone-200 bg-stone-50/70 p-3 dark:border-stone-800 dark:bg-stone-950/40"
          >
            <div class="col-span-12 sm:col-span-6">
              <AppSelect
                v-model="row.material_id"
                label="Insumo"
                :options="materialOptions"
                @update:model-value="onRowMaterialChange(idx)"
              />
            </div>
            <div class="col-span-6 sm:col-span-3">
              <AppInput v-model="row.quantityStr" label="Qtd" placeholder="100" />
            </div>
            <div class="col-span-4 sm:col-span-2">
              <AppSelect
                v-model="row.unit"
                label="Un."
                :options="unitOptionsForMaterial(row.material_id)"
              />
            </div>
            <div class="col-span-2 sm:col-span-1 flex justify-end pb-1">
              <AppButton
                variant="ghost"
                size="sm"
                aria-label="Remover ingrediente"
                @click="removeIngredientRow(idx)"
              >
                <Trash2 class="h-4 w-4 text-rose-600" />
              </AppButton>
            </div>
          </div>
        </div>

        <div
          class="flex flex-wrap items-center justify-between gap-3 border-t border-stone-200 pt-4 dark:border-stone-800"
        >
          <div class="text-xs text-stone-600 tabular-nums dark:text-stone-300">
            <p>
              Custo do lote:
              <strong>{{ formatBRL(liveCostSummary.batchCostCents) }}</strong>
            </p>
            <p>
              Custo unitário calculado:
              <strong class="text-sm text-amber-800 dark:text-amber-300">
                {{ formatBRL(effectiveUnitCostCents) }}
              </strong>
            </p>
          </div>

          <div class="flex items-center gap-2">
            <AppButton v-if="currentRecipe" variant="danger" size="sm" @click="removeRecipe">
              <Trash2 class="h-3.5 w-3.5" />
              <span>Excluir Receita</span>
            </AppButton>
            <AppButton :loading="saving" @click="saveRecipe">
              <Save class="h-4 w-4" />
              <span>Salvar Receita</span>
            </AppButton>
          </div>
        </div>
      </section>

      <!-- Simulador de Margem -->
      <section
        class="space-y-4 rounded-2xl border border-stone-200 bg-white p-5 lg:col-span-2 dark:border-stone-800 dark:bg-stone-900"
      >
        <h2 class="flex items-center gap-2 text-base font-bold text-stone-900 dark:text-stone-100">
          <Calculator class="h-4 w-4 text-amber-700" />
          <span>Simulador de Margem</span>
        </h2>

        <div class="rounded-xl bg-stone-50 p-3.5 text-xs tabular-nums dark:bg-stone-950/60">
          <div class="flex justify-between">
            <span class="text-stone-500">Custo unitário atual:</span>
            <strong class="text-stone-900 dark:text-stone-100">
              {{ formatBRL(effectiveUnitCostCents) }}
            </strong>
          </div>
          <div class="mt-1 flex justify-between">
            <span class="text-stone-500">Preço atual cadastrado:</span>
            <strong class="text-stone-900 dark:text-stone-100">
              {{ formatBRL(selectedVariantInfo?.priceCents ?? 0) }}
            </strong>
          </div>
        </div>

        <div
          class="space-y-3 rounded-xl border border-amber-200 bg-amber-50/60 p-4 dark:border-amber-900 dark:bg-amber-950/20"
        >
          <AppInput
            id="target-margin-input"
            v-model="targetMarginPctStr"
            label="Margem bruta alvo (%)"
            type="number"
            placeholder="50"
          />
          <div class="flex items-center justify-between text-sm">
            <span class="text-stone-600 dark:text-stone-300">Preço sugerido:</span>
            <strong
              data-testid="suggested-price"
              class="text-base font-bold text-amber-900 tabular-nums dark:text-amber-300"
            >
              {{ formatBRL(suggestedPriceCents) }}
            </strong>
          </div>
          <AppButton
            variant="secondary"
            size="sm"
            class="w-full"
            :disabled="suggestedPriceCents <= 0"
            @click="simulatedPriceCents = suggestedPriceCents"
          >
            Usar preço sugerido na simulação
          </AppButton>
        </div>

        <div class="space-y-3 rounded-xl border border-stone-200 p-4 dark:border-stone-800">
          <CurrencyInput
            id="simulated-price-input"
            v-model="simulatedPriceCents"
            label="Simular preço de venda"
          />
          <div class="space-y-1 text-sm tabular-nums">
            <div class="flex justify-between">
              <span class="text-stone-500">Lucro bruto unitário:</span>
              <strong
                data-testid="simulated-profit"
                :class="
                  simulatedProfitCents >= 0
                    ? 'text-emerald-700 dark:text-emerald-400'
                    : 'text-rose-600'
                "
              >
                {{ formatBRL(simulatedProfitCents) }}
              </strong>
            </div>
            <div class="flex justify-between">
              <span class="text-stone-500">Margem bruta real:</span>
              <strong
                data-testid="simulated-margin"
                :class="
                  simulatedMarginBps >= 0
                    ? 'text-emerald-700 dark:text-emerald-400'
                    : 'text-rose-600'
                "
              >
                {{ formatBpsPercent(simulatedMarginBps) }}
              </strong>
            </div>
          </div>

          <AppButton
            v-if="auth.isAdmin"
            size="sm"
            class="w-full"
            :disabled="simulatedPriceCents <= 0"
            @click="applySimulatedPrice"
          >
            Aplicar preço à variante
          </AppButton>
        </div>
      </section>
    </div>
  </div>
</template>
