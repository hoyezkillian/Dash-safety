import { useEffect, useState } from 'react'

export type Theme = 'dark' | 'light'

/** Thème clair/sombre, mémorisé comme sur le portfolio (même clé "theme") */
export function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(() => (document.documentElement.dataset.theme as Theme) || 'dark')
  useEffect(() => {
    document.documentElement.dataset.theme = theme
    try {
      localStorage.setItem('theme', theme)
    } catch {
      /* navigation privée : on ne mémorise pas */
    }
  }, [theme])
  return [theme, () => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))]
}
