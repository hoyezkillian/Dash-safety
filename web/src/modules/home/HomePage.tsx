import { useState } from 'react'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { Block, Boxes, Card, Meter, PageHero, Sparkline, Stat, StatusDot } from '../../components/ui'
import { getBackups, getServices, isLive, useSystem } from '../../core/api'
import { formatGb, formatUptime, levelFor, pct, timeAgo } from '../../core/format'

const serviceStatus = { running: 'ok', stopped: 'warning', failed: 'critical' } as const
const serviceLabel = { running: 'actif', stopped: 'arrêté', failed: 'en échec' } as const

export function HomePage() {
  const { machines: allMachines, metrics, error, loading } = useSystem()
  const machines = allMachines.filter((mc) => metrics[mc.id])
  const [selected, setSelected] = useState<string | null>(null)
  const machine = machines.find((mc) => mc.id === selected) ?? machines[0]
  const backups = getBackups()
  const lede = 'Ressources, stockage, services et sauvegardes de ton serveur, en direct.'

  if (!machine) {
    return (
      <>
        <PageHero path="home" title="Home Manager" lede={lede} />
        <AgentError error={error} />
        {loading && <p className="muted">Connexion à l’agent…</p>}
      </>
    )
  }

  const m = metrics[machine.id]
  const ramPct = pct(m.ramUsedGb, m.ramTotalGb)
  // En mode agent, les services ne sont pas encore lus : on montre ceux de la démo
  const services = getServices().filter((s) => s.machineId === (isLive ? 'srv-home' : machine.id))

  return (
    <>
      <PageHero
        path={`home/${machine.name}`}
        title="Home Manager"
        lede={lede}
        aside={
          <label className="select">
            machine
            <select value={machine.id} onChange={(e) => setSelected(e.target.value)}>
              {machines.map((mc) => <option key={mc.id} value={mc.id}>{mc.name}</option>)}
            </select>
          </label>
        }
      />
      <AgentError error={error} />

      <Block label="En bref">
        <Boxes>
          <Stat label="cpu" value={`${m.cpuPercent} %`} status={levelFor(m.cpuPercent)} />
          <Stat label="ram" value={`${m.ramUsedGb} / ${m.ramTotalGb} Go`} status={levelFor(ramPct)} />
          <Stat label="uptime" value={formatUptime(machine.uptimeSeconds)} sub={machine.os} />
          <Stat label="services en échec" value={services.filter((s) => s.status === 'failed').length} status={services.some((s) => s.status === 'failed') ? 'critical' : 'ok'} sub={isLive ? 'démo' : undefined} />
        </Boxes>
      </Block>

      <Block label="Activité · 60 dernières secondes">
        <div className="grid-2">
          <Card title="cpu">
            <Sparkline values={m.cpuHistory} height={90} />
          </Card>
          <Card title="ram">
            <Sparkline values={m.ramHistory} height={90} />
          </Card>
        </div>
      </Block>

      <Block label="Stockage et services">
        <div className="grid-2">
          <Card title="espace disque">
            <ul className="disks">
              {m.disks.map((d) => {
                const p = pct(d.usedGb, d.totalGb)
                return (
                  <li key={d.mount}>
                    <div className="disk-row"><span className="mono">{d.mount}</span><span>{formatGb(d.usedGb)} / {formatGb(d.totalGb)} · {Math.round(p)} %</span></div>
                    <Meter percent={p} label={`Disque ${d.mount}`} />
                  </li>
                )
              })}
            </ul>
          </Card>
          <Card title="services" action={<DemoBadge />}>
            {services.length === 0 ? <p className="muted">Aucun service suivi sur cette machine.</p> : (
              <ul className="list">
                {services.map((s) => (
                  <li key={s.name}>
                    <StatusDot status={serviceStatus[s.status]} label={s.name} />
                    <span className="muted mono">{serviceLabel[s.status]}</span>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      </Block>

      <Block label="Sauvegardes" action={<DemoBadge />}>
        <div className="table-wrap">
          <table>
            <thead><tr><th>sauvegarde</th><th>dernière exécution</th><th>taille</th><th>état</th></tr></thead>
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
        </div>
      </Block>
    </>
  )
}
