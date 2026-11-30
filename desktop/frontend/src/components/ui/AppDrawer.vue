<script setup lang="ts">
import { X } from 'lucide-vue-next'

interface Props {
  open: boolean
  title: string
  subtitle?: string
}

withDefaults(defineProps<Props>(), {
  subtitle: '',
})

const emit = defineEmits<{
  close: []
}>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-40 flex justify-end bg-stone-950/50 backdrop-blur-xs"
      role="dialog"
      aria-modal="true"
      @click.self="emit('close')"
    >
      <aside
        class="flex h-full w-full max-w-xl flex-col border-l border-stone-200 bg-white shadow-2xl dark:border-stone-800 dark:bg-stone-900"
      >
        <header
          class="flex items-start justify-between border-b border-stone-200 px-6 py-4 dark:border-stone-800"
        >
          <div>
            <h2 class="text-lg font-bold text-stone-900 dark:text-stone-100">
              {{ title }}
            </h2>
            <p v-if="subtitle" class="mt-0.5 text-xs text-stone-500 dark:text-stone-400">
              {{ subtitle }}
            </p>
          </div>
          <button
            type="button"
            class="rounded-lg p-1.5 text-stone-500 hover:bg-stone-100 hover:text-stone-800 dark:hover:bg-stone-800 dark:hover:text-stone-200 cursor-pointer"
            aria-label="Fechar painel"
            @click="emit('close')"
          >
            <X class="h-5 w-5" />
          </button>
        </header>
        <div class="flex-1 overflow-y-auto px-6 py-5">
          <slot />
        </div>
        <footer
          v-if="$slots.footer"
          class="border-t border-stone-200 bg-stone-50/70 px-6 py-4 dark:border-stone-800 dark:bg-stone-950/40"
        >
          <slot name="footer" />
        </footer>
      </aside>
    </div>
  </Teleport>
</template>
