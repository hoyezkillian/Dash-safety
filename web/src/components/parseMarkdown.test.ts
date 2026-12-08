import { describe, expect, it } from 'vitest'
import { parseInline, parseMarkdown } from './parseMarkdown'

describe('parseMarkdown', () => {
  it('lit titres, listes et paragraphes', () => {
    const b = parseMarkdown('## Étapes\n1. Rouler\n2. Frapper\n\nUn **conseil** final.\n- a\n- b')
    expect(b.map((x) => x.type)).toEqual(['heading', 'list', 'paragraph', 'list'])
    expect(b[1]).toMatchObject({ ordered: true })
    expect(b[3]).toMatchObject({ ordered: false })
  })

  it('ne garde que les liens http(s) et laisse le HTML en texte', () => {
    expect(parseInline('[ok](https://x.y) [ko](javascript:alert(1)) <script>')).toEqual([
      { type: 'link', text: 'ok', href: 'https://x.y' },
      { type: 'text', text: ' [ko](javascript:alert(1)) <script>' },
    ])
  })

  it('lit gras, italique et code', () => {
    expect(parseInline('**gras** et *pente* `x`').map((p) => p.type)).toEqual(['bold', 'text', 'italic', 'text', 'code'])
  })
})
