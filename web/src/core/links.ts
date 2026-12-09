// Liens externes (YouTube, Steam, Twitch…) dans l'appli : la fenêtre « Application » est une
// fenêtre Edge/Chrome en mode --app, qui ouvrirait ces liens dans Edge (et sa demande de
// connexion Microsoft). On demande plutôt à l'agent de les passer au navigateur par défaut.
import { isLive, needsLogin, send } from './api'
import { isExternal } from './url'

/** Actif seulement dans l'appli, sur le PC lui-même (pas sur le site de démo ni à distance). */
export function shouldRouteLinks(hostname = window.location.hostname): boolean {
  return isLive && !needsLogin && ['127.0.0.1', 'localhost', '[::1]'].includes(hostname)
}

export function installExternalLinks() {
  if (!shouldRouteLinks()) return
  document.addEventListener('click', (e) => {
    if (e.defaultPrevented || e.button !== 0) return
    const a = (e.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null
    if (!a || !isExternal(a.href, window.location.origin)) return
    e.preventDefault()
    // En cas d'échec (agent ancien, réseau…), on retombe sur l'ouverture classique.
    send('POST', '/api/open', { url: a.href }).catch(() => window.open(a.href, '_blank', 'noopener'))
  })
}
