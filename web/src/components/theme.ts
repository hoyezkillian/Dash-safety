import { useEffect, useState } from 'react'

export type Theme = 'dark' | 'light'

/** Thème clair/sombre, mémorisé comme sur le portfolio (même clé "theme") */
export function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(() => (document.documentElement.dataset.theme as Theme) || 'dark')
  useEffect(() => {
    document.documentElement.dataset.theme = theme
    // Couleur de la barre de titre Windows (appli installée) : celle de la barre du haut.
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', theme === 'dark' ? '#121211' : '#fbfaf6')
    try {
      localStorage.setItem('theme', theme)
    } catch {
      /* navigation privée : on ne mémorise pas */
    }
  }, [theme])
  return [theme, () => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))]
}
