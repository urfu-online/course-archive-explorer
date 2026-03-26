<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDownIcon, ChevronRightIcon, EyeIcon } from '@heroicons/vue/24/outline'
import { UBadge, UCheckbox } from '@/ui'
import CourseTreeNodeSelf from './CourseTreeNode.vue'

export interface TreeNode {
  id: string
  label: string
  type?: string
  children?: TreeNode[]
}

const props = defineProps<{
  node: TreeNode
  selectedIds: Set<string>
}>()

const emit = defineEmits<{
  toggle: [id: string, checked: boolean]
  preview: [id: string, type: string]
}>()

const open = ref(true)

const isLeaf = computed(() => !props.node.children?.length && !!props.node.type && !!props.node.id)

const previewable = computed(() =>
  isLeaf.value && (props.node.type === 'html' || props.node.type === 'problem' || props.node.type === 'video'),
)

const childrenState = computed(() => {
  if (isLeaf.value) {
    return props.selectedIds.has(props.node.id) ? 'all' : 'none'
  }
  if (!props.node.children?.length) return 'none'
  const ids = collectIds(props.node)
  if (!ids.length) return 'none'
  const sel = ids.filter((id) => props.selectedIds.has(id))
  if (sel.length === 0) return 'none'
  if (sel.length === ids.length) return 'all'
  return 'some'
})

function collectIds(n: TreeNode): string[] {
  const out: string[] = []
  if (n.id && n.type) out.push(n.id)
  n.children?.forEach((c) => out.push(...collectIds(c)))
  return out
}

function badgeVariant(t?: string) {
  if (t === 'video') return 'video'
  if (t === 'html') return 'html'
  if (t === 'problem') return 'problem'
  return 'default'
}

function onParentCheck(checked: boolean) {
  if (isLeaf.value && props.node.id) {
    emit('toggle', props.node.id, checked)
    return
  }
  if (props.node.children?.length) {
    for (const c of props.node.children) {
      toggleAll(c, checked)
    }
  } else if (props.node.id && props.node.type) {
    emit('toggle', props.node.id, checked)
  }
}

function toggleAll(n: TreeNode, checked: boolean) {
  if (n.id && n.type) emit('toggle', n.id, checked)
  n.children?.forEach((c) => toggleAll(c, checked))
}
</script>

<template>
  <div class="select-none">
    <div class="flex items-center gap-2 py-0.5">
      <button
        v-if="node.children?.length"
        type="button"
        class="w-5 text-ink-muted"
        @click="open = !open"
      >
        <ChevronDownIcon v-if="open" class="h-4 w-4" />
        <ChevronRightIcon v-else class="h-4 w-4" />
      </button>
      <span v-else class="w-5" />
      <UCheckbox
        :model-value="
          childrenState === 'all' ? true : childrenState === 'some' ? 'indeterminate' : false
        "
        @update:model-value="onParentCheck"
      />
      <span class="font-medium text-ink">{{ node.label }}</span>
      <UBadge v-if="node.type" :variant="badgeVariant(node.type)">{{ node.type }}</UBadge>
      <button
        v-if="previewable"
        type="button"
        class="ml-auto rounded p-0.5 text-ink-muted hover:bg-surface-muted hover:text-ink"
        title="Preview"
        @click.stop="emit('preview', node.id, node.type!)"
      >
        <EyeIcon class="h-4 w-4" />
      </button>
    </div>
    <div
      v-if="open && node.children?.length"
      class="ml-6 border-l border-slate-200 pl-2 dark:border-slate-700"
    >
      <CourseTreeNodeSelf
        v-for="ch in node.children"
        :key="ch.id + ch.label"
        :node="ch"
        :selected-ids="selectedIds"
        @toggle="(id, c) => emit('toggle', id, c)"
        @preview="(id, type) => emit('preview', id, type)"
      />
    </div>
  </div>
</template>
