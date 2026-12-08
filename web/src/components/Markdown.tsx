import { parseMarkdown, type Inline } from './parseMarkdown'

function Inlines({ parts }: { parts: Inline[] }) {
  return (
    <>
      {parts.map((p, i) => {
        switch (p.type) {
          case 'bold': return <b key={i}>{p.text}</b>
          case 'italic': return <i key={i}>{p.text}</i>
          case 'code': return <code key={i}>{p.text}</code>
          case 'link': return <a key={i} href={p.href} target="_blank" rel="noopener noreferrer">{p.text}</a>
          default: return <span key={i}>{p.text}</span>
        }
      })}
    </>
  )
}

/** Affiche un texte Markdown (tuto généré par l'IA) sans jamais injecter de HTML */
export function Markdown({ text }: { text: string }) {
  return (
    <div className="md">
      {parseMarkdown(text).map((b, i) => {
        switch (b.type) {
          case 'heading': {
            const H = `h${b.level + 1}` as 'h3' | 'h4' | 'h5'
            return <H key={i}><Inlines parts={b.inline} /></H>
          }
          case 'list': {
            const L = b.ordered ? 'ol' : 'ul'
            return <L key={i}>{b.items.map((it, j) => <li key={j}><Inlines parts={it} /></li>)}</L>
          }
          case 'code': return <pre key={i}><code>{b.text}</code></pre>
          default: return <p key={i}><Inlines parts={b.inline} /></p>
        }
      })}
    </div>
  )
}
