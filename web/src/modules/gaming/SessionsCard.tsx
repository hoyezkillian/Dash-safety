import { useState } from 'react'
import { Card } from '../../components/ui'
import type { FPSStatus, GameSession, SessionStats } from '../../core/types'
import { duration, when } from './sessions'

const days = ['lun', 'mar', 'mer', 'jeu', 'ven', 'sam', 'dim']

/** Charge du PC pendant la partie, en une ligne. */
function load(s: GameSession) {
  const parts: string[] = []
  if (s.fpsNow !== null) parts.push(`${Math.round(s.fpsNow)} FPS`)
  else if (s.fpsAvg !== null) parts.push(`${Math.round(s.fpsAvg)} FPS moy.`)
  if (s.fpsLow !== null) parts.push(`1 % low ${Math.round(s.fpsLow)}`)
  parts.push(`CPU ${Math.round(s.cpuAvg)} % (max ${Math.round(s.cpuMax)})`)
  if (s.gpuAvg !== null) parts.push(`GPU ${Math.round(s.gpuAvg)} %`)
  if (s.gpuTempMax !== null) parts.push(`${Math.round(s.gpuTempMax)} °C max`)
  parts.push(`RAM ${Math.round(s.ramMax)} %`)
  return parts.join(' · ')
}

/** Parties détectées toutes seules par l'agent, avec la charge du PC pendant le jeu. */
/** Pourquoi les FPS manquent, quand une partie tourne. */
const fpsHint: Partial<Record<FPSStatus['state'], string>> = {
  installing: 'Installation de PresentMon pour mesurer les FPS…',
  needs_admin: 'Pour les FPS, relance Dash-safety en admin (bouton sur la page Sécurité).',
  no_process: 'FPS : le programme du jeu est introuvable (jeu lancé hors du dossier Steam ?).',
}

export function SessionsCard({ sessions, current, stats, fps, onSelect }: {
  fps: FPSStatus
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
      {current && (fpsHint[fps.state] || fps.state === 'error') && <p className="muted small">{fpsHint[fps.state] ?? `FPS indisponibles : ${fps.message}`}</p>}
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
