import { describe, expect, it } from 'vitest'
import { isDone, markSetupSeen, progress, setupSeen, type SetupStatus } from './steps'

const base: SetupStatus = { admin: false, adminSupported: true, discord: false, twitch: false, steam: true, ai: false }

describe('assistant de premier lancement', () => {
  it('compte les étapes réglées', () => {
    expect(progress(base)).toEqual({ done: 0, total: 4 })
    expect(progress({ ...base, discord: true, ai: true })).toEqual({ done: 2, total: 4 })
  })

  it('considère le mode admin comme réglé hors Windows', () => {
    expect(isDone('admin', { ...base, adminSupported: false })).toBe(true)
    expect(isDone('admin', base)).toBe(false)
  })

  it('garde null quand on ne sait pas encore', () => {
    expect(isDone('twitch', { ...base, twitch: null })).toBeNull()
    expect(isDone('welcome', base)).toBeNull()
  })

  it('retient que l’assistant a été vu', () => {
    const mem = new Map<string, string>()
    const storage = { getItem: (k: string) => mem.get(k) ?? null, setItem: (k: string, v: string) => void mem.set(k, v) }
    expect(setupSeen(storage)).toBe(false)
    markSetupSeen(storage)
    expect(setupSeen(storage)).toBe(true)
  })
})
