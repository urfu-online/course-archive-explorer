<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import FileUpload from '@/components/FileUpload.vue'
import { UCard, UModal, USpinner } from '@/ui'
import { useCoursesStore } from '@/stores/courses'

const store = useCoursesStore()
const router = useRouter()
const uploadOpen = ref(false)

onMounted(() => store.fetchList())

function openCourse(id: number) {
  router.push({ name: 'course-detail', params: { id: String(id) } })
}
</script>

<template>
  <div class="min-h-screen bg-surface">
    <AppHeader />
    <main class="mx-auto max-w-6xl space-y-6 px-4 py-8">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <h1 class="text-2xl font-bold text-ink">Your courses</h1>
        <button
          type="button"
          class="rounded-lg bg-brand px-4 py-2 text-sm font-medium text-white hover:bg-brand-hover"
          @click="uploadOpen = true"
        >
          Upload OLX archive
        </button>
      </div>

      <USpinner v-if="store.loading && !store.list.length" class="mx-auto" />

      <div v-else class="grid gap-4 sm:grid-cols-2">
        <UCard
          v-for="c in store.list"
          :key="c.id"
          class="cursor-pointer transition-shadow hover:shadow-md"
          role="button"
          tabindex="0"
          @click="openCourse(c.id)"
          @keydown.enter="openCourse(c.id)"
        >
          <h2 class="font-semibold text-ink">{{ c.display_name }}</h2>
          <p class="mt-1 text-sm text-ink-muted">{{ c.org }} / {{ c.course_id }}</p>
          <div v-if="c.stats" class="mt-3 flex flex-wrap gap-2 text-xs text-ink-muted">
            <span v-if="c.stats.videos != null">Videos: {{ c.stats.videos }}</span>
            <span v-if="c.stats.subtitles != null">Subs: {{ c.stats.subtitles }}</span>
            <span v-if="c.stats.html_pages != null">HTML: {{ c.stats.html_pages }}</span>
          </div>
        </UCard>
      </div>

      <p v-if="!store.loading && !store.list.length" class="text-center text-ink-muted">
        No courses yet. Upload an Open edX export (.zip).
      </p>
    </main>

    <UModal v-if="uploadOpen" :open="uploadOpen" title="Upload course" @close="uploadOpen = false">
      <FileUpload
        @done="
          () => {
            uploadOpen = false
            store.fetchList()
          }
        "
        @cancel="uploadOpen = false"
      />
    </UModal>
  </div>
</template>
