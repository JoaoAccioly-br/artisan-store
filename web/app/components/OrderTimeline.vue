<script setup lang="ts">
import { computed } from 'vue'
import { Check, CircleX } from 'lucide-vue-next'
import type { OrderStatus, OrderType } from '~/utils/format'
import { orderStatusLabel } from '~/utils/format'

interface Props {
  status: OrderStatus
  orderType: OrderType
  cancellationReason?: string
}

const props = withDefaults(defineProps<Props>(), {
  cancellationReason: '',
})

const steps = computed<OrderStatus[]>(() => {
  if (props.orderType === 'retirada') {
    return ['novo', 'confirmado', 'em_preparo', 'pronto', 'retirado']
  }
  return ['novo', 'confirmado', 'em_preparo', 'pronto', 'saiu_para_entrega', 'entregue']
})

const activeIndex = computed(() => steps.value.indexOf(props.status))
</script>

<template>
  <div data-testid="order-timeline">
    <div
      v-if="status === 'cancelado'"
      role="status"
      class="flex items-start gap-3 rounded-2xl border border-rose-200 bg-rose-50 p-4 text-rose-900"
    >
      <CircleX class="mt-0.5 h-5 w-5 shrink-0 text-rose-700" aria-hidden="true" />
      <div>
        <p class="font-semibold">Pedido cancelado</p>
        <p v-if="cancellationReason" class="mt-1 text-sm text-rose-800">
          Motivo: {{ cancellationReason }}
        </p>
      </div>
    </div>

    <ol v-else aria-label="Progresso do pedido" class="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
      <li
        v-for="(step, idx) in steps"
        :key="step"
        :aria-current="step === status ? 'step' : undefined"
        class="flex items-center gap-3 rounded-2xl border px-3.5 py-3 transition"
        :class="
          idx <= activeIndex
            ? 'border-pistachio-700/30 bg-pistachio-50 text-cacao-900'
            : 'border-linen-200 bg-white text-cacao-600'
        "
      >
        <span
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-bold"
          :class="
            idx <= activeIndex
              ? 'bg-pistachio-700 text-white'
              : 'border border-linen-300 bg-linen-50 text-cacao-600'
          "
        >
          <Check v-if="idx < activeIndex || step === status" class="h-4 w-4" aria-hidden="true" />
          <span v-else>{{ idx + 1 }}</span>
        </span>
        <span class="text-xs font-semibold" :class="step === status ? 'text-cacao-900' : ''">
          {{ orderStatusLabel(step) }}
        </span>
      </li>
    </ol>
  </div>
</template>
