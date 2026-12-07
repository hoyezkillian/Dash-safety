import { useState } from 'react'
import { Card, Stat, StatusDot } from '../../components/ui'
import { formatUptime } from '../../core/format'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import type { Status } from '../../core/types'
import { EventList } from './EventList'

const filters: { value: Status | 'all'; label: string }[] = [
  { value: 'all', label: 'Tous' },
  { value: 'critical', label: 'Critiques' },
  { value: 'warning', label: 'Avertissements' },
  { value: 'ok', label: 'Info' },
]

export function SecurityPage() {
  const [filter, setFilter] = useState<Status | 'all'>('all')
  const { machines, error } = useSystem(5000)
  const events = getSecurityEvents()
  const services = getServices()

  const failed = events.filter((e) => e.kind === 'login_failed').length
  const critical = events.filter((e) => e.severity === 'critical').length
  const suspectIps = new Set(events.filter((e) => e.severity !== 'ok' && e.sourceIp).map((e) => e.sourceIp)).size
  const shown = filter === 'all' ? events : events.filter((e) => e.severity === filter)

  return (
    <>
      <h1>Sécurité</h1>
      <AgentError error={error} />
      <div className="stats">
        <Stat label="Alertes critiques" value={critical} status={critical ? 'critical' : 'ok'} sub="dernières 24 h" />
        <Stat label="Échecs de connexion" value={failed} status={failed ? 'warning' : 'ok'} sub="tentatives groupées" />
        <Stat label="IP suspectes" value={suspectIps} sub="à bloquer ?" />
        <Stat label="Machines en ligne" value={`${machines.filter((m) => m.online).length}/${machines.length}`} />
      </div>

      <div className="grid-2">
        <Card
          title="Historique des événements"
          className="span-2"
          action={
            <div className="chips" role="group" aria-label="Filtrer par gravité">
              <DemoBadge />
              {filters.map((f) => (
                <button key={f.value} className={filter === f.value ? 'chip on' : 'chip'} onClick={() => setFilter(f.value)}>
                  {f.label}
                </button>
              ))}
            </div>
          }
        >
          <EventList events={shown} />
        </Card>

        <Card title="Machines surveillées">
          <table>
            <thead><tr><th>Machine</th><th>IP</th><th>Uptime</th></tr></thead>
            <tbody>
              {machines.map((m) => (
                <tr key={m.id}>
                  <td><StatusDot status={m.online ? 'ok' : 'critical'} label={m.name} /><div className="muted small">{m.os}</div></td>
                  <td><code>{m.ip}</code></td>
                  <td>{formatUptime(m.uptimeSeconds)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>

        <Card title="Services de sécurité" action={<DemoBadge />}>
          <ul className="list">
            {services.filter((s) => ['sshd', 'fail2ban', 'nginx', 'pihole-FTL'].includes(s.name)).map((s) => (
              <li key={s.name}>
                <StatusDot status={s.status === 'running' ? 'ok' : 'critical'} label={s.name} />
                <span className="muted">{s.description}</span>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  )
}
