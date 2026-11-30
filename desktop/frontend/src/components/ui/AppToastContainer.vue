<script setup lang="ts">
import { CheckCircle2, AlertTriangle, Info, XCircle, X } from 'lucide-vue-next'
import { useUIStore } from '@/stores/ui'

const ui = useUIStore()

function iconFor(type: 'success' | 'error' | 'warning' | 'info') {
  switch (type) {
    case 'success':
      return CheckCircle2
    case 'error':
      return XCircle
    case 'warning':
      return AlertTriangle
    default:
      return Info
  }
}

function colorClasses(type: 'success' | 'error' | 'warning' | 'info'): string {
  switch (type) {
    case 'success':
      return 'border-emerald-300 bg-emerald-50 text-emerald-950 dark:border-emerald-800 dark:bg-emerald-950/90 dark:text-emerald-100'
    case 'error':
      return 'border-rose-300 bg-rose-50 text-rose-950 dark:border-rose-800 dark:bg-rose-950/90 dark:text-rose-100'
    case 'warning':
      return 'border-amber-300 bg-amber-50 text-amber-950 dark:border-amber-800 dark:bg-amber-950/90 dark:text-amber-100'
    default:
      return 'border-stone-300 bg-white text-stone-900 dark:border-stone-700 dark:bg-stone-900 dark:text-stone-100'
  }
}
</script>

<template>
  <div
    class="pointer-events-none fixed right-4 bottom-4 z-50 flex w-88 max-w-[calc(100vw-2rem)] flex-col gap-2"
    aria-live="polite"
  >
    <div
      v-for="toast in ui.toasts"
      :key="toast.id"
      :class="[
        'pointer-events-auto flex items-start gap-3 rounded-xl border p-3.5 shadow-lg transition-all',
        colorClasses(toast.type),
      ]"
    >
      <component :is="iconFor(toast.type)" class="mt-0.5 h-4 w-4 shrink-0" />
      <div class="min-w-0 flex-1">
        <p class="text-sm font-semibold leading-tight">{{ toast.title }}</p>
        <p v-if="toast.message" class="mt-1 text-xs opacity-85">{{ toast.message }}</p>
      </div>
      <button
        type="button"
        class="rounded p-0.5 opacity-60 hover:opacity-100 cursor-pointer"
        aria-label="Dispensar aviso"
        @click="ui.dismissToast(toast.id)"
      >
        <X class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>
