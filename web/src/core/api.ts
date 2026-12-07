// Point d'entrée unique des données pour toutes les pages.
//
// Trois modes :
//  - "intégré" : la page est servie par l'agent lui-même (le .exe). L'agent injecte
//                window.__DASH__ avec le jeton : rien à configurer.
//  - "dev"     : VITE_API_URL + VITE_API_TOKEN dans web/.env.local (pour développer l'interface).
//  - "démo"    : ni l'un ni l'autre → données fictives (c'est le cas sur GitHub Pages).
//
// Services, événements de sécurité et sauvegardes restent fictifs pour l'instant.

import { useEffect, useState } from 'react'
import { backups, machines as mockMachines, securityEvents, services, tickMetrics } from './mock'
import type { Machine, Metrics } from './types'

declare global {
  interface Window {
    __DASH__?: { token: string }
  }
}

const embedded = window.__DASH__
const API_URL = embedded ? '' : import.meta.env.VITE_API_URL?.replace(/\/$/, '')
const API_TOKEN = embedded?.token ?? import.meta.env.VITE_API_TOKEN ?? ''

/** true quand l'interface est branchée sur un vrai agent */
export const isLive = API_URL !== undefined

export const getServices = () => services
export const getSecurityEvents = () => securityEvents
export const getBackups = () => backups

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    headers: { Authorization: `Bearer ${API_TOKEN}` },
  })
  if (res.status === 401) throw new Error('Jeton refusé par l’agent : relance-le, puis recharge la page.')
  if (!res.ok) throw new Error(`L’agent a répondu ${res.status}`)
  return res.json() as Promise<T>
}

export interface SystemState {
  machines: Machine[]
  metrics: Record<string, Metrics>
  /** message d'erreur si l'agent est injoignable, sinon null */
  error: string | null
  loading: boolean
}

/** Hook React : machines + métriques, rafraîchies toutes les `intervalMs` */
export function useSystem(intervalMs = 2000): SystemState {
  const [state, setState] = useState<SystemState>(() =>
    isLive
      ? { machines: [], metrics: {}, error: null, loading: true }
      : { machines: mockMachines, metrics: tickMetrics(), error: null, loading: false },
  )

  useEffect(() => {
    let cancelled = false // évite de mettre à jour une page qu'on a quittée

    async function refresh() {
      if (!isLive) {
        setState((s) => ({ ...s, metrics: tickMetrics() }))
        return
      }
      try {
        const [machines, metrics] = await Promise.all([
          fetchJSON<Machine[]>('/api/machines'),
          fetchJSON<Record<string, Metrics>>('/api/metrics'),
        ])
        if (!cancelled) setState({ machines, metrics, error: null, loading: false })
      } catch (e) {
        const message =
          e instanceof TypeError ? 'Agent injoignable : est-il toujours lancé ?' : (e as Error).message
        if (!cancelled) setState((s) => ({ ...s, error: message, loading: false }))
      }
    }

    if (isLive) refresh()
    const id = setInterval(refresh, intervalMs)
    return () => {
      cancelled = true
      clearInterval(id)
    }
  }, [intervalMs])

  return state
}
