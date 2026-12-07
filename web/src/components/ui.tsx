// Petits composants d'interface réutilisés par tous les modules (DA du portfolio).
import type { ReactNode } from 'react'
import { levelFor } from '../core/format'
import type { Status } from '../core/types'

/** Haut de page : chemin façon terminal (~ / securite), grand titre, phrase d'intro */
export function PageHero({ path, title, lede, aside }: { path: string; title: string; lede?: string; aside?: ReactNode }) {
  return (
    <header className="page-hero">
      <p className="crumbs">
        <a href="#/overview">~</a>
        <span aria-hidden>/</span>
        <span aria-current="page">{path}</span>
      </p>
      <div className="hero-row">
        <h1>{title}</h1>
        {aside}
      </div>
      {lede && <p className="lede">{lede}</p>}
    </header>
  )
}

/** Section numérotée automatiquement : « [01] Titre ───────── » */
export function Block({ label, action, children }: { label: string; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="block">
      <div className="block-top">
        <p className="label">{label}</p>
        {action && <div className="block-action">{action}</div>}
      </div>
      {children}
    </section>
  )
}

/** Case encadrée ; le titre s'affiche comme « > titre » */
export function Card({ title, action, children, className = '' }: {
  title?: string
  action?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <article className={`card ${className}`}>
      {title && (
        <header className="card-head">
          <h2>{title}</h2>
          {action}
        </header>
      )}
      {children}
    </article>
  )
}

export function StatusDot({ status, label }: { status: Status; label?: ReactNode }) {
  return (
    <span className={`status status-${status}`}>
      <span className="dot" aria-hidden />
      {label}
    </span>
  )
}

/** Barre de progression colorée selon le seuil */
export function Meter({ percent, label }: { percent: number; label?: string }) {
  const level = levelFor(percent)
  return (
    <div className="meter" role="meter" aria-valuenow={Math.round(percent)} aria-valuemin={0} aria-valuemax={100} aria-label={label}>
      <div className={`meter-fill fill-${level}`} style={{ width: `${Math.min(100, percent)}%` }} />
    </div>
  )
}

/** Mini graphique en ligne, dessiné en SVG pur */
export function Sparkline({ values, max = 100, height = 48 }: { values: number[]; max?: number; height?: number }) {
  const w = 200
  const step = w / Math.max(1, values.length - 1)
  const pts = values.map((v, i) => `${(i * step).toFixed(1)},${(height - (v / max) * height).toFixed(1)}`)
  const line = `M${pts.join(' L')}`
  const area = `${line} L${w},${height} L0,${height} Z`
  return (
    <svg className="spark" viewBox={`0 0 ${w} ${height}`} preserveAspectRatio="none" aria-hidden>
      <path d={area} className="spark-area" />
      <path d={line} className="spark-line" />
    </svg>
  )
}

/** Grille de cases numérotées (01, 02…) comme sur le portfolio */
export function Boxes({ children, cols = 4 }: { children: ReactNode; cols?: 2 | 3 | 4 }) {
  return <div className={`boxes boxes-${cols}`}>{children}</div>
}

export function Stat({ label, value, sub, status }: { label: string; value: ReactNode; sub?: ReactNode; status?: Status }) {
  return (
    <div className={`stat ${status ? `stat-${status}` : ''}`}>
      <span className="stat-label">{status && <span className="dot" aria-hidden />}{label}</span>
      <span className="stat-value">{value}</span>
      {sub && <span className="stat-sub">{sub}</span>}
    </div>
  )
}
