<script setup lang="ts">
import { UButton, ULogo, UThemeToggle } from '@/ui'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const router = useRouter()

function logout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <header
    class="border-b border-slate-200 bg-white/80 backdrop-blur dark:border-slate-800 dark:bg-slate-950/80"
  >
    <div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3">
      <router-link to="/courses" class="block text-ink" aria-label="Course Archive Explorer">
        <ULogo variant="full" class="h-8 w-auto" />
      </router-link>
      <div class="flex items-center gap-2">
        <UThemeToggle />
        <span v-if="auth.email" class="hidden text-sm text-ink-muted sm:inline">{{ auth.email }}</span>
        <UButton variant="ghost" size="sm" @click="logout">Logout</UButton>
      </div>
    </div>
  </header>
</template>
