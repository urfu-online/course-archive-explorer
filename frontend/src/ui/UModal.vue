<script setup lang="ts">
defineProps<{ open: boolean; title?: string; size?: 'sm' | 'lg' | '2xl' | '3xl' | '4xl' }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      role="dialog"
      @click.self="emit('close')"
    >
      <div
        class="max-h-[90vh] w-full overflow-auto rounded-xl bg-white p-6 shadow-xl dark:bg-slate-900"
        :class="{
          'max-w-sm': size === 'sm',
          'max-w-lg': !size || size === 'lg',
          'max-w-2xl': size === '2xl',
          'max-w-3xl': size === '3xl',
          'max-w-4xl': size === '4xl',
        }"
      >
        <div v-if="title" class="mb-4 text-lg font-semibold text-ink">{{ title }}</div>
        <slot />
      </div>
    </div>
  </Teleport>
</template>
