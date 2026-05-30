import { useEffect, useState } from 'react'

export type Theme = 'light' | 'dark' | 'system'

const KEY = 'quiz-theme'

function resolveAndApply(theme: Theme) {
  const dark =
    theme === 'dark' ||
    (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
}

export function useTheme() {
  const [theme, setThemeState] = useState<Theme>(
    () => (localStorage.getItem(KEY) as Theme) ?? 'system'
  )

  useEffect(() => {
    resolveAndApply(theme)
    localStorage.setItem(KEY, theme)

    if (theme !== 'system') return
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const handler = () => resolveAndApply('system')
    mq.addEventListener('change', handler)
    return () => mq.removeEventListener('change', handler)
  }, [theme])

  const setTheme = (t: Theme) => {
    setThemeState(t)
  }

  return { theme, setTheme }
}

// Apply theme immediately on page load (before React hydrates) to prevent flash.
;(function () {
  const saved = (localStorage.getItem(KEY) as Theme) ?? 'system'
  resolveAndApply(saved)
})()
