// Réglages d'affichage (page Réglages) : gardés dans le navigateur et appliqués en attributs
// sur <html> (data-icons, data-text…), que index.css lit. Rien ne part vers l'agent.
import { useSyncExternalStore } from 'react'

export type IconSize = 20 | 16 | 12

export interface Prefs {
  /** Taille des icônes du menu, en pixels */
  icons: IconSize
  /** Texte des pages : normal ou agrandi */
  text: 'normal' | 'large'
  /** Ligne d'explication sous chaque module du menu */
  menuHints: boolean
  /** Animations : LED qui clignotent, transitions */
  motion: boolean
  /** Décors ASCII en haut des pages */
  ascii: boolean
}

export const defaultPrefs: Prefs = { icons: 20, text: 'normal', menuHints: true, motion: true, ascii: true }

const KEY = 'dash-prefs'

/** Relit les réglages enregistrés ; une valeur inconnue reprend sa valeur par défaut. */
export function parsePrefs(raw: string | null): Prefs {
  let data: Record<string, unknown> = {}
  try {
    const parsed: unknown = raw ? JSON.parse(raw) : {}
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) data = parsed as Record<string, unknown>
  } catch {
    /* illisible : valeurs par défaut */
  }
  const bool = (v: unknown, d: boolean) => (typeof v === 'boolean' ? v : d)
  return {
    icons: data.icons === 16 || data.icons === 12 ? data.icons : 20,
    text: data.text === 'large' ? 'large' : 'normal',
    menuHints: bool(data.menuHints, defaultPrefs.menuHints),
    motion: bool(data.motion, defaultPrefs.motion),
    ascii: bool(data.ascii, defaultPrefs.ascii),
  }
}

function read(): Prefs {
  try {
    return parsePrefs(localStorage.getItem(KEY))
  } catch {
    return defaultPrefs
  }
}

let current = read()
const listeners = new Set<() => void>()

/** Pose les attributs sur <html> : appelé au démarrage (main.tsx) puis à chaque changement. */
export function applyPrefs(p: Prefs = current) {
  const d = document.documentElement.dataset
  d.icons = String(p.icons)
  d.text = p.text
  d.hints = p.menuHints ? 'on' : 'off'
  d.motion = p.motion ? 'on' : 'off'
  d.ascii = p.ascii ? 'on' : 'off'
}

export function setPrefs(patch: Partial<Prefs>) {
  current = { ...current, ...patch }
  try {
    localStorage.setItem(KEY, JSON.stringify(current))
  } catch {
    /* navigation privée : vaut pour cette visite */
  }
  applyPrefs(current)
  listeners.forEach((l) => l())
}

export function usePrefs(): Prefs {
  return useSyncExternalStore(
    (cb) => {
      listeners.add(cb)
      return () => listeners.delete(cb)
    },
    () => current,
  )
}
