<script setup lang="ts">
defineProps<{
  variant?: 'primary' | 'secondary' | 'ghost'
  size?: 'sm' | 'md' | 'lg'
  loading?: boolean
  type?: 'button' | 'submit'
}>()
</script>

<template>
  <button
    :type="type ?? 'button'"
    class="inline-flex items-center justify-center gap-2 rounded-lg font-medium transition-colors disabled:opacity-50"
    :class="[
      size === 'sm' ? 'px-3 py-1.5 text-sm' : size === 'lg' ? 'px-6 py-3 text-lg' : 'px-4 py-2 text-sm',
      variant === 'secondary'
        ? 'bg-surface-muted text-ink border border-slate-300 dark:border-slate-600 hover:bg-slate-200/80 dark:hover:bg-slate-700'
        : variant === 'ghost'
          ? 'text-ink-muted hover:bg-surface-muted'
          : 'bg-brand text-white hover:bg-brand-hover',
    ]"
  >
    <span v-if="loading" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent" />
    <slot />
  </button>
</template>
