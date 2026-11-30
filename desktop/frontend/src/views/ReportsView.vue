<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { BarChart3, TrendingUp, Award, Boxes, RefreshCw } from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import {
  getDesktopBridge,
  type MarginsReportResponse,
  type ReportGranularity,
  type SalesReportResponse,
  type StockReportResponse,
  type TopProductsReportResponse,
} from '@/api/bridge'
import { useUIStore } from '@/stores/ui'
import {
  formatBpsPercent,
  formatBRL,
  formatDateBR,
  formatMilliQuantity,
  orderOriginLabel,
  paymentMethodLabel,
} from '@/utils/format'

const ui = useUIStore()

function saoPauloDateString(daysOffset = 0): string {
  const target = new Date(Date.now() + daysOffset * 86_400_000)
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'America/Sao_Paulo',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(target)
  const year = parts.find((p) => p.type === 'year')?.value ?? '2026'
  const month = parts.find((p) => p.type === 'month')?.value ?? '01'
  const day = parts.find((p) => p.type === 'day')?.value ?? '01'
  return `${year}-${month}-${day}`
}

const activeTab = ref<'sales' | 'top' | 'margins' | 'stock'>('sales')
const fromDate = ref(saoPauloDateString(-29))
const toDate = ref(saoPauloDateString(0))
const granularity = ref<ReportGranularity>('day')
const loading = ref(false)

const salesReport = ref<SalesReportResponse | null>(null)
const topProductsReport = ref<TopProductsReportResponse | null>(null)
const marginsReport = ref<MarginsReportResponse | null>(null)
const stockReport = ref<StockReportResponse | null>(null)

const maxSeriesRevenue = computed(() => {
  const series = salesReport.value?.series ?? []
  let max = 0
  for (const pt of series) {
    if (pt.revenue_cents > max) max = pt.revenue_cents
  }
  return max > 0 ? max : 1
})

function barHeightPct(cents: number): number {
  if (cents <= 0) return 0
  return Math.max(4, Math.min(100, Math.round((cents * 100) / maxSeriesRevenue.value)))
}

function proportionPct(part: number, total: number): number {
  if (part <= 0 || total <= 0) return 0
  return Math.min(100, Math.round((part * 100) / total))
}

function applyPreset(days: number): void {
  fromDate.value = saoPauloDateString(-(days - 1))
  toDate.value = saoPauloDateString(0)
  void loadReports()
}

async function loadReports(): Promise<void> {
  loading.value = true
  try {
    const [sales, top, margins, stock] = await Promise.all([
      getDesktopBridge().getSalesReport({
        from: fromDate.value,
        to: toDate.value,
        granularity: granularity.value,
      }),
      getDesktopBridge().getTopProductsReport({
        from: fromDate.value,
        to: toDate.value,
        limit: 20,
      }),
      getDesktopBridge().getMarginsReport({
        from: fromDate.value,
        to: toDate.value,
        limit: 20,
      }),
      getDesktopBridge().getStockReport(fromDate.value, toDate.value),
    ])
    salesReport.value = sales
    topProductsReport.value = top
    marginsReport.value = margins
    stockReport.value = stock
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao gerar relatórios',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

onMounted(loadReports)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Relatórios Gerenciais</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Faturamento, produtos mais vendidos, margens reais históricas e posição de estoque.
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <AppButton variant="secondary" size="sm" @click="applyPreset(7)">7 dias</AppButton>
        <AppButton variant="secondary" size="sm" @click="applyPreset(30)">30 dias</AppButton>
        <AppButton :loading="loading" @click="loadReports">
          <RefreshCw class="h-4 w-4" />
          <span>Atualizar</span>
        </AppButton>
      </div>
    </div>

    <!-- Filtros de Período -->
    <div
      class="grid grid-cols-1 gap-3 rounded-2xl border border-stone-200 bg-white p-4 sm:grid-cols-3 dark:border-stone-800 dark:bg-stone-900"
    >
      <AppInput
        v-model="fromDate"
        label="Data inicial"
        type="date"
        @update:model-value="loadReports"
      />
      <AppInput v-model="toDate" label="Data final" type="date" @update:model-value="loadReports" />
      <AppSelect
        v-model="granularity"
        label="Granularidade"
        :options="[
          { value: 'day', label: 'Dia' },
          { value: 'week', label: 'Semana' },
          { value: 'month', label: 'Mês' },
        ]"
        @update:model-value="loadReports"
      />
    </div>

    <!-- Abas -->
    <div class="flex flex-wrap gap-2 border-b border-stone-200 dark:border-stone-800">
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'sales'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'sales'"
      >
        <BarChart3 class="h-4 w-4" />
        <span>Vendas</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'top'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'top'"
      >
        <Award class="h-4 w-4" />
        <span>Top Produtos</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'margins'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'margins'"
      >
        <TrendingUp class="h-4 w-4" />
        <span>Margens Reais</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold cursor-pointer',
          activeTab === 'stock'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500',
        ]"
        @click="activeTab = 'stock'"
      >
        <Boxes class="h-4 w-4" />
        <span>Estoque</span>
      </button>
    </div>

    <!-- ABA VENDAS -->
    <div v-if="activeTab === 'sales' && salesReport" class="space-y-5">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Faturamento</p>
          <p class="mt-1 text-2xl font-bold text-stone-900 tabular-nums dark:text-stone-100">
            {{ formatBRL(salesReport.total_revenue_cents) }}
          </p>
          <p class="mt-1 text-[11px] text-stone-500 tabular-nums">
            Taxas: {{ formatBRL(salesReport.delivery_fee_cents) }} · Desc.:
            {{ formatBRL(salesReport.discount_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Ticket Médio</p>
          <p class="mt-1 text-2xl font-bold text-stone-900 tabular-nums dark:text-stone-100">
            {{ formatBRL(salesReport.avg_ticket_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Pedidos</p>
          <p class="mt-1 text-2xl font-bold text-emerald-700 tabular-nums dark:text-emerald-400">
            {{ salesReport.order_count }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Cancelados</p>
          <p class="mt-1 text-2xl font-bold text-rose-600 tabular-nums">
            {{ salesReport.cancelled_count }}
          </p>
          <p class="mt-1 text-[11px] text-stone-500 tabular-nums">
            {{ formatBRL(salesReport.cancelled_total_cents) }}
          </p>
        </div>
      </div>

      <!-- Série Temporal -->
      <div
        class="rounded-2xl border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900"
      >
        <h2 class="mb-4 text-sm font-bold text-stone-900 dark:text-stone-100">
          Evolução de Faturamento
        </h2>
        <div v-if="salesReport.series.length === 0" class="py-8 text-center text-xs text-stone-500">
          Sem vendas registradas neste período.
        </div>
        <div v-else class="flex h-52 items-end gap-2 overflow-x-auto pb-2">
          <div
            v-for="pt in salesReport.series"
            :key="pt.date"
            class="flex min-w-12 flex-1 flex-col items-center gap-1.5"
          >
            <span class="text-[10px] font-semibold text-stone-600 tabular-nums dark:text-stone-300">
              {{ formatBRL(pt.revenue_cents) }}
            </span>
            <div class="flex h-36 w-full items-end justify-center">
              <div
                class="w-full max-w-10 rounded-t-lg bg-amber-600 transition-all dark:bg-amber-500"
                :style="{ height: `${barHeightPct(pt.revenue_cents)}%` }"
                :title="`${formatDateBR(pt.date)}: ${formatBRL(pt.revenue_cents)} (${pt.order_count} pedidos)`"
              />
            </div>
            <span class="text-[10px] text-stone-500 tabular-nums">{{ formatDateBR(pt.date) }}</span>
          </div>
        </div>
      </div>

      <!-- Quebras por Pagamento e Origem -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div
          class="space-y-3 rounded-2xl border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900"
        >
          <h3 class="text-sm font-bold text-stone-900 dark:text-stone-100">
            Por Forma de Pagamento
          </h3>
          <div
            v-for="pm in salesReport.by_payment_method"
            :key="pm.payment_method"
            class="space-y-1 text-xs"
          >
            <div class="flex justify-between">
              <span>{{ paymentMethodLabel(pm.payment_method) }} ({{ pm.order_count }})</span>
              <strong class="tabular-nums">{{ formatBRL(pm.total_cents) }}</strong>
            </div>
            <div class="h-2 overflow-hidden rounded-full bg-stone-100 dark:bg-stone-800">
              <div
                class="h-full bg-amber-600"
                :style="{
                  width: `${proportionPct(pm.total_cents, salesReport.total_revenue_cents)}%`,
                }"
              />
            </div>
          </div>
        </div>

        <div
          class="space-y-3 rounded-2xl border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900"
        >
          <h3 class="text-sm font-bold text-stone-900 dark:text-stone-100">Por Canal de Origem</h3>
          <div v-for="orig in salesReport.by_origin" :key="orig.origin" class="space-y-1 text-xs">
            <div class="flex justify-between">
              <span>{{ orderOriginLabel(orig.origin) }} ({{ orig.order_count }})</span>
              <strong class="tabular-nums">{{ formatBRL(orig.total_cents) }}</strong>
            </div>
            <div class="h-2 overflow-hidden rounded-full bg-stone-100 dark:bg-stone-800">
              <div
                class="h-full bg-emerald-600"
                :style="{
                  width: `${proportionPct(orig.total_cents, salesReport.total_revenue_cents)}%`,
                }"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ABA TOP PRODUTOS -->
    <div
      v-else-if="activeTab === 'top' && topProductsReport"
      class="overflow-x-auto rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
    >
      <table class="w-full text-left text-sm">
        <thead
          class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
        >
          <tr>
            <th class="px-4 py-3">#</th>
            <th class="px-4 py-3">Produto</th>
            <th class="px-4 py-3">Variante</th>
            <th class="px-4 py-3">Qtd Vendida</th>
            <th class="px-4 py-3">Pedidos</th>
            <th class="px-4 py-3 text-right">Faturamento</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
          <tr v-if="topProductsReport.items.length === 0">
            <td colspan="6" class="px-4 py-8 text-center text-stone-500">
              Sem itens vendidos no período.
            </td>
          </tr>
          <tr v-for="(item, idx) in topProductsReport.items" :key="item.product_variant_id">
            <td class="px-4 py-3 font-bold tabular-nums">{{ idx + 1 }}</td>
            <td class="px-4 py-3 font-semibold">{{ item.product_name }}</td>
            <td class="px-4 py-3 text-xs text-stone-500">{{ item.variant_name }}</td>
            <td class="px-4 py-3 tabular-nums">{{ item.quantity_sold }}</td>
            <td class="px-4 py-3 tabular-nums">{{ item.order_count }}</td>
            <td class="px-4 py-3 text-right font-bold tabular-nums">
              {{ formatBRL(item.revenue_cents) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- ABA MARGENS REAIS -->
    <div v-else-if="activeTab === 'margins' && marginsReport" class="space-y-5">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Receita de Itens</p>
          <p class="mt-1 text-2xl font-bold tabular-nums">
            {{ formatBRL(marginsReport.revenue_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Custo Real (Snapshots)</p>
          <p class="mt-1 text-2xl font-bold tabular-nums">
            {{ formatBRL(marginsReport.cost_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Lucro Bruto</p>
          <p class="mt-1 text-2xl font-bold text-emerald-700 tabular-nums dark:text-emerald-400">
            {{ formatBRL(marginsReport.gross_profit_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Margem Real</p>
          <p class="mt-1 text-2xl font-bold text-amber-700 tabular-nums dark:text-amber-400">
            {{ formatBpsPercent(marginsReport.margin_bps) }}
          </p>
        </div>
      </div>

      <div
        class="overflow-x-auto rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
      >
        <table class="w-full text-left text-sm">
          <thead
            class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
          >
            <tr>
              <th class="px-4 py-3">Produto / Variante</th>
              <th class="px-4 py-3">Qtd</th>
              <th class="px-4 py-3">Receita</th>
              <th class="px-4 py-3">Custo Real</th>
              <th class="px-4 py-3">Lucro Bruto</th>
              <th class="px-4 py-3 text-right">Margem</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-if="marginsReport.items.length === 0">
              <td colspan="6" class="px-4 py-8 text-center text-stone-500">
                Sem dados de margem neste período.
              </td>
            </tr>
            <tr v-for="m in marginsReport.items" :key="m.product_variant_id">
              <td class="px-4 py-3 font-medium">{{ m.product_name }} — {{ m.variant_name }}</td>
              <td class="px-4 py-3 tabular-nums">{{ m.quantity_sold }}</td>
              <td class="px-4 py-3 tabular-nums">{{ formatBRL(m.revenue_cents) }}</td>
              <td class="px-4 py-3 tabular-nums">{{ formatBRL(m.cost_cents) }}</td>
              <td
                class="px-4 py-3 font-semibold text-emerald-700 tabular-nums dark:text-emerald-400"
              >
                {{ formatBRL(m.gross_profit_cents) }}
              </td>
              <td class="px-4 py-3 text-right font-bold tabular-nums">{{ m.margin_percent }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ABA ESTOQUE -->
    <div v-else-if="activeTab === 'stock' && stockReport" class="space-y-5">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Valoração de Insumos</p>
          <p class="mt-1 text-2xl font-bold tabular-nums">
            {{ formatBRL(stockReport.total_material_valuation_cents) }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Alertas (Insumos / Variantes)</p>
          <p class="mt-1 text-2xl font-bold text-rose-600 tabular-nums">
            {{ stockReport.low_stock_materials_count }} / {{ stockReport.low_stock_variants_count }}
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Compras / Perdas</p>
          <p class="mt-1 text-lg font-bold tabular-nums">
            {{ formatBRL(stockReport.purchase_spend_cents) }} /
            <span class="text-rose-600">{{ formatBRL(stockReport.loss_cost_cents) }}</span>
          </p>
        </div>
        <div
          class="rounded-2xl border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
        >
          <p class="text-xs font-semibold text-stone-500">Produção no Período</p>
          <p class="mt-1 text-lg font-bold tabular-nums">
            {{ stockReport.production_batches_count }} lotes ({{
              stockReport.production_units_produced
            }}
            un)
          </p>
          <p class="text-[11px] text-stone-500 tabular-nums">
            Custo insumos: {{ formatBRL(stockReport.production_material_cost_cents) }}
          </p>
        </div>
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
              <th class="px-4 py-3">Disponível</th>
              <th class="px-4 py-3">Mínimo</th>
              <th class="px-4 py-3">Valoração</th>
              <th class="px-4 py-3">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
            <tr v-for="mat in stockReport.materials" :key="mat.id">
              <td class="px-4 py-3 font-semibold">{{ mat.name }}</td>
              <td class="px-4 py-3 tabular-nums">
                {{ formatMilliQuantity(mat.available_milli, mat.base_unit) }}
              </td>
              <td class="px-4 py-3 tabular-nums text-stone-500">
                {{ formatMilliQuantity(mat.min_milli, mat.base_unit) }}
              </td>
              <td class="px-4 py-3 tabular-nums">{{ formatBRL(mat.valuation_cents) }}</td>
              <td class="px-4 py-3">
                <AppBadge :tone="mat.low_stock ? 'rose' : 'emerald'">
                  {{ mat.low_stock ? 'Baixo' : 'OK' }}
                </AppBadge>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
