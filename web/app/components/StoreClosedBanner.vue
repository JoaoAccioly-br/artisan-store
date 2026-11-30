<script setup lang="ts">
import { Clock } from 'lucide-vue-next'

interface Props {
  isOpenNow: boolean
  allowScheduling: boolean
}

defineProps<Props>()
</script>

<template>
  <div
    v-if="!isOpenNow"
    role="status"
    data-testid="store-closed-banner"
    class="border-b border-caramel-500/30 bg-caramel-50 px-4 py-3 text-cacao-900"
  >
    <div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 sm:px-2">
      <div class="flex items-start gap-2.5 text-sm">
        <Clock class="mt-0.5 h-4 w-4 shrink-0 text-caramel-700" aria-hidden="true" />
        <p>
          <strong class="font-semibold">Loja fechada no momento.</strong>
          <span v-if="allowScheduling">
            Você pode montar sua sacola normalmente e agendar a entrega ou retirada para um horário
            futuro.
          </span>
          <span v-else>
            Novos pedidos imediatos estarão disponíveis no próximo horário de atendimento.
          </span>
        </p>
      </div>
      <NuxtLink
        v-if="allowScheduling"
        to="/cardapio"
        class="inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-4 py-2 text-xs font-semibold text-white transition hover:bg-caramel-700"
      >
        Agendar pedido
      </NuxtLink>
    </div>
  </div>
</template>
