import { ref, watch } from 'vue'

export type Theme = 'light' | 'dark' | 'system'

const KEY = 'quiz-theme'
const mq = window.matchMedia('(prefers-color-scheme: dark)')

function read(): Theme {
  try {
    const v = localStorage.getItem(KEY)
    return v === 'light' || v === 'dark' ? v : 'system'
  } catch {
    return 'system'
  }
}

function apply(theme: Theme) {
  const dark = theme === 'dark' || (theme === 'system' && mq.matches)
  document.documentElement.classList.toggle('dark', dark)
}

// One shared ref for the whole app.
const theme = ref<Theme>(read())

watch(theme, t => {
  apply(t)
  try { localStorage.setItem(KEY, t) } catch { /* storage unavailable */ }
}, { immediate: true })

mq.addEventListener('change', () => { if (theme.value === 'system') apply('system') })

export function useTheme() {
  return { theme, setTheme: (t: Theme) => { theme.value = t } }
}
