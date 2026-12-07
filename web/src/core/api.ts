// Point d'entrée unique des données pour toutes les pages.
//
// Deux modes :
//  - "démo"  : pas de VITE_API_URL → données fictives de mock.ts (c'est le cas sur GitHub Pages)
//  - "agent" : VITE_API_URL défini dans .env.local → vraies données lues sur l'agent Go
//
// Pour l'instant l'agent fournit machines + métriques. Services, événements de sécurité
// et sauvegardes restent fictifs jusqu'aux prochaines étapes.

import { useEffect, useState } from 'react'
import { backups, machines as mockMachines, securityEvents, services, tickMetrics } from './mock'
import type { Machine, Metrics } from './types'

const API_URL = import.meta.env.VITE_API_URL?.replace(/\/$/, '')
const API_TOKEN = import.meta.env.VITE_API_TOKEN ?? ''

/** true quand l'interface est branchée sur un vrai agent */
export const isLive = Boolean(API_URL)

export const getServices = () => services
export const getSecurityEvents = () => securityEvents
export const getBackups = () => backups

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    headers: { Authorization: `Bearer ${API_TOKEN}` },
  })
  if (res.status === 401) throw new Error('Jeton refusé : vérifie VITE_API_TOKEN dans web/.env.local')
  if (!res.ok) throw new Error(`L'agent a répondu ${res.status}`)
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
          e instanceof TypeError ? `Agent injoignable sur ${API_URL} : est-il lancé ?` : (e as Error).message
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
