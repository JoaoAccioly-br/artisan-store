<script setup lang="ts">
interface Props {
  modelValue: string
  label?: string
  placeholder?: string
  type?: string
  error?: string
  disabled?: boolean
  id?: string
  autocomplete?: string
}

withDefaults(defineProps<Props>(), {
  label: '',
  placeholder: '',
  type: 'text',
  error: '',
  disabled: false,
  id: undefined,
  autocomplete: undefined,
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
    <input
      :id="id"
      :type="type"
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :autocomplete="autocomplete"
      :class="[
        'h-10 w-full rounded-lg border bg-white px-3 text-sm text-stone-900 placeholder:text-stone-400 transition-colors focus:outline-none focus:ring-2 dark:bg-stone-900 dark:text-stone-100 dark:placeholder:text-stone-500 disabled:opacity-60',
        error
          ? 'border-rose-500 focus:ring-rose-500/30'
          : 'border-stone-300 focus:border-amber-600 focus:ring-amber-600/20 dark:border-stone-700',
      ]"
      @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
    <p v-if="error" class="text-xs text-rose-600 dark:text-rose-400">
      {{ error }}
    </p>
  </div>
</template>
