// Graphique de série temporelle en SVG, sans bibliothèque :
// axes gradués, plusieurs courbes, survol qui affiche la valeur exacte,
// et une ligne de stats (actuel, moyenne, min, max) sous le graphique.
import { useRef, useState, type MouseEvent } from 'react'
import { formatSpan, seriesStats } from '../core/format'

export interface Series {
  label: string
  values: number[]
  /** 'main' = trait plein clair, 'alt' = trait pointillé gris */
  tone?: 'main' | 'alt'
}

export function Chart({ series, max, format, intervalSeconds = 2, height = 150, ticks = 4, timeLabel }: {
  series: Series[]
  /** valeur haute de l'axe ; par défaut le max des données */
  max: number
  format: (v: number) => string
  intervalSeconds?: number
  height?: number
  ticks?: number
  /** repère de temps du point i (par défaut : « il y a … » jusqu'à « maintenant ») */
  timeLabel?: (i: number) => string
}) {
  const ref = useRef<HTMLDivElement>(null)
  const [hover, setHover] = useState<number | null>(null)
  const n = Math.max(2, ...series.map((s) => s.values.length))
  const W = 600
  const x = (i: number, len: number) => ((i + (n - len)) / (n - 1)) * W // aligne les courbes à droite
  const y = (v: number) => height - (Math.min(v, max) / max) * height

  const onMove = (e: MouseEvent) => {
    const box = ref.current?.getBoundingClientRect()
    if (!box) return
    const ratio = Math.min(1, Math.max(0, (e.clientX - box.left) / box.width))
    setHover(Math.round(ratio * (n - 1)))
  }

  const span = (n - 1) * intervalSeconds
  const at = (s: Series, i: number) => s.values[i - (n - s.values.length)]

  return (
    <figure className="chart">
      <div className="chart-plot">
        <div className="chart-y" aria-hidden>
          {Array.from({ length: ticks + 1 }, (_, i) => (
            <span key={i}>{format((max * (ticks - i)) / ticks)}</span>
          ))}
        </div>
        <div className="chart-area" ref={ref} onMouseMove={onMove} onMouseLeave={() => setHover(null)} style={{ height }}>
          <svg viewBox={`0 0 ${W} ${height}`} preserveAspectRatio="none" aria-hidden>
            {Array.from({ length: ticks + 1 }, (_, i) => (
              <line key={i} className="chart-grid" x1={0} x2={W} y1={(height * i) / ticks} y2={(height * i) / ticks} />
            ))}
            {series.map((s) => {
              if (s.values.length === 0) return null
              const pts = s.values.map((v, i) => `${x(i, s.values.length).toFixed(1)},${y(v).toFixed(1)}`)
              const line = `M${pts.join(' L')}`
              const x0 = x(0, s.values.length).toFixed(1)
              return (
                <g key={s.label} className={`chart-series tone-${s.tone ?? 'main'}`}>
                  {(s.tone ?? 'main') === 'main' && <path className="chart-fill" d={`${line} L${W},${height} L${x0},${height} Z`} />}
                  <path className="chart-line" d={line} />
                </g>
              )
            })}
          </svg>
          {hover !== null && (
            <>
              <div className="chart-cursor" style={{ left: `${(hover / (n - 1)) * 100}%` }} />
              <div className={`chart-tip ${hover > n * 0.6 ? 'is-left' : ''}`} style={{ left: `${(hover / (n - 1)) * 100}%` }}>
                <span className="muted">{timeLabel ? timeLabel(hover) : hover === n - 1 ? 'maintenant' : `il y a ${formatSpan((n - 1 - hover) * intervalSeconds)}`}</span>
                {series.map((s) => {
                  const v = at(s, hover)
                  return <span key={s.label}><i className={`swatch tone-${s.tone ?? 'main'}`} />{s.label} <b>{v === undefined ? '—' : format(v)}</b></span>
                })}
              </div>
            </>
          )}
        </div>
        <span aria-hidden />
        <div className="chart-x" aria-hidden>
          <span>{timeLabel ? timeLabel(0) : `−${formatSpan(span)}`}</span>
          <span>{timeLabel ? timeLabel(Math.round((n - 1) / 2)) : `−${formatSpan(span / 2)}`}</span>
          <span>{timeLabel ? timeLabel(n - 1) : 'maintenant'}</span>
        </div>
      </div>
      <figcaption className="chart-stats">
        {series.map((s) => {
          const st = seriesStats(s.values)
          return (
            <span key={s.label} className="chart-stat">
              {series.length > 1 && <><i className={`swatch tone-${s.tone ?? 'main'}`} />{s.label} · </>}
              {!timeLabel && <>actuel <b>{format(st.last)}</b> · </>}moy <b>{format(st.avg)}</b> · min <b>{format(st.min)}</b> · max <b>{format(st.max)}</b>
            </span>
          )
        })}
      </figcaption>
    </figure>
  )
}

/** Une petite barre verticale par cœur logique du processeur */
export function CoreGrid({ values }: { values: number[] }) {
  if (values.length === 0) return null
  return (
    <div className="cores" role="list" aria-label="Charge par cœur">
      {values.map((v, i) => (
        <div key={i} className={`core ${v >= 90 ? 'is-hot' : ''}`} role="listitem" title={`Cœur ${i} : ${Math.round(v)} %`}>
          <div className="core-bar"><div style={{ height: `${Math.min(100, v)}%` }} /></div>
          <span>{i}</span>
        </div>
      ))}
    </div>
  )
}
