import { useState } from 'react'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Chart, CoreGrid } from '../../components/Chart'
import { Boxes, Card, Meter, PageHero, Stat, StatusDot } from '../../components/ui'
import { getBackups, useHardware, useSecurity, useSystem } from '../../core/api'
import { formatGb, formatRate, formatUptime, levelFor, niceCeilBytes, pct, timeAgo } from '../../core/format'
import { HardwareCard } from './HardwareCard'
import { rackArt } from './rackArt'

const percent = (v: number) => `${Math.round(v)} %`

export function HomePage() {
  const { machines: allMachines, metrics, error, loading } = useSystem()
  const hardware = useHardware()
  const { reports } = useSecurity(15_000)
  const machines = allMachines.filter((mc) => metrics[mc.id])
  const [selected, setSelected] = useState<string | null>(null)
  const machine = machines.find((mc) => mc.id === selected) ?? machines[0]
  const backups = getBackups()

  if (!machine) {
    return (
      <>
        <AsciiBackdrop art={rackArt} />
        <PageHero path="home" title="Home Manager" />
        <AgentError error={error} />
        {loading && <p className="empty">Connexion à l’agent…</p>}
      </>
    )
  }

  const m = metrics[machine.id]
  const hw = hardware[machine.id]
  const ramPct = pct(m.ramUsedGb, m.ramTotalGb)
  const step = m.intervalSeconds || 2
  const services = reports[machine.id]?.services
  const ramModule = hw?.memory.modules[0]
  const netMax = niceCeilBytes(Math.max(1024, ...m.netRxHistory, ...m.netTxHistory))
  const ioMax = niceCeilBytes(Math.max(1024, ...m.diskReadHistory, ...m.diskWriteHistory))

  return (
    <>
      {/* les LED de la baie clignotent plus vite quand le CPU travaille */}
      <AsciiBackdrop art={rackArt} speed={0.5 + m.cpuPercent / 40} />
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
        <Stat label="CPU" value={`${m.cpuPercent} %`} status={levelFor(m.cpuPercent)} sub={hw ? `${hw.cpu.cores} cœurs · ${hw.cpu.threads} threads` : undefined} />
        <Stat label="RAM" value={`${m.ramUsedGb} / ${m.ramTotalGb} Go`} status={levelFor(ramPct)} sub={ramModule ? `${ramModule.type} · ${ramModule.speedMhz} MHz` : `${Math.round(ramPct)} % utilisés`} />
        <Stat label="Uptime" value={formatUptime(machine.uptimeSeconds)} sub={machine.os} />
        <Stat label="Processus" value={m.processes} sub={`${m.cpuPerCore.length} cœurs logiques`} />
      </Boxes>

      <Card title={hw?.cpu.model || 'Processeur'} action={<span className="mono muted">CPU · {Math.round(((m.cpuHistory.length - 1) * step) / 60) || 1} min</span>}>
        <Chart series={[{ label: 'CPU', values: m.cpuHistory }]} max={100} format={percent} intervalSeconds={step} height={170} />
        <CoreGrid values={m.cpuPerCore} />
      </Card>

      <div className="grid-2 mt">
        <Card title="Mémoire" action={<span className="mono muted">{m.ramUsedGb} / {m.ramTotalGb} Go</span>}>
          <p className="kv-row">
            <span>libre <b>{(m.ramTotalGb - m.ramUsedGb).toFixed(1)} Go</b></span>
            <span>swap <b>{m.swapUsedGb} / {m.swapTotalGb} Go</b></span>
          </p>
          <Chart series={[{ label: 'RAM', values: m.ramHistory }]} max={100} format={percent} intervalSeconds={step} height={110} ticks={2} />
        </Card>
        <Card title="Réseau" action={<span className="mono muted">↓ {formatRate(m.netRxBps)} · ↑ {formatRate(m.netTxBps)}</span>}>
          <Chart
            series={[{ label: 'reçu', values: m.netRxHistory }, { label: 'envoyé', values: m.netTxHistory, tone: 'alt' }]}
            max={netMax}
            format={formatRate}
            intervalSeconds={step}
            height={130}
            ticks={2}
          />
        </Card>
        <Card title="Activité des disques" action={<span className="mono muted">lu {formatRate(m.diskReadBps)} · écrit {formatRate(m.diskWriteBps)}</span>}>
          <Chart
            series={[{ label: 'lecture', values: m.diskReadHistory }, { label: 'écriture', values: m.diskWriteHistory, tone: 'alt' }]}
            max={ioMax}
            format={formatRate}
            intervalSeconds={step}
            height={130}
            ticks={2}
          />
        </Card>
        <Card title="Espace disque">
          <ul className="disks">
            {m.disks.map((d) => {
              const p = pct(d.usedGb, d.totalGb)
              return (
                <li key={d.mount}>
                  <div className="disk-row"><span className="mono">{d.mount} <span className="muted">{d.fs}</span></span><span>{formatGb(d.usedGb)} / {formatGb(d.totalGb)} · {Math.round(p)} %</span></div>
                  <Meter percent={p} label={`Disque ${d.mount}`} />
                </li>
              )
            })}
          </ul>
        </Card>
      </div>

      <HardwareCard hw={hw} />

      <div className="grid-2 mt">
        <Card title="Services" action={services?.available && <a href="#/security">{services.running} actifs / {services.total}</a>} flush>
          {!services || services.items.length === 0 ? <p className="empty muted">Aucun service suivi sur cette machine.</p> : (
            <ul className="items">
              {services.items.map((s) => {
                const okState = s.expected === '' || (s.expected === 'running' ? s.state === 'running' : s.state !== 'running')
                return (
                  <li key={s.name}>
                    <div className="item-top">
                      <StatusDot status={s.state === 'failed' ? 'critical' : okState ? 'ok' : 'warning'} label={<b>{s.displayName || s.name}</b>} />
                      <span className="muted small">{s.state === 'running' ? 'actif' : s.state === 'failed' ? 'en échec' : 'arrêté'}</span>
                    </div>
                  </li>
                )
              })}
            </ul>
          )}
        </Card>
        <Card title="Sauvegardes" action={<DemoBadge />} flush>
          <div className="table-wrap">
            <table>
              <thead><tr><th>Sauvegarde</th><th>Dernière</th><th>Taille</th><th>État</th></tr></thead>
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
      </div>
    </>
  )
}
