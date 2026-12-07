// Petits composants d'interface réutilisés par tous les modules.
import type { ReactNode } from 'react'
import { levelFor } from '../core/format'
import type { Status } from '../core/types'

export function Card({ title, action, children, className = '' }: {
  title?: string
  action?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <section className={`card ${className}`}>
      {title && (
        <header className="card-head">
          <h2>{title}</h2>
          {action}
        </header>
      )}
      {children}
    </section>
  )
}

export function StatusDot({ status, label }: { status: Status; label?: string }) {
  return (
    <span className={`status status-${status}`}>
      <span className="dot" aria-hidden />
      {label}
    </span>
  )
}

/** Barre de progression colorée selon le seuil (vert / orange / rouge) */
export function Meter({ percent, label }: { percent: number; label?: string }) {
  const level = levelFor(percent)
  return (
    <div className="meter" role="meter" aria-valuenow={Math.round(percent)} aria-valuemin={0} aria-valuemax={100} aria-label={label}>
      <div className={`meter-fill fill-${level}`} style={{ width: `${Math.min(100, percent)}%` }} />
    </div>
  )
}

/** Mini graphique en ligne, dessiné en SVG pur (pas besoin de librairie) */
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

export function Stat({ label, value, sub, status }: { label: string; value: ReactNode; sub?: ReactNode; status?: Status }) {
  return (
    <div className={`stat ${status ? `stat-${status}` : ''}`}>
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value}</span>
      {sub && <span className="stat-sub">{sub}</span>}
    </div>
  )
}
