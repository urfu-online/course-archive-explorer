<script setup lang="ts">
import { ref } from 'vue'

const emit = defineEmits<{ select: [file: File] }>()
const active = ref(false)
const input = ref<HTMLInputElement | null>(null)

function onDrop(e: DragEvent) {
  active.value = false
  const f = e.dataTransfer?.files?.[0]
  if (f) emit('select', f)
}

function onFile(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (f) emit('select', f)
}
</script>

<template>
  <div
    class="flex cursor-pointer flex-col items-center justify-center rounded-xl border-2 border-dashed border-slate-300 bg-surface-muted/50 p-10 transition-colors hover:border-brand dark:border-slate-600"
    :class="{ 'border-brand bg-brand/5': active }"
    @dragenter.prevent="active = true"
    @dragleave.prevent="active = false"
    @dragover.prevent
    @drop.prevent="onDrop"
    @click="input?.click()"
  >
    <input ref="input" type="file" accept=".zip,.tar.gz,.tgz" class="hidden" @change="onFile" />
    <p class="text-center text-sm text-ink-muted">
      <slot>Drop OLX archive (.zip or .tar.gz) or click to browse</slot>
    </p>
  </div>
</template>
