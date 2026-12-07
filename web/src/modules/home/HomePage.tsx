import { useState } from 'react'
import { Card, Meter, Sparkline, Stat, StatusDot } from '../../components/ui'
import { formatGb, formatUptime, levelFor, pct, timeAgo } from '../../core/format'
import { getBackups, getServices, isLive, useSystem } from '../../core/api'
import { AgentError, DemoBadge } from '../../components/AgentStatus'

const serviceStatus = { running: 'ok', stopped: 'warning', failed: 'critical' } as const
const serviceLabel = { running: 'actif', stopped: 'arrêté', failed: 'en échec' } as const

export function HomePage() {
  const { machines: allMachines, metrics, error, loading } = useSystem()
  const machines = allMachines.filter((mc) => metrics[mc.id])
  const [selected, setSelected] = useState<string | null>(null)
  const machine = machines.find((mc) => mc.id === selected) ?? machines[0]
  const backups = getBackups()

  if (!machine) {
    return (
      <>
        <h1>Home Manager</h1>
        <AgentError error={error} />
        {loading && <p className="muted">Connexion à l'agent…</p>}
      </>
    )
  }

  const m = metrics[machine.id]
  const ramPct = pct(m.ramUsedGb, m.ramTotalGb)
  // En mode agent, les services ne sont pas encore lus : on montre ceux de la démo
  const services = getServices().filter((s) => s.machineId === (isLive ? 'srv-home' : machine.id))

  return (
    <>
      <div className="page-head">
        <h1>Home Manager</h1>
        <label className="select">
          Machine
          <select value={machine.id} onChange={(e) => setSelected(e.target.value)}>
            {machines.map((mc) => <option key={mc.id} value={mc.id}>{mc.name}</option>)}
          </select>
        </label>
      </div>
      <AgentError error={error} />

      <div className="stats">
        <Stat label="CPU" value={`${m.cpuPercent} %`} status={levelFor(m.cpuPercent)} />
        <Stat label="RAM" value={`${m.ramUsedGb} / ${m.ramTotalGb} Go`} status={levelFor(ramPct)} />
        <Stat label="Uptime" value={formatUptime(machine.uptimeSeconds)} sub={machine.os} />
        <Stat label="Services en échec" value={services.filter((s) => s.status === 'failed').length} status={services.some((s) => s.status === 'failed') ? 'critical' : 'ok'} sub={isLive ? 'démo' : undefined} />
      </div>

      <div className="grid-2">
        <Card title="CPU (60 dernières secondes)">
          <Sparkline values={m.cpuHistory} height={90} />
        </Card>
        <Card title="RAM (60 dernières secondes)">
          <Sparkline values={m.ramHistory} height={90} />
        </Card>

        <Card title="Espace disque">
          <ul className="disks">
            {m.disks.map((d) => {
              const p = pct(d.usedGb, d.totalGb)
              return (
                <li key={d.mount}>
                  <div className="disk-row"><code>{d.mount}</code><span>{formatGb(d.usedGb)} / {formatGb(d.totalGb)} · {Math.round(p)} %</span></div>
                  <Meter percent={p} label={`Disque ${d.mount}`} />
                </li>
              )
            })}
          </ul>
        </Card>

        <Card title="Services" action={<DemoBadge />}>
          {services.length === 0 ? <p className="muted">Aucun service suivi sur cette machine.</p> : (
            <ul className="list">
              {services.map((s) => (
                <li key={s.name}>
                  <StatusDot status={serviceStatus[s.status]} label={s.name} />
                  <span className="muted">{serviceLabel[s.status]}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card title="Sauvegardes" className="span-2" action={<DemoBadge />}>
          <table>
            <thead><tr><th>Sauvegarde</th><th>Dernière exécution</th><th>Taille</th><th>État</th></tr></thead>
            <tbody>
              {backups.map((b) => (
                <tr key={b.name}>
                  <td>{b.name}</td>
                  <td>{timeAgo(b.lastRun)}</td>
                  <td>{b.sizeGb ? formatGb(b.sizeGb) : '—'}</td>
                  <td><StatusDot status={b.status === 'success' ? 'ok' : b.status === 'running' ? 'warning' : 'critical'} label={b.status === 'success' ? 'réussie' : b.status === 'running' ? 'en cours' : 'échouée'} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      </div>
    </>
  )
}
