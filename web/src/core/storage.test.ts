import { describe, expect, it } from 'vitest'
import { migrateKeys } from './storage'

function memory(init: Record<string, string>) {
  const m = new Map(Object.entries(init))
  return {
    getItem: (k: string) => m.get(k) ?? null,
    setItem: (k: string, v: string) => void m.set(k, v),
    removeItem: (k: string) => void m.delete(k),
    m,
  }
}

describe('migrateKeys', () => {
  it('recopie les anciens réglages sous le nouveau nom', () => {
    const s = memory({ 'dash-prefs': '{"iconSize":16}', 'dash.welcome.hidden': '1' })
    migrateKeys(s)
    expect(s.m.get('hune-prefs')).toBe('{"iconSize":16}')
    expect(s.m.get('hune.welcome.hidden')).toBe('1')
    expect(s.m.has('dash-prefs')).toBe(false)
  })

  it('garde le nouveau réglage s’il existe déjà', () => {
    const s = memory({ 'dash-prefs': 'ancien', 'hune-prefs': 'nouveau' })
    migrateKeys(s)
    expect(s.m.get('hune-prefs')).toBe('nouveau')
  })
})
