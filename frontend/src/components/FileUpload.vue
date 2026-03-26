<script setup lang="ts">
import { ref } from 'vue'
import axios from 'axios'
import { UButton, UDropzone } from '@/ui'
import { useCoursesStore } from '@/stores/courses'

const emit = defineEmits<{ done: []; cancel: [] }>()
const store = useCoursesStore()
const uploading = ref(false)
const err = ref('')

function formatUploadError(e: unknown): string {
  if (axios.isAxiosError(e)) {
    const d = e.response?.data
    if (d && typeof d === 'object' && 'error' in d) {
      return String((d as { error: string }).error)
    }
    if (typeof d === 'string') {
      try {
        const j = JSON.parse(d) as { error?: string }
        if (j.error) return j.error
      } catch {
        if (d.length < 200) return d
      }
    }
    if (e.response?.status === 401) return 'Not logged in — sign in again.'
    if (e.code === 'ECONNABORTED') return 'Upload timed out.'
    if (e.message) return e.message
  }
  return 'Upload failed'
}

async function onFile(file: File) {
  err.value = ''
  uploading.value = true
  try {
    await store.upload(file)
    emit('done')
  } catch (e: unknown) {
    err.value = formatUploadError(e)
    console.error(e)
  } finally {
    uploading.value = false
  }
}
</script>

<template>
  <div class="space-y-4">
    <UDropzone @select="onFile" />
    <p v-if="err" class="text-center text-sm text-red-500">{{ err }}</p>
    <div class="flex justify-end gap-2">
      <UButton variant="ghost" :disabled="uploading" @click="emit('cancel')">Cancel</UButton>
      <UButton v-if="uploading" :loading="true">Uploading…</UButton>
    </div>
  </div>
</template>
