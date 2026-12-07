import { isLive } from '../core/api'

/** Bandeau d'erreur quand l'agent ne répond pas */
export function AgentError({ error }: { error: string | null }) {
  if (!error) return null
  return <p className="notice notice-critical" role="alert">{error}</p>
}

/** Signale qu'une carte affiche encore des données fictives en mode agent */
export function DemoBadge() {
  if (!isLive) return null
  return <span className="tag" title="Ces données arrivent dans une prochaine étape">démo</span>
}
