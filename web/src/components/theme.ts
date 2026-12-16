import { useSyncExternalStore } from 'react'

export type Theme = 'dark' | 'light'

// Thème clair/sombre, mémorisé comme sur le portfolio (même clé "theme").
// Partagé entre la barre latérale et la page Réglages : changer l'un met l'autre à jour.
const listeners = new Set<() => void>()
const read = (): Theme => (document.documentElement.dataset.theme as Theme) || 'dark'

export function setTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  // Couleur de la barre de titre Windows (appli installée) : celle de la barre du haut.
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', theme === 'dark' ? '#121211' : '#fbfaf6')
  try {
    localStorage.setItem('theme', theme)
  } catch {
    /* navigation privée : on ne mémorise pas */
  }
  listeners.forEach((l) => l())
}

export function useTheme(): [Theme, () => void] {
  const theme = useSyncExternalStore(
    (cb) => {
      listeners.add(cb)
      return () => listeners.delete(cb)
    },
    read,
  )
  return [theme, () => setTheme(theme === 'dark' ? 'light' : 'dark')]
}
