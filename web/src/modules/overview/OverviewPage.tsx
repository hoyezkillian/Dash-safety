import { Card, Meter, Sparkline, StatusDot } from '../../components/ui'
import { formatUptime, pct } from '../../core/format'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { EventList } from '../security/EventList'

export function OverviewPage() {
  const { machines, metrics, error } = useSystem()
  const alerts = getSecurityEvents().filter((e) => e.severity !== 'ok')
  const failing = getServices().filter((s) => s.status === 'failed')

  const problems = alerts.filter((a) => a.severity === 'critical').length + failing.length
  return (
    <>
      <h1>Vue d'ensemble</h1>
      <AgentError error={error} />
      <div className={`banner banner-${problems ? 'critical' : 'ok'}`}>
        {problems
          ? `${problems} point${problems > 1 ? 's' : ''} demande${problems > 1 ? 'nt' : ''} ton attention`
          : 'Tout va bien'}
      </div>

      <div className="machines">
        {machines.map((mc) => {
          const m = metrics[mc.id]
          return (
            <Card key={mc.id}>
              <div className="machine-head">
                <StatusDot status={mc.online ? 'ok' : 'critical'} label={mc.name} />
                <span className="muted small">{mc.os} · {formatUptime(mc.uptimeSeconds)}</span>
              </div>
              {m ? (
                <>
                  <div className="kv"><span>CPU</span><span>{m.cpuPercent} %</span></div>
                  <Sparkline values={m.cpuHistory} height={36} />
                  <div className="kv"><span>RAM</span><span>{Math.round(pct(m.ramUsedGb, m.ramTotalGb))} %</span></div>
                  <Meter percent={pct(m.ramUsedGb, m.ramTotalGb)} label="RAM" />
                </>
              ) : (
                <p className="muted">Machine injoignable.</p>
              )}
            </Card>
          )
        })}
      </div>

      <div className="grid-2">
        <Card title="Alertes récentes" action={<><DemoBadge /><a href="#/security">Tout voir</a></>}>
          <EventList events={alerts.slice(0, 4)} />
        </Card>
        <Card title="Services en échec" action={<><DemoBadge /><a href="#/home">Home Manager</a></>}>
          <ul className="list">
            {failing.map((s) => (
              <li key={s.name}>
                <StatusDot status="critical" label={s.name} />
                <span className="muted">{s.machineId}</span>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  )
}
