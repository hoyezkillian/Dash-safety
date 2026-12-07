import { useState } from 'react'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Boxes, Card, PageHero, Stat, StatusDot } from '../../components/ui'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { formatUptime } from '../../core/format'
import type { Status } from '../../core/types'
import { EventList } from './EventList'
import { lockArt } from './lockArt'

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
      <AsciiBackdrop art={lockArt} />
      <PageHero path="securite" title="Sécurité" />
      <AgentError error={error} />

      <Boxes>
        <Stat label="Alertes critiques" value={critical} status={critical ? 'critical' : 'ok'} sub="dernières 24 h" />
        <Stat label="Échecs de connexion" value={failed} status={failed ? 'warning' : 'ok'} sub="tentatives groupées" />
        <Stat label="IP suspectes" value={suspectIps} sub="à bloquer ?" />
        <Stat label="Machines en ligne" value={`${machines.filter((m) => m.online).length}/${machines.length}`} />
      </Boxes>

      <div className="grid-main">
        <Card
          title="Historique des événements"
          flush
          action={
            <div className="segmented" role="group" aria-label="Filtrer par gravité">
              <DemoBadge />
              {filters.map((f) => (
                <button key={f.value} type="button" className={filter === f.value ? 'is-active' : ''} aria-pressed={filter === f.value} onClick={() => setFilter(f.value)}>
                  {f.label}
                </button>
              ))}
            </div>
          }
        >
          <EventList events={shown} />
        </Card>

        <div className="stack">
          <Card title="Machines surveillées" flush>
            <ul className="items">
              {machines.map((m) => (
                <li key={m.id}>
                  <div className="item-top">
                    <StatusDot status={m.online ? 'ok' : 'critical'} label={<b>{m.name}</b>} />
                    <span className="mono muted small">{m.ip}</span>
                  </div>
                  <div className="muted small">{m.os} · {formatUptime(m.uptimeSeconds)}</div>
                </li>
              ))}
            </ul>
          </Card>
          <Card title="Services de protection" action={<DemoBadge />} flush>
            <ul className="items">
              {services.filter((s) => ['sshd', 'fail2ban', 'nginx', 'pihole-FTL'].includes(s.name)).map((s) => (
                <li key={s.name}>
                  <div className="item-top">
                    <StatusDot status={s.status === 'running' ? 'ok' : 'critical'} label={<b>{s.name}</b>} />
                    <span className="muted small">{s.status === 'running' ? 'actif' : 'en échec'}</span>
                  </div>
                  <div className="muted small">{s.description}</div>
                </li>
              ))}
            </ul>
          </Card>
        </div>
      </div>
    </>
  )
}
