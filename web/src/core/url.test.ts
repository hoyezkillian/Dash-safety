import { describe, expect, it } from 'vitest'
import { isExternal } from './url'

describe('isExternal', () => {
  const origin = 'http://127.0.0.1:8484'
  it('reconnaît les liens vers un autre site', () => {
    expect(isExternal('https://www.youtube.com/results?search_query=malenia', origin)).toBe(true)
    expect(isExternal('https://store.steampowered.com/app/1245620', origin)).toBe(true)
  })
  it('laisse les liens internes et les autres protocoles', () => {
    expect(isExternal('#/gaming', origin)).toBe(false)
    expect(isExternal('http://127.0.0.1:8484/#/setup', origin)).toBe(false)
    expect(isExternal('mailto:a@b.c', origin)).toBe(false)
  })
})
