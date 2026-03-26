<script setup lang="ts">
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import { useTheme } from '@/composables/useTheme'

const { isDark, toggle } = useTheme()
</script>

<template>
  <button
    type="button"
    class="rounded-lg p-2 text-ink-muted hover:bg-surface-muted hover:text-ink"
    :aria-label="isDark ? 'Light mode' : 'Dark mode'"
    @click="toggle()"
  >
    <SunIcon v-if="isDark" class="h-5 w-5" />
    <MoonIcon v-else class="h-5 w-5" />
  </button>
</template>
