<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { TrashIcon, ListBulletIcon, FolderOpenIcon } from '@heroicons/vue/24/outline'
import AppHeader from '@/components/AppHeader.vue'
import CourseTree from '@/components/CourseTree.vue'
import ExportPanel from '@/components/ExportPanel.vue'
import VideoPlayer from '@/components/VideoPlayer.vue'
import HtmlPreview from '@/components/HtmlPreview.vue'
import StaticBrowser from '@/components/StaticBrowser.vue'
import { UButton, UModal, USpinner } from '@/ui'
import { useCoursesStore } from '@/stores/courses'
import { api } from '@/api/client'

const route = useRoute()
const router = useRouter()
const store = useCoursesStore()
const selectedIds = ref(new Set<string>())
const deleteOpen = ref(false)
const deleting = ref(false)
const leftTab = ref<'structure' | 'static'>('structure')

// Preview state
interface PreviewData {
  type: string
  label?: string
  content?: string
  video_url?: string
  edx_video_id?: string
}
const previewOpen = ref(false)
const previewLoading = ref(false)
const previewData = ref<PreviewData | null>(null)
const previewError = ref('')

function onSelectIds(s: Set<string>) {
  selectedIds.value = s
}

async function confirmDelete() {
  deleting.value = true
  try {
    await store.remove(Number(route.params.id))
    router.push('/courses')
  } finally {
    deleting.value = false
    deleteOpen.value = false
  }
}

async function onPreview(componentId: string) {
  previewData.value = null
  previewError.value = ''
  previewOpen.value = true
  previewLoading.value = true
  try {
    const { data } = await api.get<PreviewData>(
      `/courses/${route.params.id}/preview/${componentId}`,
    )
    previewData.value = data
  } catch {
    previewError.value = 'Could not load preview.'
  } finally {
    previewLoading.value = false
  }
}

onMounted(async () => {
  const id = Number(route.params.id)
  await store.fetchOne(id)
})
</script>

<template>
  <div class="min-h-screen bg-surface">
    <AppHeader />
    <main class="mx-auto max-w-6xl px-4 py-8">
      <USpinner v-if="store.loading && !store.current" class="mx-auto" />
      <template v-else-if="store.current">
        <div class="mb-6 flex items-start justify-between gap-4">
          <div>
            <h1 class="text-2xl font-bold text-ink">{{ store.current.display_name }}</h1>
            <p class="text-sm text-ink-muted">
              {{ store.current.org }} / {{ store.current.course_id }}
            </p>
          </div>
          <button
            type="button"
            class="flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-2 text-sm text-red-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20"
            @click="deleteOpen = true"
          >
            <TrashIcon class="h-4 w-4" />
            Delete
          </button>
        </div>
        <div class="grid gap-8 lg:grid-cols-3">
          <div class="lg:col-span-2">
            <!-- Tab switcher -->
            <div class="mb-2 flex gap-1 rounded-lg border border-slate-200 p-1 dark:border-slate-700 w-fit">
              <button
                type="button"
                class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                :class="leftTab === 'structure' ? 'bg-brand text-white' : 'text-ink-muted hover:bg-surface-muted hover:text-ink'"
                @click="leftTab = 'structure'"
              >
                <ListBulletIcon class="h-4 w-4" />
                Structure
              </button>
              <button
                type="button"
                class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                :class="leftTab === 'static' ? 'bg-brand text-white' : 'text-ink-muted hover:bg-surface-muted hover:text-ink'"
                @click="leftTab = 'static'"
              >
                <FolderOpenIcon class="h-4 w-4" />
                Static files
              </button>
            </div>

            <CourseTree
              v-if="leftTab === 'structure'"
              :course="store.current"
              :selected-ids="selectedIds"
              @update:selected-ids="onSelectIds"
              @preview="onPreview"
            />
            <StaticBrowser
              v-else
              :course-id="Number(route.params.id)"
            />
          </div>
          <div>
            <h2 class="mb-2 font-semibold text-ink">Export</h2>
            <ExportPanel
              :course-id="Number(route.params.id)"
              :selected-ids="selectedIds"
              :flat="(store.current.course as { flat?: { id: string; type: string; subtitle_rel?: string }[] })?.flat"
              @update:selected-ids="onSelectIds"
            />
          </div>
        </div>
      </template>
    </main>

    <!-- Delete confirmation modal -->
    <UModal :open="deleteOpen" title="Delete course" @close="deleteOpen = false">
      <div class="space-y-4">
        <p class="text-sm text-ink-muted">
          Are you sure you want to delete
          <span class="font-semibold text-ink">{{ store.current?.display_name }}</span>?
          This cannot be undone — the course archive and all parsed data will be removed.
        </p>
        <div class="flex justify-end gap-2">
          <UButton variant="ghost" :disabled="deleting" @click="deleteOpen = false">Cancel</UButton>
          <UButton
            class="!bg-red-600 hover:!bg-red-700"
            :loading="deleting"
            @click="confirmDelete"
          >
            Delete
          </UButton>
        </div>
      </div>
    </UModal>

    <!-- Preview modal -->
    <UModal :open="previewOpen" :title="previewData?.label || 'Preview'" size="3xl" @close="previewOpen = false">
      <div class="min-h-[100px]">
        <USpinner v-if="previewLoading" class="mx-auto mt-6" />
        <p v-else-if="previewError" class="text-sm text-red-500">{{ previewError }}</p>
        <template v-else-if="previewData">
          <!-- Video -->
          <template v-if="previewData.type === 'video'">
            <VideoPlayer :video-url="previewData.video_url" :edx-video-id="previewData.edx_video_id" :label="previewData.label" />
          </template>
          <!-- HTML -->
          <template v-else-if="previewData.type === 'html'">
            <HtmlPreview :content="previewData.content ?? ''" />
          </template>
          <!-- Problem (XML) -->
          <template v-else-if="previewData.type === 'problem'">
            <pre class="overflow-auto rounded-lg bg-slate-100 p-4 text-xs text-ink dark:bg-slate-800">{{ previewData.content }}</pre>
          </template>
          <!-- Fallback -->
          <template v-else>
            <p class="text-sm text-ink-muted">{{ previewData.content }}</p>
          </template>
        </template>
      </div>
    </UModal>
  </div>
</template>
