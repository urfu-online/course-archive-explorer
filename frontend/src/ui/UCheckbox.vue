<script setup lang="ts">
defineProps<{
  modelValue: boolean | 'indeterminate'
  label?: string
  disabled?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()

function onChange(e: Event) {
  emit('update:modelValue', (e.target as HTMLInputElement).checked)
}
</script>

<template>
  <label class="inline-flex cursor-pointer items-center gap-2 select-none" :class="{ 'opacity-50': disabled }">
    <input
      type="checkbox"
      class="h-4 w-4 rounded border-slate-400 text-brand focus:ring-brand"
      :checked="modelValue === true"
      :indeterminate="modelValue === 'indeterminate'"
      :disabled="disabled"
      @change="onChange"
    />
    <span v-if="label" class="text-sm text-ink">{{ label }}</span>
    <slot />
  </label>
</template>
