<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{
  error: NuxtError
}>()

const isNotFound = computed(() => props.error.statusCode === 404)

function handleGoHome(): void {
  clearError({ redirect: '/' })
}
</script>

<template>
  <div
    class="flex min-h-screen flex-col items-center justify-center bg-linen-50 px-4 py-12 text-center text-cacao-900"
  >
    <div class="w-full max-w-md rounded-3xl border border-linen-200 bg-white p-8 shadow-sm">
      <p class="text-sm font-semibold tracking-wider text-caramel-700 uppercase">
        {{ isNotFound ? 'Erro 404' : `Erro ${error.statusCode || 500}` }}
      </p>
      <h1 class="mt-2 font-display text-3xl font-bold text-cacao-900">
        {{ isNotFound ? 'Página não encontrada' : 'Algo saiu do esperado' }}
      </h1>
      <p class="mt-3 text-sm leading-relaxed text-cacao-700">
        {{
          isNotFound
            ? 'O endereço que você acessou não existe ou foi movido. Explore nosso cardápio artesanal.'
            : error.message || 'Ocorreu uma falha temporária ao carregar esta página.'
        }}
      </p>
      <div class="mt-6 flex flex-col gap-3 sm:flex-row sm:justify-center">
        <button
          type="button"
          class="inline-flex min-h-11 items-center justify-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-caramel-700"
          @click="handleGoHome"
        >
          Voltar ao início
        </button>
        <NuxtLink
          to="/cardapio"
          class="inline-flex min-h-11 items-center justify-center rounded-xl border border-linen-300 bg-linen-50 px-5 py-2.5 text-sm font-semibold text-cacao-900 transition hover:bg-linen-100"
        >
          Ver cardápio
        </NuxtLink>
      </div>
    </div>
  </div>
</template>
