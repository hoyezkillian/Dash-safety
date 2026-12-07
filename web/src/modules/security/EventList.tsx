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

export function EventList({ events }: { events: SecurityEvent[] }) {
  if (events.length === 0) return <p className="muted">Aucun événement.</p>
  return (
    <ul className="events">
      {events.map((e) => (
        <li key={e.id}>
          <StatusDot status={e.severity} />
          <div className="event-body">
            <div className="event-title">
              <strong>{kindLabel[e.kind]}</strong>
              <span className="muted">· {e.machineId}</span>
            </div>
            <div className="event-msg">
              {e.message}
              {e.user && <> · utilisateur <code>{e.user}</code></>}
              {e.sourceIp && <> · depuis <code>{e.sourceIp}</code></>}
            </div>
          </div>
          <time dateTime={e.time} className="muted">{timeAgo(e.time)}</time>
        </li>
      ))}
    </ul>
  )
}
