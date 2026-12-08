// Mini lecteur Markdown pour les tutos générés par l'IA.
// On transforme le texte en blocs simples (titres, listes, paragraphes) puis en éléments
// React : jamais de HTML brut injecté dans la page, donc aucun risque si l'IA renvoie du <script>.

export type Inline = { type: 'text' | 'bold' | 'italic' | 'code'; text: string } | { type: 'link'; text: string; href: string }
export type MdBlock =
  | { type: 'heading'; level: 2 | 3 | 4; inline: Inline[] }
  | { type: 'list'; ordered: boolean; items: Inline[][] }
  | { type: 'paragraph'; inline: Inline[] }
  | { type: 'code'; text: string }

const INLINE = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\((https?:\/\/[^)\s]+)\)|\*[^*\s][^*]*\*)/g

export function parseInline(s: string): Inline[] {
  const out: Inline[] = []
  let last = 0
  for (const m of s.matchAll(INLINE)) {
    if (m.index! > last) out.push({ type: 'text', text: s.slice(last, m.index) })
    const t = m[0]
    if (t.startsWith('**')) out.push({ type: 'bold', text: t.slice(2, -2) })
    else if (t.startsWith('`')) out.push({ type: 'code', text: t.slice(1, -1) })
    else if (t.startsWith('[')) out.push({ type: 'link', text: t.slice(1, t.indexOf('](')), href: m[2] })
    else out.push({ type: 'italic', text: t.slice(1, -1) })
    last = m.index! + t.length
  }
  if (last < s.length) out.push({ type: 'text', text: s.slice(last) })
  return out
}

export function parseMarkdown(md: string): MdBlock[] {
  const blocks: MdBlock[] = []
  const lines = md.replace(/\r\n/g, '\n').split('\n')
  let para: string[] = []
  let list: { ordered: boolean; items: Inline[][] } | null = null
  const flush = () => {
    if (para.length) blocks.push({ type: 'paragraph', inline: parseInline(para.join(' ')) })
    if (list) blocks.push({ type: 'list', ...list })
    para = []
    list = null
  }
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const trimmed = line.trim()
    if (trimmed.startsWith('```')) {
      flush()
      const code: string[] = []
      while (++i < lines.length && !lines[i].trim().startsWith('```')) code.push(lines[i])
      blocks.push({ type: 'code', text: code.join('\n') })
      continue
    }
    const h = /^(#{1,4})\s+(.*)$/.exec(trimmed)
    if (h) {
      flush()
      blocks.push({ type: 'heading', level: Math.min(4, Math.max(2, h[1].length)) as 2 | 3 | 4, inline: parseInline(h[2]) })
      continue
    }
    const li = /^([-*+]|\d+[.)])\s+(.*)$/.exec(trimmed)
    if (li) {
      const ordered = /\d/.test(li[1])
      if (para.length || (list && list.ordered !== ordered)) flush()
      list ??= { ordered, items: [] }
      list.items.push(parseInline(li[2]))
      continue
    }
    if (trimmed === '' || /^-{3,}$/.test(trimmed)) {
      flush()
      continue
    }
    if (list) flush()
    para.push(trimmed)
  }
  flush()
  return blocks
}
