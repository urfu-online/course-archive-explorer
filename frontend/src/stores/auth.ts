import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api, setToken } from '@/api/client'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('token'))
  const email = ref<string | null>(null)

  const isAuthenticated = computed(() => !!token.value)

  async function login(e: string, password: string) {
    const { data } = await api.post('/auth/login', { email: e, password })
    token.value = data.token
    setToken(data.token)
    email.value = data.user?.email ?? e
  }

  async function register(e: string, password: string) {
    const { data } = await api.post('/auth/register', { email: e, password })
    token.value = data.token
    setToken(data.token)
    email.value = data.user?.email ?? e
  }

  function logout() {
    token.value = null
    email.value = null
    setToken(null)
  }

  return { token, email, isAuthenticated, login, register, logout }
})
