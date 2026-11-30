<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  tone?: 'neutral' | 'amber' | 'sky' | 'emerald' | 'rose' | 'purple'
}

const props = withDefaults(defineProps<Props>(), {
  tone: 'neutral',
})

const toneClass = computed(() => {
  const tones: Record<NonNullable<Props['tone']>, string> = {
    neutral: 'bg-stone-200/80 text-stone-800 dark:bg-stone-800 dark:text-stone-200',
    amber: 'bg-amber-100 text-amber-900 dark:bg-amber-950/80 dark:text-amber-200',
    sky: 'bg-sky-100 text-sky-900 dark:bg-sky-950/80 dark:text-sky-200',
    emerald: 'bg-emerald-100 text-emerald-900 dark:bg-emerald-950/80 dark:text-emerald-200',
    rose: 'bg-rose-100 text-rose-900 dark:bg-rose-950/80 dark:text-rose-200',
    purple: 'bg-purple-100 text-purple-900 dark:bg-purple-950/80 dark:text-purple-200',
  }
  return tones[props.tone]
})
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
      toneClass,
    ]"
  >
    <slot />
  </span>
</template>
