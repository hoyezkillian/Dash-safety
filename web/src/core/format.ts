import type { Status } from './types'

export const pct = (used: number, total: number) => (total === 0 ? 0 : (used / total) * 100)

/** Seuils communs : au-delà de 75 % on avertit, au-delà de 90 % c'est critique */
export const levelFor = (percent: number): Status =>
  percent >= 90 ? 'critical' : percent >= 75 ? 'warning' : 'ok'

export function formatUptime(seconds: number) {
  if (seconds <= 0) return 'hors ligne'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  if (d > 0) return `${d} j ${h} h`
  if (h > 0) return `${h} h`
  return `${Math.max(1, Math.floor(seconds / 60))} min`
}

export function formatGb(gb: number) {
  return gb >= 1000 ? `${(gb / 1000).toFixed(1)} To` : `${gb.toFixed(gb < 10 ? 1 : 0)} Go`
}

const rtf = new Intl.RelativeTimeFormat('fr', { numeric: 'auto' })
export function timeAgo(iso: string) {
  const minutes = Math.round((Date.now() - new Date(iso).getTime()) / 60_000)
  if (minutes < 60) return rtf.format(-minutes, 'minute')
  const hours = Math.round(minutes / 60)
  if (hours < 48) return rtf.format(-hours, 'hour')
  return rtf.format(-Math.round(hours / 24), 'day')
}
