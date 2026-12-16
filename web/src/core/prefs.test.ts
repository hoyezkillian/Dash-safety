import { describe, expect, it } from 'vitest'
import { defaultPrefs, parsePrefs } from './prefs'

describe('parsePrefs', () => {
  it('falls back to the defaults when nothing or garbage is saved', () => {
    expect(parsePrefs(null)).toEqual(defaultPrefs)
    expect(parsePrefs('oops')).toEqual(defaultPrefs)
    expect(parsePrefs('[1,2]')).toEqual(defaultPrefs)
  })

  it('keeps valid values and replaces invalid ones', () => {
    expect(parsePrefs(JSON.stringify({ icons: 12, text: 'large', menuHints: false, motion: 'no', ascii: false })))
      .toEqual({ icons: 12, text: 'large', menuHints: false, motion: true, ascii: false })
    expect(parsePrefs(JSON.stringify({ icons: 18, text: 'huge' }))).toEqual(defaultPrefs)
  })
})
