<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  videoUrl?: string
  edxVideoId?: string
  label?: string
}>()

// Extract YouTube video ID from various URL formats or bare ID.
const youtubeId = computed(() => {
  const candidates = [props.videoUrl ?? '', props.edxVideoId ?? '']
  for (const s of candidates) {
    if (!s) continue
    // Full URL: youtube.com/watch?v=ID or youtu.be/ID or youtube.com/embed/ID
    const m =
      s.match(/(?:youtube\.com\/(?:watch\?v=|embed\/)|youtu\.be\/)([A-Za-z0-9_-]{11})/) ??
      s.match(/^([A-Za-z0-9_-]{11})$/) // bare 11-char ID
    if (m) return m[1]
  }
  return null
})

// Direct MP4 / WebM / OGG link
const isDirectVideo = computed(() => {
  const u = props.videoUrl ?? ''
  return /\.(mp4|webm|ogv)(\?|$)/i.test(u)
})
</script>

<template>
  <div class="space-y-3">
    <!-- YouTube embed -->
    <template v-if="youtubeId">
      <div class="relative w-full overflow-hidden rounded-lg" style="padding-top: 56.25%">
        <iframe
          :src="`https://www.youtube.com/embed/${youtubeId}`"
          class="absolute inset-0 h-full w-full"
          allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
          allowfullscreen
          frameborder="0"
        />
      </div>
    </template>

    <!-- Direct MP4/WebM/OGV -->
    <template v-else-if="isDirectVideo">
      <video
        :src="videoUrl"
        controls
        class="w-full rounded-lg"
        style="max-height: 60vh"
      >
        Your browser does not support the video tag.
      </video>
    </template>

    <!-- Unknown / only edx_video_id -->
    <template v-else>
      <p class="text-sm text-ink-muted">No embeddable video source found.</p>
    </template>

    <!-- Always show the raw URL as a fallback link -->
    <p v-if="videoUrl" class="text-xs text-ink-muted">
      <a :href="videoUrl" target="_blank" rel="noopener noreferrer" class="text-brand underline break-all">
        {{ videoUrl }}
      </a>
    </p>
  </div>
</template>
