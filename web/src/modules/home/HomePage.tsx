import { useState } from 'react'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { Boxes, Card, Meter, PageHero, Sparkline, Stat, StatusDot } from '../../components/ui'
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

  if (!machine) {
    return (
      <>
        <PageHero path="home" title="Home Manager" />
        <AgentError error={error} />
        {loading && <p className="empty">Connexion à l’agent…</p>}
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
        aside={
          machines.length > 1 ? (
            <div className="segmented" role="group" aria-label="Machine">
              {machines.map((mc) => (
                <button key={mc.id} type="button" className={mc.id === machine.id ? 'is-active' : ''} aria-pressed={mc.id === machine.id} onClick={() => setSelected(mc.id)}>
                  {mc.name}
                </button>
              ))}
            </div>
          ) : (
            <span className="pill"><StatusDot status="ok" />{machine.name}</span>
          )
        }
      />
      <AgentError error={error} />

      <Boxes>
        <Stat label="CPU" value={`${m.cpuPercent} %`} status={levelFor(m.cpuPercent)} />
        <Stat label="RAM" value={`${m.ramUsedGb} / ${m.ramTotalGb} Go`} status={levelFor(ramPct)} />
        <Stat label="Uptime" value={formatUptime(machine.uptimeSeconds)} sub={machine.os} />
        <Stat label="Services en échec" value={services.filter((s) => s.status === 'failed').length} status={services.some((s) => s.status === 'failed') ? 'critical' : 'ok'} sub={isLive ? 'démo' : undefined} />
      </Boxes>

      <div className="grid-2">
        <Card title="CPU" action={<span className="mono muted">60 s</span>}>
          <Sparkline values={m.cpuHistory} height={80} />
        </Card>
        <Card title="RAM" action={<span className="mono muted">60 s</span>}>
          <Sparkline values={m.ramHistory} height={80} />
        </Card>
        <Card title="Espace disque">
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
        <Card title="Services" action={<DemoBadge />} flush>
          {services.length === 0 ? <p className="empty">Aucun service suivi sur cette machine.</p> : (
            <ul className="items">
              {services.map((s) => (
                <li key={s.name}>
                  <div className="item-top">
                    <StatusDot status={serviceStatus[s.status]} label={<b>{s.name}</b>} />
                    <span className="muted small">{serviceLabel[s.status]}</span>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <Card title="Sauvegardes" action={<DemoBadge />} flush className="mt">
        <div className="table-wrap">
          <table>
            <thead><tr><th>Sauvegarde</th><th>Dernière exécution</th><th>Taille</th><th>État</th></tr></thead>
            <tbody>
              {backups.map((b) => (
                <tr key={b.name}>
                  <td>{b.name}</td>
                  <td className="muted">{timeAgo(b.lastRun)}</td>
                  <td className="muted">{b.sizeGb ? formatGb(b.sizeGb) : '—'}</td>
                  <td><StatusDot status={b.status === 'success' ? 'ok' : b.status === 'running' ? 'warning' : 'critical'} label={b.status === 'success' ? 'réussie' : b.status === 'running' ? 'en cours' : 'échouée'} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </>
  )
}
