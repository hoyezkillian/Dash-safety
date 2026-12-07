import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Card, Meter, PageHero, Sparkline, StatusDot } from '../../components/ui'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { formatUptime, pct } from '../../core/format'
import { EventList } from '../security/EventList'
import { networkArt } from './networkArt'

export function OverviewPage() {
  const { machines, metrics, error } = useSystem()
  const alerts = getSecurityEvents().filter((e) => e.severity !== 'ok')
  const failing = getServices().filter((s) => s.status === 'failed')
  const problems = alerts.filter((a) => a.severity === 'critical').length + failing.length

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
                  <Sparkline values={m.cpuHistory} height={36} />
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
        <Card title="Alertes récentes" action={<><DemoBadge /><a href="#/security">Sécurité</a></>} flush>
          <EventList events={alerts.slice(0, 4)} />
        </Card>
        <Card title="Services en échec" action={<><DemoBadge /><a href="#/home">Home Manager</a></>} flush>
          <ul className="items">
            {failing.map((s) => (
              <li key={s.name} className="accent-critical">
                <div><b>{s.name}</b> <span className="muted small">{s.machineId}</span></div>
                <div className="muted small">{s.description}</div>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  )
}
