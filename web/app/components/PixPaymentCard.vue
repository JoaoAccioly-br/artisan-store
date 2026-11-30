<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import QRCode from 'qrcode'
import { Check, Clock, Copy, QrCode } from 'lucide-vue-next'
import { formatBRL } from '~/utils/format'

interface Props {
  qrCodePayload: string
  amountCents: number
  expiresAt?: string | null
  txid?: string | null
  paymentStatus?: string
}

const props = withDefaults(defineProps<Props>(), {
  expiresAt: null,
  txid: null,
  paymentStatus: 'pendente',
})

const emit = defineEmits<{
  expired: []
}>()

const svgMarkup = ref('')
const qrError = ref('')
const copied = ref(false)
const remainingSeconds = ref<number | null>(null)
const hasEmittedExpired = ref(false)

let copyTimer: ReturnType<typeof setTimeout> | null = null
let countdownTimer: ReturnType<typeof setInterval> | null = null

const isExpired = computed(() => remainingSeconds.value !== null && remainingSeconds.value <= 0)

const formattedCountdown = computed(() => {
  if (remainingSeconds.value === null) return null
  const secs = Math.max(0, remainingSeconds.value)
  const minutes = Math.floor(secs / 60)
  const remainder = secs % 60
  return `${String(minutes).padStart(2, '0')}:${String(remainder).padStart(2, '0')}`
})

async function renderQrSvg(payload: string): Promise<void> {
  if (!payload.trim()) {
    svgMarkup.value = ''
    return
  }

  qrError.value = ''
  try {
    svgMarkup.value = await QRCode.toString(payload, {
      type: 'svg',
      margin: 1,
      width: 220,
      color: {
        dark: '#2C1E1A',
        light: '#FFFFFF',
      },
    })
  } catch {
    qrError.value = 'Não foi possível renderizar o QR Code. Use o código Copia e Cola abaixo.'
    svgMarkup.value = ''
  }
}

function updateRemaining(): void {
  if (!props.expiresAt) {
    remainingSeconds.value = null
    return
  }

  const expiresMs = new Date(props.expiresAt).getTime()
  if (Number.isNaN(expiresMs)) {
    remainingSeconds.value = null
    return
  }

  const secs = Math.max(0, Math.floor((expiresMs - Date.now()) / 1000))
  remainingSeconds.value = secs

  if (secs <= 0 && !hasEmittedExpired.value) {
    hasEmittedExpired.value = true
    emit('expired')
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
  }
}

function startCountdown(): void {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
  hasEmittedExpired.value = false
  updateRemaining()

  if (props.expiresAt && (remainingSeconds.value ?? 0) > 0) {
    countdownTimer = setInterval(updateRemaining, 1000)
  }
}

async function copyPixCode(): Promise<void> {
  const code = props.qrCodePayload
  if (!code) return

  try {
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(code)
    } else if (typeof document !== 'undefined') {
      const textarea = document.createElement('textarea')
      textarea.value = code
      textarea.setAttribute('readonly', '')
      textarea.style.position = 'absolute'
      textarea.style.left = '-9999px'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copied.value = false
    }, 2500)
  } catch {
    copied.value = false
  }
}

watch(
  () => props.qrCodePayload,
  (next) => {
    void renderQrSvg(next)
  },
  { immediate: true },
)

watch(
  () => props.expiresAt,
  () => {
    startCountdown()
  },
)

onMounted(() => {
  startCountdown()
})

onUnmounted(() => {
  if (countdownTimer) clearInterval(countdownTimer)
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<template>
  <section
    aria-labelledby="pix-card-title"
    class="rounded-3xl border border-caramel-500/30 bg-white p-5 shadow-sm sm:p-6"
    data-testid="pix-payment-card"
  >
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5">
        <div
          class="flex h-10 w-10 items-center justify-center rounded-2xl bg-caramel-100 text-caramel-800"
        >
          <QrCode class="h-5 w-5" aria-hidden="true" />
        </div>
        <div>
          <h2 id="pix-card-title" class="font-display text-lg font-bold text-cacao-900">
            Pague com Pix
          </h2>
          <p class="text-xs text-cacao-700">
            Valor total:
            <strong class="tabular-nums text-cacao-900">{{ formatBRL(amountCents) }}</strong>
          </p>
        </div>
      </div>

      <div
        v-if="formattedCountdown !== null"
        class="inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold tabular-nums"
        :class="isExpired ? 'bg-rose-100 text-rose-800' : 'bg-caramel-100 text-caramel-800'"
        data-testid="pix-countdown"
      >
        <Clock class="h-3.5 w-3.5" aria-hidden="true" />
        <span v-if="isExpired">Reserva expirada (00:00)</span>
        <span v-else>Expira em {{ formattedCountdown }}</span>
      </div>
    </div>

    <div class="mt-5 flex flex-col items-center gap-4 sm:flex-row sm:items-start">
      <div
        class="flex h-56 w-56 shrink-0 items-center justify-center rounded-2xl border border-linen-200 bg-white p-3"
      >
        <div
          v-if="svgMarkup"
          role="img"
          aria-label="QR Code Pix para pagamento"
          class="h-full w-full [&>svg]:h-full [&>svg]:w-full"
          data-testid="pix-qr-svg"
        >
          <!-- eslint-disable-next-line vue/no-v-html -->
          <div class="h-full w-full [&>svg]:h-full [&>svg]:w-full" v-html="svgMarkup" />
        </div>
        <p v-else-if="qrError" class="text-center text-xs text-rose-700">
          {{ qrError }}
        </p>
        <p v-else class="text-xs text-cacao-600">Gerando QR Code...</p>
      </div>

      <div class="min-w-0 flex-1 space-y-3">
        <p class="text-sm leading-relaxed text-cacao-700">
          Abra o app do seu banco, escolha <strong>Pagar com Pix</strong> e aponte a câmera para o
          QR Code ou copie o código Pix Copia e Cola abaixo.
        </p>

        <div class="rounded-xl border border-linen-200 bg-linen-50 p-3">
          <p class="text-[11px] font-semibold tracking-wide text-cacao-600 uppercase">
            Pix Copia e Cola
          </p>
          <p
            class="mt-1 break-all font-mono text-xs text-cacao-900 select-all"
            data-testid="pix-payload-text"
          >
            {{ qrCodePayload }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-caramel-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-caramel-700"
            data-testid="copy-pix-button"
            @click="copyPixCode"
          >
            <Check v-if="copied" class="h-4 w-4" aria-hidden="true" />
            <Copy v-else class="h-4 w-4" aria-hidden="true" />
            <span>{{ copied ? 'Código Pix copiado!' : 'Copiar código Pix' }}</span>
          </button>

          <span v-if="txid" class="text-xs text-cacao-600">
            TXID: <span class="font-mono">{{ txid }}</span>
          </span>
        </div>

        <p aria-live="polite" class="sr-only">
          {{ copied ? 'Código Pix copiado para a área de transferência.' : '' }}
        </p>
      </div>
    </div>
  </section>
</template>
