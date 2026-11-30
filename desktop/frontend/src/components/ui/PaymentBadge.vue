<script setup lang="ts">
import { computed } from 'vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import type { PaymentMethod, PaymentStatus } from '@/api/bridge'
import { formatBRL, paymentMethodLabel, paymentStatusLabel } from '@/utils/format'

const props = defineProps<{
  method: PaymentMethod | string
  status: PaymentStatus | string
  changeForCents?: number | null
}>()

const tone = computed(() => {
  switch (props.status) {
    case 'pago':
      return 'emerald'
    case 'pendente':
      return 'amber'
    case 'expirado':
    case 'reembolsado':
      return 'rose'
    default:
      return 'neutral'
  }
})

const label = computed(() => {
  const base = `${paymentMethodLabel(props.method)} • ${paymentStatusLabel(props.status)}`
  if (props.changeForCents && props.changeForCents > 0) {
    return `${base} (Troco p/ ${formatBRL(props.changeForCents)})`
  }
  return base
})
</script>

<template>
  <AppBadge :tone="tone">
    {{ label }}
  </AppBadge>
</template>
