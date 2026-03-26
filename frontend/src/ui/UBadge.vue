<script setup lang="ts">
defineProps<{
  variant?: 'default' | 'video' | 'html' | 'problem' | 'asset'
}>()
</script>

<template>
  <span
    class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium"
    :class="{
      'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300': variant === 'default' || !variant,
      'bg-blue-100 text-blue-800 dark:bg-blue-900/50 dark:text-blue-200': variant === 'video',
      'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200': variant === 'html',
      'bg-amber-100 text-amber-900 dark:bg-amber-900/50 dark:text-amber-100': variant === 'problem',
      'bg-violet-100 text-violet-800 dark:bg-violet-900/50 dark:text-violet-200': variant === 'asset',
    }"
  >
    <slot />
  </span>
</template>
