import { useState } from 'react'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { Block, Boxes, PageHero, Stat, StatusDot } from '../../components/ui'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { formatUptime } from '../../core/format'
import type { Status } from '../../core/types'
import { EventList } from './EventList'

const filters: { value: Status | 'all'; label: string }[] = [
  { value: 'all', label: 'tous' },
  { value: 'critical', label: 'critiques' },
  { value: 'warning', label: 'avertissements' },
  { value: 'ok', label: 'info' },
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
      <PageHero
        path="securite"
        title="Sécurité"
        lede="Connexions, tentatives d’intrusion et services de protection de tes machines."
      />
      <AgentError error={error} />

      <Block label="En bref">
        <Boxes>
          <Stat label="alertes critiques" value={critical} status={critical ? 'critical' : 'ok'} sub="dernières 24 h" />
          <Stat label="échecs de connexion" value={failed} status={failed ? 'warning' : 'ok'} sub="tentatives groupées" />
          <Stat label="ip suspectes" value={suspectIps} sub="à bloquer ?" />
          <Stat label="machines en ligne" value={`${machines.filter((m) => m.online).length}/${machines.length}`} />
        </Boxes>
      </Block>

      <Block label="Historique des événements" action={<DemoBadge />}>
        <div className="filters" role="group" aria-label="Filtrer par gravité">
          <span>filtrer :</span>
          {filters.map((f) => (
            <button key={f.value} type="button" className={`filter-button ${filter === f.value ? 'is-active' : ''}`} aria-pressed={filter === f.value} onClick={() => setFilter(f.value)}>
              {f.label}
            </button>
          ))}
        </div>
        <EventList events={shown} />
      </Block>

      <Block label="Machines surveillées">
        <div className="table-wrap">
          <table>
            <thead><tr><th>machine</th><th>système</th><th>ip</th><th>uptime</th></tr></thead>
            <tbody>
              {machines.map((m) => (
                <tr key={m.id}>
                  <td><StatusDot status={m.online ? 'ok' : 'critical'} label={m.name} /></td>
                  <td>{m.os}</td>
                  <td className="mono">{m.ip}</td>
                  <td>{formatUptime(m.uptimeSeconds)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Block>

      <Block label="Services de protection" action={<DemoBadge />}>
        <ul className="rows">
          {services.filter((s) => ['sshd', 'fail2ban', 'nginx', 'pihole-FTL'].includes(s.name)).map((s) => (
            <li key={s.name}>
              <span className="row-title"><StatusDot status={s.status === 'running' ? 'ok' : 'critical'} label={s.name} /></span>
              <span className="row-meta">{s.status === 'running' ? 'actif' : 'en échec'}</span>
              <p className="row-desc">{s.description}</p>
            </li>
          ))}
        </ul>
      </Block>
    </>
  )
}
