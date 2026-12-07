import { AgentError, DemoBadge } from '../../components/AgentStatus'
import { Block, Meter, PageHero, Sparkline, StatusDot } from '../../components/ui'
import { getSecurityEvents, getServices, useSystem } from '../../core/api'
import { formatUptime, pct } from '../../core/format'
import { EventList } from '../security/EventList'

export function OverviewPage() {
  const { machines, metrics, error } = useSystem()
  const alerts = getSecurityEvents().filter((e) => e.severity !== 'ok')
  const failing = getServices().filter((s) => s.status === 'failed')
  const problems = alerts.filter((a) => a.severity === 'critical').length + failing.length

  return (
    <>
      <PageHero
        path="overview"
        title="Vue d’ensemble"
        lede="L’état de tes machines, les alertes de sécurité et les services à surveiller, sur une seule page."
        aside={
          <p className={`availability ${problems ? 'is-critical' : ''}`}>
            <StatusDot status={problems ? 'critical' : 'ok'} />
            {problems ? `${problems} point${problems > 1 ? 's' : ''} à vérifier` : 'Tout va bien'}
          </p>
        }
      />
      <AgentError error={error} />

      <Block label="Machines">
        <div className="boxes boxes-3">
          {machines.map((mc) => {
            const m = metrics[mc.id]
            return (
              <article key={mc.id} className="box">
                <h3><StatusDot status={mc.online ? 'ok' : 'critical'} label={mc.name} /></h3>
                <p className="box-meta">{mc.os} · {formatUptime(mc.uptimeSeconds)}</p>
                {m ? (
                  <>
                    <div className="kv"><span>cpu</span><span>{m.cpuPercent} %</span></div>
                    <Sparkline values={m.cpuHistory} height={36} />
                    <div className="kv"><span>ram</span><span>{Math.round(pct(m.ramUsedGb, m.ramTotalGb))} %</span></div>
                    <Meter percent={pct(m.ramUsedGb, m.ramTotalGb)} label="RAM" />
                  </>
                ) : (
                  <p className="muted">Machine injoignable.</p>
                )}
              </article>
            )
          })}
        </div>
      </Block>

      <Block label="Alertes récentes" action={<><DemoBadge /><a href="#/security">Tout voir →</a></>}>
        <EventList events={alerts.slice(0, 4)} />
      </Block>

      <Block label="Services en échec" action={<><DemoBadge /><a href="#/home">Home →</a></>}>
        <ul className="rows">
          {failing.map((s) => (
            <li key={s.name}>
              <span className="row-title"><StatusDot status="critical" label={s.name} /></span>
              <span className="row-meta">{s.machineId}</span>
              <p className="row-desc">{s.description}</p>
            </li>
          ))}
        </ul>
      </Block>
    </>
  )
}
