import { useEffect, useState } from 'react'
import { Header } from './components/Header'
import { HomePage } from './modules/home/HomePage'
import { OverviewPage } from './modules/overview/OverviewPage'
import { SecurityPage } from './modules/security/SecurityPage'
import { SoonPage } from './modules/soon/SoonPage'

export type Route = 'overview' | 'security' | 'home' | 'stream' | 'gaming'
const routes: Route[] = ['overview', 'security', 'home', 'stream', 'gaming']

// Navigation par "hash" (#/security) : fonctionne sur GitHub Pages sans configuration serveur.
function readRoute(): Route {
  const r = window.location.hash.replace('#/', '') as Route
  return routes.includes(r) ? r : 'overview'
}

export default function App() {
  const [route, setRoute] = useState<Route>(readRoute)
  useEffect(() => {
    const onHash = () => {
      setRoute(readRoute())
      window.scrollTo(0, 0)
    }
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  return (
    <>
      <a className="skip-link" href="#contenu">Aller au contenu</a>
      <Header current={route} />
      <main id="contenu" className="wrap" key={route}>
        {route === 'overview' && <OverviewPage />}
        {route === 'security' && <SecurityPage />}
        {route === 'home' && <HomePage />}
        {route === 'stream' && <SoonPage path="stream" title="Stream Manager" text="Statistiques Twitch, planning des lives, idées de streams et historique des sessions." />}
        {route === 'gaming' && <SoonPage path="gaming" title="Gaming Tracker" text="Temps de jeu, bibliothèque, objectifs et intégration Steam." />}
      </main>
      <footer className="site-footer">
        <div className="wrap footer-inner">
          <span>Dash-safety · auto-hébergé</span>
          <nav>
            <a href="https://khoyez.me" target="_blank" rel="noopener noreferrer">khoyez.me ↗</a>
            <a href="https://github.com/hoyezkillian/Dash-safety" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
          </nav>
        </div>
      </footer>
    </>
  )
}
