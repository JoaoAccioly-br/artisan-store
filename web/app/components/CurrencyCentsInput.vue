<script setup lang="ts">
import { computed } from 'vue'
import { digitsToCents, formatBRL } from '~/utils/format'

interface Props {
  modelValue: number | null
  label?: string
  error?: string
  disabled?: boolean
  id?: string
  placeholder?: string
  allowEmpty?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  label: '',
  error: '',
  disabled: false,
  id: 'currency-cents-input',
  placeholder: 'R$ 0,00',
  allowEmpty: true,
})

const emit = defineEmits<{
  'update:modelValue': [cents: number | null]
}>()

const displayValue = computed(() => {
  if (props.modelValue === null) return ''
  return formatBRL(props.modelValue)
})

function handleInput(event: Event): void {
  const target = event.target as HTMLInputElement
  const rawDigits = target.value.replace(/\D/g, '')
  if (!rawDigits && props.allowEmpty) {
    target.value = ''
    emit('update:modelValue', null)
    return
  }

  const cents = digitsToCents(rawDigits)
  target.value = formatBRL(cents)
  emit('update:modelValue', cents)
}
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label v-if="label" :for="id" class="text-sm font-semibold text-cacao-900">
      {{ label }}
    </label>
    <input
      :id="id"
      type="text"
      inputmode="numeric"
      :value="displayValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :aria-invalid="Boolean(error)"
      :aria-describedby="error ? `${id}-error` : undefined"
      class="min-h-11 w-full rounded-xl border bg-white px-3.5 py-2.5 text-sm font-medium tabular-nums text-cacao-900 transition focus:outline-none disabled:cursor-not-allowed disabled:opacity-60"
      :class="
        error
          ? 'border-rose-600 focus:border-rose-700'
          : 'border-linen-300 focus:border-caramel-600'
      "
      @input="handleInput"
    />
    <p v-if="error" :id="`${id}-error`" class="text-xs font-medium text-rose-700" role="alert">
      {{ error }}
    </p>
  </div>
</template>
