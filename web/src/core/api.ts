// Point d'entrée unique des données pour toutes les pages.
// Aujourd'hui : données fictives. Étape 2 : fetch('/api/...') vers l'agent Go.

import { useEffect, useState } from 'react'
import { backups, machines, securityEvents, services, tickMetrics } from './mock'
import type { Metrics } from './types'

export const getMachines = () => machines
export const getServices = () => services
export const getSecurityEvents = () => securityEvents
export const getBackups = () => backups

/** Hook React : renvoie les métriques de toutes les machines, rafraîchies toutes les `intervalMs` */
export function useLiveMetrics(intervalMs = 2000): Record<string, Metrics> {
  const [metrics, setMetrics] = useState(tickMetrics)
  useEffect(() => {
    const id = setInterval(() => setMetrics(tickMetrics()), intervalMs)
    return () => clearInterval(id)
  }, [intervalMs])
  return metrics
}
