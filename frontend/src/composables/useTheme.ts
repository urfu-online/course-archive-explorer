import { ref, watch } from 'vue'

const STORAGE_KEY = 'cae-theme'

const isDark = ref(false)

function apply() {
  const root = document.documentElement
  if (isDark.value) {
    root.classList.add('dark')
  } else {
    root.classList.remove('dark')
  }
  localStorage.setItem(STORAGE_KEY, isDark.value ? 'dark' : 'light')
}

export function useTheme() {
  const init = () => {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'dark' || saved === 'light') {
      isDark.value = saved === 'dark'
    } else {
      isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    }
    apply()
  }

  const toggle = () => {
    isDark.value = !isDark.value
    apply()
  }

  const setDark = (v: boolean) => {
    isDark.value = v
    apply()
  }

  watch(isDark, apply)

  return { isDark, init, toggle, setDark }
}
