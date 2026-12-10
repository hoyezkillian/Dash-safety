import { useState } from 'react'
import { AgentError } from '../../components/AgentStatus'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Card, Meter, PageHero, Sparkline, StatusDot } from '../../components/ui'
import { useHome, useSecurity, useSystem, useTwitch, useUpdate } from '../../core/api'
import { formatUptime, pct } from '../../core/format'
import { BriefCard } from '../brief/BriefCard'
import { EventList } from '../security/EventList'
import { findIssues } from '../security/issues'
import { findAttention } from './attention'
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
  const home = useHome(30_000)
  const twitch = useTwitch()
  const update = useUpdate()
  const [now] = useState(() => new Date()) // heure d'ouverture de la page : assez précis pour « dans les 24 h »
  const todo = findAttention({ machines, metrics, issues, home: home.data, twitch: twitch.data, update: update.data, now })
  const problems = todo.filter((t) => t.level !== 'ok').length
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
      <BriefCard />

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
        <Card title="À traiter" action={<span className="mono muted">tous modules</span>} flush>
          {todo.length === 0 ? <p className="empty muted">Rien à signaler : sécurité, disques, sauvegardes et lives sont en ordre.</p> : (
            <ul className="items">
              {todo.map((t) => (
                <li key={t.where + t.text} className={`accent-${t.level}`}>
                  <div><a href={t.href}><b>{t.text}</b></a> <span className="muted small">{t.where}</span></div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>
    </>
  )
}
