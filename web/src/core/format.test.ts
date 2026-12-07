import { describe, expect, it } from 'vitest'
import { formatRate, formatSpan, niceCeil, niceCeilBytes, seriesStats } from './format'

describe('formatRate', () => {
  it('choisit la bonne unité', () => {
    expect(formatRate(0)).toBe('0 o/s')
    expect(formatRate(1536)).toBe('1,5 Ko/s')
    expect(formatRate(50 * 1024 * 1024)).toBe('50 Mo/s')
  })
  it('ignore les valeurs négatives', () => {
    expect(formatRate(-5)).toBe('0 o/s')
  })
})

describe('seriesStats', () => {
  it('calcule min, moyenne, max et dernière valeur', () => {
    expect(seriesStats([10, 30, 20])).toEqual({ min: 10, avg: 20, max: 30, last: 20 })
  })
  it('renvoie des zéros pour une série vide', () => {
    expect(seriesStats([])).toEqual({ min: 0, avg: 0, max: 0, last: 0 })
  })
})

describe('niceCeil', () => {
  it('arrondit au-dessus sur 1, 2, 5, 10', () => {
    expect(niceCeil(0)).toBe(1)
    expect(niceCeil(3.2)).toBe(5)
    expect(niceCeil(17)).toBe(20)
    expect(niceCeil(100)).toBe(100)
  })
  it('travaille dans l’unité adaptée pour les octets', () => {
    expect(niceCeilBytes(3 * 1024 * 1024)).toBe(5 * 1024 * 1024)
    expect(niceCeilBytes(700)).toBe(1000)
  })
})

describe('formatSpan', () => {
  it('affiche des secondes ou des minutes', () => {
    expect(formatSpan(30)).toBe('30 s')
    expect(formatSpan(300)).toBe('5 min')
    expect(formatSpan(150)).toBe('2,5 min')
  })
})
