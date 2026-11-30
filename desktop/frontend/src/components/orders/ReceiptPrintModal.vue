<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { Printer, FileText } from 'lucide-vue-next'
import AppButton from '@/components/ui/AppButton.vue'
import AppModal from '@/components/ui/AppModal.vue'
import { getDesktopBridge, type PrinterConfig } from '@/api/bridge'
import { useUIStore } from '@/stores/ui'

const props = defineProps<{
  open: boolean
  orderId: string | null
  orderNumber?: number
}>()

const emit = defineEmits<{
  close: []
}>()

const ui = useUIStore()
const htmlContent = ref('')
const loading = ref(false)
const printingEscpos = ref(false)
const loadError = ref('')
const printerConfig = ref<PrinterConfig | null>(null)
const iframeRef = ref<HTMLIFrameElement | null>(null)

async function loadReceipt(): Promise<void> {
  if (!props.open || !props.orderId) return
  loading.value = true
  loadError.value = ''
  try {
    const [html, cfg] = await Promise.all([
      getDesktopBridge().renderOrderReceiptHTML(props.orderId),
      getDesktopBridge()
        .getPrinterConfig()
        .catch(() => null),
    ])
    htmlContent.value = html
    printerConfig.value = cfg
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : 'Erro ao gerar comanda 80mm'
  } finally {
    loading.value = false
  }
}

onMounted(loadReceipt)
watch(() => [props.open, props.orderId], loadReceipt)

function handlePrintHTML(): void {
  const frameWin = iframeRef.value?.contentWindow
  if (frameWin) {
    frameWin.focus()
    frameWin.print()
    return
  }
  window.print()
}

async function handlePrintESCPOS(): Promise<void> {
  if (!props.orderId) return
  printingEscpos.value = true
  try {
    await getDesktopBridge().printOrderESCPOS(props.orderId)
    ui.pushToast({
      type: 'success',
      title: 'Comanda enviada',
      message: `Pedido #${props.orderNumber ?? ''} enviado para a impressora térmica.`,
    })
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Falha na impressão térmica',
      message: err instanceof Error ? err.message : 'Verifique a conexão da impressora.',
    })
  } finally {
    printingEscpos.value = false
  }
}
</script>

<template>
  <AppModal
    :open="open"
    :title="`Comanda 80mm — Pedido #${orderNumber ?? ''}`"
    max-width-class="max-w-xl"
    @close="emit('close')"
  >
    <div class="space-y-4">
      <div
        v-if="loading"
        class="flex items-center justify-center gap-2 py-12 text-sm text-stone-500"
      >
        <span
          class="h-5 w-5 animate-spin rounded-full border-2 border-amber-700 border-t-transparent"
        />
        <span>Gerando visualização 80mm...</span>
      </div>

      <div
        v-else-if="loadError"
        class="rounded-xl border border-rose-300 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
      >
        {{ loadError }}
      </div>

      <div v-else class="flex flex-col items-center">
        <div
          class="max-h-[55vh] w-full overflow-y-auto rounded-xl border border-stone-200 bg-stone-100 p-4 dark:border-stone-700 dark:bg-stone-950"
        >
          <iframe
            ref="iframeRef"
            title="Pré-visualização da comanda 80mm"
            :srcdoc="htmlContent"
            sandbox="allow-modals"
            class="mx-auto h-[420px] w-[320px] rounded bg-white shadow"
          />
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3 pt-2">
        <div class="text-xs text-stone-500 dark:text-stone-400">
          <span v-if="printerConfig?.host">
            ESC/POS: {{ printerConfig.host }}:{{ printerConfig.port }}
          </span>
          <span v-else>Impressora ESC/POS TCP não configurada (use Imprimir / PDF)</span>
        </div>

        <div class="flex items-center gap-2">
          <AppButton
            variant="secondary"
            :disabled="loading || !!loadError"
            @click="handlePrintHTML"
          >
            <FileText class="h-4 w-4" />
            <span>Imprimir / Salvar PDF</span>
          </AppButton>
          <AppButton
            :disabled="loading || !!loadError || !printerConfig?.host"
            :loading="printingEscpos"
            @click="handlePrintESCPOS"
          >
            <Printer class="h-4 w-4" />
            <span>Imprimir Térmica</span>
          </AppButton>
        </div>
      </div>
    </div>
  </AppModal>
</template>
