<script setup lang="ts">
import { computed } from 'vue'
import { digitsToCents, formatBRL } from '@/utils/format'

interface Props {
  modelValue: number
  label?: string
  error?: string
  disabled?: boolean
  id?: string
}

const props = withDefaults(defineProps<Props>(), {
  label: '',
  error: '',
  disabled: false,
  id: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [cents: number]
}>()

const formattedValue = computed(() => formatBRL(props.modelValue))

function handleInput(event: Event): void {
  const target = event.target as HTMLInputElement
  const cents = digitsToCents(target.value)
  target.value = formatBRL(cents)
  emit('update:modelValue', cents)
}
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label
      v-if="label"
      :for="id"
      class="text-xs font-semibold tracking-wide text-stone-700 dark:text-stone-300"
    >
      {{ label }}
    </label>
    <input
      :id="id"
      type="text"
      inputmode="numeric"
      :value="formattedValue"
      :disabled="disabled"
      :class="[
        'h-10 w-full rounded-lg border bg-white px-3 text-sm font-medium tabular-nums text-stone-900 transition-colors focus:outline-none focus:ring-2 dark:bg-stone-900 dark:text-stone-100 disabled:opacity-60',
        error
          ? 'border-rose-500 focus:ring-rose-500/30'
          : 'border-stone-300 focus:border-amber-600 focus:ring-amber-600/20 dark:border-stone-700',
      ]"
      @input="handleInput"
    />
    <p v-if="error" class="text-xs text-rose-600 dark:text-rose-400">
      {{ error }}
    </p>
  </div>
</template>
