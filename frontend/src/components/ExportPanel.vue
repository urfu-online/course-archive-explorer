<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { UButton, UCard, UCheckbox } from '@/ui'
import { api } from '@/api/client'

/** Minimal shape from API course.flat */
export interface FlatComp {
  id: string
  type: string
  subtitle_rel?: string
}

const props = defineProps<{
  courseId: number
  selectedIds: Set<string>
  flat?: FlatComp[]
}>()

const emit = defineEmits<{ 'update:selectedIds': [s: Set<string>] }>()

const categories = [
  { id: 'course_structure', label: 'Course structure (JSON)' },
  { id: 'video_urls', label: 'Video URLs (txt)' },
  { id: 'subtitles', label: 'Subtitles (.srt)' },
  { id: 'html_content', label: 'HTML lessons' },
  { id: 'problems', label: 'Problems / quizzes' },
  { id: 'images', label: 'Images from static/' },
  { id: 'static_assets', label: 'Other static files' },
] as const

const toggles = reactive<Record<string, boolean>>({})
categories.forEach((c) => {
  toggles[c.id] = false
})

const anyCat = computed(() => categories.some((c) => toggles[c.id]))

const selectedCount = computed(() => props.selectedIds.size)

function idsForCategory(catId: string): string[] {
  const flat = props.flat ?? []
  switch (catId) {
    case 'video_urls':
      return flat.filter((c) => c.type === 'video').map((c) => c.id)
    case 'subtitles':
      return flat.filter((c) => c.type === 'video' && !!c.subtitle_rel).map((c) => c.id)
    case 'html_content':
      return flat.filter((c) => c.type === 'html').map((c) => c.id)
    case 'problems':
      return flat.filter((c) => c.type === 'problem').map((c) => c.id)
    case 'course_structure':
    case 'images':
    case 'static_assets':
      return []
    default:
      return []
  }
}

function applyCategorySelection(catId: string, checked: boolean) {
  toggles[catId] = checked
  const ids = idsForCategory(catId)
  if (!ids.length) {
    return
  }
  const next = new Set(props.selectedIds)
  if (checked) {
    ids.forEach((id) => next.add(id))
  } else {
    ids.forEach((id) => next.delete(id))
  }
  emit('update:selectedIds', next)
}

const exporting = ref(false)

async function exportZip() {
  const cats = categories.filter((c) => toggles[c.id]).map((c) => c.id)
  if (!cats.length) return
  exporting.value = true
  try {
    const items = props.selectedIds.size ? [...props.selectedIds] : []
    const res = await api.post(
      `/courses/${props.courseId}/export`,
      { categories: cats, items },
      { responseType: 'blob' },
    )
    const cd = res.headers['content-disposition'] as string | undefined
    let name = 'export.zip'
    if (cd) {
      const m = /filename="([^"]+)"/.exec(cd)
      if (m) name = m[1]
    }
    const url = URL.createObjectURL(res.data)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    a.click()
    URL.revokeObjectURL(url)
  } finally {
    exporting.value = false
  }
}
</script>

<template>
  <UCard class="space-y-4">
    <p class="text-sm text-ink-muted">
      Toggling a category adds or removes matching items in the tree. If the tree selection is empty at
      export time, all items in the chosen categories are included.
    </p>
    <p class="text-sm font-medium text-ink">
      Selected in tree: <span class="text-brand">{{ selectedCount }}</span>
    </p>
    <div class="grid grid-cols-1 gap-x-8 gap-y-3 sm:grid-cols-2">
      <div v-for="c in categories" :key="c.id" class="min-w-0">
        <UCheckbox
          class="!flex w-full items-start gap-2"
          :model-value="toggles[c.id] ?? false"
          :label="c.label"
          @update:model-value="(v: boolean) => applyCategorySelection(c.id, v)"
        />
      </div>
    </div>
    <UButton :disabled="!anyCat" :loading="exporting" class="w-full" @click="exportZip">
      Download ZIP
    </UButton>
  </UCard>
</template>
