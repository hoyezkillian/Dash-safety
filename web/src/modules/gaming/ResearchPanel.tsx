import { useState, type FormEvent } from 'react'
import { Card } from '../../components/ui'
import { generateTutorial, searchTutorials } from '../../core/api'
import type { Game, ResearchSource, SearchResult, Tutorial } from '../../core/types'
import { compact } from './format'

const kindLabel = { note: 'mon build', youtube: 'YouTube', guide: 'guide Steam' } as const

/**
 * Recherche de tutos sur un jeu : mes builds/notes, vidéos YouTube les plus aimées,
 * guides Steam les mieux notés. On coche des sources, puis l'IA branchée écrit un tuto.
 */
export function ResearchPanel({ game, aiReady, onTutorial }: { game: Game; aiReady: boolean; onTutorial: (t: Tutorial) => void }) {
  const [query, setQuery] = useState('')
  const [res, setRes] = useState<SearchResult | null>(null)
  const [picked, setPicked] = useState<Record<string, ResearchSource>>({})
  const [busy, setBusy] = useState<'search' | 'ai' | null>(null)
  const [err, setErr] = useState<string | null>(null)

  const search = async (e: FormEvent) => {
    e.preventDefault()
    if (!query.trim()) return
    setBusy('search')
    setErr(null)
    try {
      const r = await searchTutorials(game.appId, game.name, query.trim())
      setRes(r)
      // mes builds sont cochés d'office : c'est souvent ce qu'on veut donner à l'IA
      setPicked(Object.fromEntries(r.notes.map((n) => [`${n.kind}:${n.id}`, n])))
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setBusy(null)
    }
  }

  const generate = async () => {
    setBusy('ai')
    setErr(null)
    try {
      onTutorial(await generateTutorial(game.appId, game.name, query.trim(), Object.values(picked)))
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setBusy(null)
    }
  }

  const toggle = (s: ResearchSource) => {
    const k = `${s.kind}:${s.id}`
    setPicked((p) => {
      const n = { ...p }
      if (n[k]) delete n[k]
      else n[k] = s
      return n
    })
  }

  const group = (title: string, items: ResearchSource[], empty: string, link?: string) => (
    <div className="research-group">
      <div className="item-top"><b className="small">{title}</b>{link && <a className="small" href={link} target="_blank" rel="noopener noreferrer">ouvrir la recherche ↗</a>}</div>
      {items.length === 0 ? <p className="muted small">{empty}</p> : (
        <ul className="sources">
          {items.map((s) => {
            const k = `${s.kind}:${s.id}`
            return (
              <li key={k}>
                <label className={picked[k] ? 'is-picked' : ''}>
                  <input type="checkbox" checked={!!picked[k]} onChange={() => toggle(s)} />
                  <span className="source-text">
                    <span><b>{s.title}</b> {s.url && s.url !== '#' && <a href={s.url} target="_blank" rel="noopener noreferrer" onClick={(e) => e.stopPropagation()}>↗</a>}</span>
                    <span className="muted small">
                      {kindLabel[s.kind]}{s.author && s.kind !== 'note' && ` · ${s.author}`}
                      {s.score > 0 && ` · ${compact(s.score)} ${s.kind === 'youtube' ? 'j’aime' : 'votes +'}`}
                      {s.views > 0 && ` · ${compact(s.views)} vues`}
                    </span>
                    {s.description && <span className="muted small clamp">{s.description}</span>}
                  </span>
                </label>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )

  const count = Object.keys(picked).length
  return (
    <Card title={`Recherche & tutos · ${game.name}`}>
      <form className="search-row" onSubmit={search}>
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder={game.appId === 1245620 ? 'ex. comment vaincre facilement Malenia' : 'boss, quête, build, succès…'} maxLength={300} aria-label="Recherche" />
        <button type="submit" className="button button-primary button-sm" disabled={busy !== null || !query.trim()}>{busy === 'search' ? 'Recherche…' : 'Chercher'}</button>
      </form>
      {err && <p className="small accent-text-warn" role="status">{err}</p>}
      {res && (
        <>
          {res.warnings.map((w) => <p key={w} className="muted small">{w}</p>)}
          {group('Mes builds et notes', res.notes, 'Aucun build enregistré pour ce jeu : ajoute-le dans la fiche du jeu.')}
          {group('Vidéos YouTube les plus aimées', res.youtube, 'Aucune vidéo ici.', res.links.youtube)}
          {group('Guides Steam les mieux notés', res.guides, 'Aucun guide ici.', res.links.guides)}
          <div className="generate-row">
            <button type="button" className="button button-primary" disabled={busy !== null || !aiReady} onClick={generate}>
              {busy === 'ai' ? 'Ton IA écrit le tuto…' : `Générer un tuto avec ${count} source${count > 1 ? 's' : ''}`}
            </button>
            <span className="muted small">{aiReady ? 'L’IA reçoit ta question, tes builds et les titres et descriptions des sources cochées.' : 'Branche ton IA dans les réglages pour générer un tuto.'}</span>
          </div>
        </>
      )}
    </Card>
  )
}
