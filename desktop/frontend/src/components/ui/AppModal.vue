<script setup lang="ts">
import { X } from 'lucide-vue-next'

interface Props {
  open: boolean
  title: string
  maxWidthClass?: string
}

withDefaults(defineProps<Props>(), {
  maxWidthClass: 'max-w-lg',
})

const emit = defineEmits<{
  close: []
}>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-stone-950/60 p-4 backdrop-blur-xs"
      role="dialog"
      aria-modal="true"
      @click.self="emit('close')"
    >
      <div
        :class="[
          'w-full rounded-2xl border border-stone-200 bg-white shadow-2xl dark:border-stone-800 dark:bg-stone-900',
          maxWidthClass,
        ]"
      >
        <div
          class="flex items-center justify-between border-b border-stone-200 px-5 py-4 dark:border-stone-800"
        >
          <h3 class="text-base font-semibold text-stone-900 dark:text-stone-100">
            {{ title }}
          </h3>
          <button
            type="button"
            class="rounded-lg p-1 text-stone-500 hover:bg-stone-100 hover:text-stone-800 dark:hover:bg-stone-800 dark:hover:text-stone-200 cursor-pointer"
            aria-label="Fechar"
            @click="emit('close')"
          >
            <X class="h-5 w-5" />
          </button>
        </div>
        <div class="p-5">
          <slot />
        </div>
      </div>
    </div>
  </Teleport>
</template>
