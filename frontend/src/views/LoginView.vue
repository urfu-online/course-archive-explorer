<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { UButton, UInput, UCard } from '@/ui'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const email = ref('')
const password = ref('')
const err = ref('')
const mode = ref<'login' | 'register'>('login')
const loading = ref(false)

async function submit() {
  err.value = ''
  loading.value = true
  try {
    if (mode.value === 'register') await auth.register(email.value, password.value)
    else await auth.login(email.value, password.value)
    const r = (route.query.redirect as string) || '/courses'
    router.push(r)
  } catch (e: unknown) {
    err.value = 'Authentication failed'
    console.error(e)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-surface p-4">
    <UCard class="w-full max-w-md space-y-6">
      <h1 class="text-center text-2xl font-bold text-ink">Course Archive Explorer</h1>
      <form class="space-y-4" @submit.prevent="submit">
        <UInput v-model="email" label="Email" type="email" autocomplete="email" />
        <UInput v-model="password" label="Password" type="password" autocomplete="current-password" />
        <p v-if="err" class="text-sm text-red-500">{{ err }}</p>
        <div class="flex gap-2">
          <UButton class="flex-1" type="submit" :loading="loading">
            {{ mode === 'login' ? 'Sign in' : 'Create account' }}
          </UButton>
        </div>
      </form>
      <button
        type="button"
        class="w-full text-center text-sm text-brand hover:underline"
        @click="mode = mode === 'login' ? 'register' : 'login'"
      >
        {{ mode === 'login' ? 'Need an account? Register' : 'Have an account? Sign in' }}
      </button>
    </UCard>
  </div>
</template>
