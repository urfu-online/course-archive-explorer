<script setup lang="ts">
import { ref } from 'vue'
import { CodeBracketIcon, EyeIcon } from '@heroicons/vue/24/outline'

defineProps<{ content: string }>()

const mode = ref<'rendered' | 'source'>('rendered')
</script>

<template>
  <div class="space-y-3">
    <!-- Tab switcher -->
    <div class="flex gap-1 rounded-lg border border-slate-200 p-1 dark:border-slate-700 w-fit">
      <button
        type="button"
        class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="
          mode === 'rendered'
            ? 'bg-brand text-white'
            : 'text-ink-muted hover:bg-surface-muted hover:text-ink'
        "
        @click="mode = 'rendered'"
      >
        <EyeIcon class="h-4 w-4" />
        Preview
      </button>
      <button
        type="button"
        class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="
          mode === 'source'
            ? 'bg-brand text-white'
            : 'text-ink-muted hover:bg-surface-muted hover:text-ink'
        "
        @click="mode = 'source'"
      >
        <CodeBracketIcon class="h-4 w-4" />
        Source
      </button>
    </div>

    <!-- Rendered HTML -->
    <div
      v-if="mode === 'rendered'"
      class="prose prose-sm max-w-none rounded-lg border border-slate-100 bg-white p-4 dark:prose-invert dark:border-slate-700 dark:bg-slate-800/50"
      v-html="content"
    />

    <!-- Source code -->
    <pre
      v-else
      class="overflow-auto rounded-lg bg-slate-100 p-4 text-xs leading-relaxed text-ink dark:bg-slate-800"
    >{{ content }}</pre>
  </div>
</template>
