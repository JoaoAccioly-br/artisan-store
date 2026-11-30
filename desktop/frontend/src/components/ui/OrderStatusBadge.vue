<script setup lang="ts">
import { computed } from 'vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import type { OrderStatus } from '@/api/bridge'
import { orderStatusLabel } from '@/utils/format'

const props = defineProps<{
  status: OrderStatus | string
}>()

const tone = computed(() => {
  switch (props.status) {
    case 'novo':
      return 'amber'
    case 'confirmado':
      return 'sky'
    case 'em_preparo':
      return 'purple'
    case 'pronto':
      return 'emerald'
    case 'saiu_para_entrega':
      return 'sky'
    case 'entregue':
    case 'retirado':
      return 'emerald'
    case 'cancelado':
      return 'rose'
    default:
      return 'neutral'
  }
})
</script>

<template>
  <AppBadge :tone="tone">
    {{ orderStatusLabel(status) }}
  </AppBadge>
</template>
