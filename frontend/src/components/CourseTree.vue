<script setup lang="ts">
import { computed } from 'vue'
import CourseTreeNode, { type TreeNode } from './CourseTreeNode.vue'

const props = defineProps<{
  course: Record<string, unknown> | null
  selectedIds: Set<string>
}>()

const emit = defineEmits<{
  'update:selectedIds': [s: Set<string>]
  preview: [id: string, type: string]
}>()

let pendingSet: Set<string> | null = null

function toggle(id: string, checked: boolean) {
  if (!pendingSet) {
    pendingSet = new Set(props.selectedIds)
    queueMicrotask(() => {
      if (pendingSet) {
        emit('update:selectedIds', pendingSet)
        pendingSet = null
      }
    })
  }
  if (checked) pendingSet.add(id)
  else pendingSet.delete(id)
}

const tree = computed(() => {
  const c = props.course?.course as Record<string, unknown> | undefined
  if (!c) return null
  const chapters = (c.chapters as Record<string, unknown>[]) || []
  const root: TreeNode = {
    id: 'root',
    label: String(c.display_name || 'Course'),
    children: chapters.map((ch, i) => ({
      id: `ch-${i}`,
      label: String(ch.display_name || 'Chapter'),
      children: ((ch.sequentials as Record<string, unknown>[]) || []).map((sq, j) => ({
        id: `sq-${i}-${j}`,
        label: String(sq.display_name || 'Lesson'),
        children: ((sq.verticals as Record<string, unknown>[]) || []).map((v, k) => ({
          id: `v-${i}-${j}-${k}`,
          label: String(v.display_name || 'Unit'),
          children: ((v.components as Record<string, unknown>[]) || []).map((comp) => ({
            id: String(comp.id || ''),
            type: String(comp.type || ''),
            label: String(comp.label || comp.display_name || comp.url_name || 'item'),
          })),
        })),
      })),
    })),
  }
  return root
})
</script>

<template>
  <div v-if="tree" class="rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-900/50">
    <CourseTreeNode :node="tree" :selected-ids="selectedIds" @toggle="toggle" @preview="(id, type) => emit('preview', id, type)" />
  </div>
  <p v-else class="text-ink-muted">No course data.</p>
</template>
