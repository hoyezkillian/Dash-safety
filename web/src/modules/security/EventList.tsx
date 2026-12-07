import { StatusDot } from '../../components/ui'
import { timeAgo } from '../../core/format'
import type { SecurityEvent, SecurityEventKind } from '../../core/types'

const kindLabel: Record<SecurityEventKind, string> = {
  login_success: 'Connexion',
  login_failed: 'Échec de connexion',
  sudo: 'Commande sudo',
  port_scan: 'Scan de ports',
  service_down: 'Service en panne',
}

/** Liste « en lignes » comme les projets du portfolio */
export function EventList({ events }: { events: SecurityEvent[] }) {
  if (events.length === 0) return <p className="muted">Aucun événement.</p>
  return (
    <ul className="rows">
      {events.map((e) => (
        <li key={e.id}>
          <span className="row-title">
            <StatusDot status={e.severity} label={kindLabel[e.kind]} />
          </span>
          <time className="row-meta" dateTime={e.time}>{e.machineId} · {timeAgo(e.time)}</time>
          <p className="row-desc">{e.message}</p>
          {(e.user || e.sourceIp) && (
            <p className="tag-list">
              {e.user && <span>utilisateur {e.user}</span>}
              {e.sourceIp && <span>depuis {e.sourceIp}</span>}
            </p>
          )}
        </li>
      ))}
    </ul>
  )
}
