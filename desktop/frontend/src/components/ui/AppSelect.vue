<script setup lang="ts">
export interface SelectOption {
  value: string
  label: string
}

interface Props {
  modelValue: string
  options: SelectOption[]
  label?: string
  error?: string
  disabled?: boolean
  id?: string
}

withDefaults(defineProps<Props>(), {
  label: '',
  error: '',
  disabled: false,
  id: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()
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
    <select
      :id="id"
      :value="modelValue"
      :disabled="disabled"
      :class="[
        'h-10 w-full rounded-lg border bg-white px-3 text-sm text-stone-900 transition-colors focus:outline-none focus:ring-2 dark:bg-stone-900 dark:text-stone-100 disabled:opacity-60',
        error
          ? 'border-rose-500 focus:ring-rose-500/30'
          : 'border-stone-300 focus:border-amber-600 focus:ring-amber-600/20 dark:border-stone-700',
      ]"
      @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
    >
      <option v-for="opt in options" :key="opt.value" :value="opt.value">
        {{ opt.label }}
      </option>
    </select>
    <p v-if="error" class="text-xs text-rose-600 dark:text-rose-400">
      {{ error }}
    </p>
  </div>
</template>
