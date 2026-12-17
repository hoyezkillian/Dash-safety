// Avant le renommage en Hune, les choix gardés dans le navigateur avaient des noms
// en « dash… ». On les recopie une fois sous leur nouveau nom, pour que personne ne
// perde ses réglages (taille des icônes, widgets, fenêtre de bienvenue…).
// Importé en premier dans main.tsx, avant tout module qui lit ces clés.

export const RENAMED_KEYS: [old: string, cur: string][] = [
  ['dash-prefs', 'hune-prefs'],
  ['dash-overview-layout', 'hune-overview-layout'],
  ['dash.setup.seen', 'hune.setup.seen'],
  ['dash.welcome.hidden', 'hune.welcome.hidden'],
]

export function migrateKeys(storage: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>) {
  for (const [old, cur] of RENAMED_KEYS) {
    const v = storage.getItem(old)
    if (v === null) continue
    if (storage.getItem(cur) === null) storage.setItem(cur, v)
    storage.removeItem(old)
  }
}

try {
  migrateKeys(localStorage)
} catch {
  /* stockage bloqué : rien à déplacer */
}
