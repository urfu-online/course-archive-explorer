<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  PhotoIcon,
  DocumentTextIcon,
  DocumentIcon,
  ArrowDownTrayIcon,
  EyeIcon,
} from '@heroicons/vue/24/outline'
import { UModal, USpinner } from '@/ui'
import { api } from '@/api/client'

const props = defineProps<{ courseId: number }>()

interface StaticFile {
  path: string   // e.g. "static/foo.png"
  name: string
  size: number
  is_image: boolean
  is_text: boolean
}

const files = ref<StaticFile[]>([])
const loading = ref(true)
const error = ref('')

// Preview modal
const previewOpen = ref(false)
const previewFile = ref<StaticFile | null>(null)
const previewSrc = ref('')   // blob URL (image) or text content
const previewLoading = ref(false)
let currentBlobUrl: string | null = null  // track for revocation

onMounted(async () => {
  try {
    const { data } = await api.get<{ files: StaticFile[] }>(
      `/courses/${props.courseId}/static`,
    )
    files.value = data.files ?? []
  } catch {
    error.value = 'Could not load static files.'
  } finally {
    loading.value = false
  }
})

// Group files by subdirectory under static/
const grouped = computed(() => {
  const map = new Map<string, StaticFile[]>()
  for (const f of files.value) {
    const parts = f.path.replace(/^static\//, '').split('/')
    const dir = parts.length > 1 ? parts.slice(0, -1).join('/') : ''
    if (!map.has(dir)) map.set(dir, [])
    map.get(dir)!.push(f)
  }
  return map
})

function fileUrl(f: StaticFile): string {
  return `/courses/${props.courseId}/static/${f.path.replace(/^static\//, '')}`
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

async function downloadFile(f: StaticFile) {
  const res = await api.get(fileUrl(f), { responseType: 'blob' })
  const url = URL.createObjectURL(res.data as Blob)
  const a = document.createElement('a')
  a.href = url
  a.download = f.name
  a.click()
  URL.revokeObjectURL(url)
}

async function openPreview(f: StaticFile) {
  // Revoke previous blob URL if any
  if (currentBlobUrl) {
    URL.revokeObjectURL(currentBlobUrl)
    currentBlobUrl = null
  }
  previewFile.value = f
  previewSrc.value = ''
  previewOpen.value = true
  previewLoading.value = true
  try {
    if (f.is_image) {
      const res = await api.get(fileUrl(f), { responseType: 'blob' })
      const blobUrl = URL.createObjectURL(res.data as Blob)
      currentBlobUrl = blobUrl
      previewSrc.value = blobUrl
    } else {
      const { data } = await api.get<string>(fileUrl(f), { responseType: 'text' })
      previewSrc.value = data as string
    }
  } catch {
    previewSrc.value = 'Could not load file content.'
  } finally {
    previewLoading.value = false
  }
}

function closePreview() {
  previewOpen.value = false
  if (currentBlobUrl) {
    URL.revokeObjectURL(currentBlobUrl)
    currentBlobUrl = null
  }
}
</script>

<template>
  <div
    class="rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-900/50"
  >
    <USpinner v-if="loading" class="mx-auto my-8" />
    <p v-else-if="error" class="text-sm text-red-500">{{ error }}</p>
    <p v-else-if="!files.length" class="text-sm text-ink-muted">No static files found.</p>

    <template v-else>
      <template v-for="[dir, dirFiles] in grouped" :key="dir">
        <!-- Subdirectory heading -->
        <p
          v-if="dir"
          class="mb-1 mt-4 text-xs font-semibold uppercase tracking-wide text-ink-muted first:mt-0"
        >
          {{ dir }}/
        </p>
        <div class="divide-y divide-slate-100 dark:divide-slate-800">
          <div
            v-for="f in dirFiles"
            :key="f.path"
            class="flex items-center gap-3 py-2"
          >
            <!-- Type icon -->
            <PhotoIcon v-if="f.is_image" class="h-5 w-5 shrink-0 text-violet-400" />
            <DocumentTextIcon v-else-if="f.is_text" class="h-5 w-5 shrink-0 text-blue-400" />
            <DocumentIcon v-else class="h-5 w-5 shrink-0 text-slate-400" />

            <!-- Name + size -->
            <span class="min-w-0 flex-1 truncate text-sm font-medium text-ink">{{ f.name }}</span>
            <span class="shrink-0 text-xs text-ink-muted">{{ formatSize(f.size) }}</span>

            <!-- Actions -->
            <div class="flex shrink-0 items-center gap-1">
              <!-- Preview (images and text) -->
              <button
                v-if="f.is_image || f.is_text"
                type="button"
                class="rounded p-1 text-ink-muted hover:bg-surface-muted hover:text-ink"
                title="Preview"
                @click="openPreview(f)"
              >
                <EyeIcon class="h-4 w-4" />
              </button>
              <!-- Download via axios (adds JWT header) -->
              <button
                type="button"
                class="rounded p-1 text-ink-muted hover:bg-surface-muted hover:text-ink"
                title="Download"
                @click="downloadFile(f)"
              >
                <ArrowDownTrayIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      </template>
    </template>
  </div>

  <!-- Preview modal -->
  <UModal
    :open="previewOpen"
    :title="previewFile?.name"
    size="3xl"
    @close="closePreview"
  >
    <div class="min-h-[80px]">
      <USpinner v-if="previewLoading" class="mx-auto mt-6" />
      <template v-else-if="previewFile">
        <!-- Image -->
        <img
          v-if="previewFile.is_image"
          :src="previewSrc"
          :alt="previewFile.name"
          class="mx-auto max-h-[70vh] rounded-lg object-contain"
        />
        <!-- Text / code -->
        <pre
          v-else
          class="overflow-auto rounded-lg bg-slate-100 p-4 text-xs leading-relaxed text-ink dark:bg-slate-800"
          style="max-height: 70vh"
        >{{ previewSrc }}</pre>
      </template>
    </div>
  </UModal>
</template>
