import { AgentError } from '../../components/AgentStatus'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Card, Meter, PageHero, Sparkline, StatusDot } from '../../components/ui'
import { useSecurity, useSystem } from '../../core/api'
import { formatUptime, pct } from '../../core/format'
import { EventList } from '../security/EventList'
import { findIssues } from '../security/issues'
import { networkArt } from './networkArt'

export function OverviewPage() {
  const { machines, metrics, error } = useSystem()
  const { reports } = useSecurity()
  const reportList = Object.values(reports)
  const alerts = reportList
    .flatMap((r) => r.events.items)
    .filter((e) => e.severity !== 'ok')
    .sort((a, b) => b.time.localeCompare(a.time))
  const issues = reportList.flatMap((r) => findIssues(r).map((i) => ({ ...i, machine: r.machineId })))
  const offline = machines.filter((m) => !m.online)
  const problems = issues.length + offline.length
  const logClosed = reportList.find((r) => !r.events.available)

  return (
    <>
      <AsciiBackdrop art={networkArt} />
      <PageHero
        path="overview"
        title="Vue d’ensemble"
        aside={
          <span className={`pill ${problems ? 'is-critical' : ''}`}>
            <StatusDot status={problems ? 'critical' : 'ok'} />
            {problems ? `${problems} point${problems > 1 ? 's' : ''} à vérifier` : 'Tout va bien'}
          </span>
        }
      />
      <AgentError error={error} />

      <div className="machines">
        {machines.map((mc) => {
          const m = metrics[mc.id]
          return (
            <Card key={mc.id} title={mc.name} action={<span className="mono muted">{mc.os}</span>}>
              <p className="machine-meta"><StatusDot status={mc.online ? 'ok' : 'critical'} label={mc.online ? `en ligne · ${formatUptime(mc.uptimeSeconds)}` : 'hors ligne'} /></p>
              {m ? (
                <>
                  <div className="kv"><span>cpu</span><span>{m.cpuPercent} %</span></div>
                  <Sparkline values={m.cpuHistory.slice(-40)} height={36} />
                  <div className="kv"><span>ram</span><span>{Math.round(pct(m.ramUsedGb, m.ramTotalGb))} %</span></div>
                  <Meter percent={pct(m.ramUsedGb, m.ramTotalGb)} label="RAM" />
                </>
              ) : (
                <p className="empty">Machine injoignable.</p>
              )}
            </Card>
          )
        })}
      </div>

      <div className="grid-main">
        <Card title="Alertes récentes" action={<a href="#/security">Sécurité</a>} flush>
          {alerts.length === 0 && logClosed
            ? <p className="empty muted">{logClosed.events.reason}</p>
            : <EventList events={alerts.slice(0, 5)} empty="Aucune alerte ces dernières 24 h." />}
        </Card>
        <Card title="Points à vérifier" action={<a href="#/security">Détails</a>} flush>
          {issues.length + offline.length === 0 ? <p className="empty muted">Antivirus, pare-feu et services de sécurité sont en place.</p> : (
            <ul className="items">
              {offline.map((m) => (
                <li key={m.id} className="accent-critical"><div><b>{m.name}</b> <span className="muted small">hors ligne</span></div></li>
              ))}
              {issues.map((i) => (
                <li key={i.machine + i.text} className={`accent-${i.level}`}>
                  <div><b>{i.text}</b> <span className="muted small">{i.machine}</span></div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>
    </>
  )
}
