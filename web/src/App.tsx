import { useEffect, useState } from 'react'
import { LandingHeader } from './components/LandingHeader'
import { Sidebar } from './components/Sidebar'
import { isLive } from './core/api'
import { HomePage } from './modules/home/HomePage'
import { LandingPage } from './modules/landing/LandingPage'
import { OverviewPage } from './modules/overview/OverviewPage'
import { SecurityPage } from './modules/security/SecurityPage'
import { SoonPage } from './modules/soon/SoonPage'
import { gamingArt, streamArt } from './modules/soon/art'

export type Route = 'landing' | 'overview' | 'security' | 'home' | 'stream' | 'gaming'
const routes: Route[] = ['overview', 'security', 'home', 'stream', 'gaming']

// Navigation par "hash" (#/security) : fonctionne sur GitHub Pages sans configuration serveur.
// Sans hash : page d'accueil sur le site public, dashboard directement dans l'application (.exe).
function readRoute(): Route {
  const r = window.location.hash.replace('#/', '') as Route
  if (routes.includes(r)) return r
  return isLive ? 'overview' : 'landing'
}

export default function App() {
  const [route, setRoute] = useState<Route>(readRoute)
  useEffect(() => {
    const onHash = () => {
      // les ancres de la page d'accueil (#installer…) ne changent pas de page
      if (!window.location.hash.startsWith('#/') && window.location.hash !== '') return
      setRoute(readRoute())
      window.scrollTo(0, 0)
    }
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  if (route === 'landing') {
    return (
      <>
        <a className="skip-link" href="#contenu">Aller au contenu</a>
        <LandingHeader />
        <main id="contenu" className="landing">
          <LandingPage />
        </main>
        <footer className="site-footer">
          <div className="wrap footer-inner">
            <span>Dash-safety · open source · par Killian Hoyez</span>
            <nav>
              <a href="https://khoyez.me" target="_blank" rel="noopener noreferrer">khoyez.me ↗</a>
              <a href="https://github.com/hoyezkillian/Dash-safety" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
            </nav>
          </div>
        </footer>
      </>
    )
  }

  return (
    <div className="app">
      <a className="skip-link" href="#contenu">Aller au contenu</a>
      <Sidebar current={route} />
      <main id="contenu" className="app-main" key={route}>
        <div className="app-inner">
          {route === 'overview' && <OverviewPage />}
          {route === 'security' && <SecurityPage />}
          {route === 'home' && <HomePage />}
          {route === 'stream' && <SoonPage path="stream" title="Stream Manager" text="Statistiques Twitch, planning des lives, idées de streams, découpe des VOD et historique des sessions." art={streamArt} />}
          {route === 'gaming' && <SoonPage path="gaming" title="Gaming Tracker" text="Temps de jeu, bibliothèque, objectifs et intégration Steam." art={gamingArt} />}
        </div>
      </main>
    </div>
  )
}
