import { useState } from 'react'
import { Card } from '../../components/ui'
import type { GameSession, SessionStats } from '../../core/types'
import { duration, when } from './sessions'

const days = ['lun', 'mar', 'mer', 'jeu', 'ven', 'sam', 'dim']

/** Charge du PC pendant la partie, en une ligne. */
function load(s: GameSession) {
  const parts = [`CPU ${Math.round(s.cpuAvg)} % (max ${Math.round(s.cpuMax)})`]
  if (s.gpuAvg !== null) parts.push(`GPU ${Math.round(s.gpuAvg)} %`)
  if (s.gpuTempMax !== null) parts.push(`${Math.round(s.gpuTempMax)} °C max`)
  parts.push(`RAM ${Math.round(s.ramMax)} %`)
  return parts.join(' · ')
}

/** Parties détectées toutes seules par l'agent, avec la charge du PC pendant le jeu. */
export function SessionsCard({ sessions, current, stats, onSelect }: {
  sessions: GameSession[]
  current: GameSession | null
  stats: SessionStats
  onSelect: (appId: number) => void
}) {
  const [all, setAll] = useState(false)
  const [now] = useState(() => new Date()) // heure d’ouverture de la page : assez précis pour « hier »
  const today = (now.getDay() + 6) % 7
  const top = Math.max(60, ...stats.daysMinutes)
  const past = sessions.filter((s) => !s.live)
  const shown = all ? past : past.slice(0, 6)

  return (
    <Card
      title="Sessions de jeu"
      className="mt"
      action={<span className="muted small">cette semaine : <b>{duration(stats.weekMinutes)}</b> · {stats.weekSessions} partie{stats.weekSessions > 1 ? 's' : ''}</span>}
    >
      {current && (
        <button type="button" className="session-now rowbtn" onClick={() => onSelect(current.appId)}>
          <span><span className="status-dot" aria-hidden /><b>En jeu : {current.name}</b> <span className="muted">depuis {duration(current.minutes)}</span></span>
          <span className="muted small mono">{load(current)}</span>
        </button>
      )}
      <div className="session-week">
        <div className="week-bars" role="img" aria-label={`Temps de jeu par jour : ${stats.daysMinutes.map((m, i) => `${days[i]} ${duration(m)}`).join(', ')}`}>
          {stats.daysMinutes.map((m, i) => (
            <div key={days[i]} className={`week-bar ${i === today ? 'is-today' : ''}`} title={`${days[i]} : ${duration(m)}`}>
              <span className="week-fill" style={{ height: `${(m / top) * 100}%` }} />
              <span className="week-day mono">{days[i]}</span>
            </div>
          ))}
        </div>
        {stats.topGame && <p className="muted small">Le plus joué cette semaine : <b>{stats.topGame}</b></p>}
      </div>
      {past.length === 0 ? (
        <p className="empty muted">Lance un jeu : la partie apparaît ici toute seule, avec sa durée et la charge de ton PC pendant que tu joues. Rien à régler.</p>
      ) : (
        <>
          <ul className="items session-list">
            {shown.map((s) => (
              <li key={s.id}>
                <button type="button" className="item-top rowbtn" onClick={() => onSelect(s.appId)}>
                  <span><b>{s.name}</b> <span className="muted small">· {when(s.start, now)}</span></span>
                  <span className="mono small">{duration(s.minutes)}</span>
                </button>
                <span className="muted small mono">{load(s)}</span>
              </li>
            ))}
          </ul>
          {past.length > 6 && <button type="button" className="linklike small pad" onClick={() => setAll((x) => !x)}>{all ? 'Réduire' : `Voir les ${past.length} parties (30 jours)`}</button>}
        </>
      )}
    </Card>
  )
}
