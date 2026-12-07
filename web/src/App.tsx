import { useEffect, useState } from 'react'
import { Sidebar } from './components/Sidebar'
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
    const onHash = () => setRoute(readRoute())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  return (
    <div className="layout">
      <Sidebar current={route} />
      <main className="content">
        {route === 'overview' && <OverviewPage />}
        {route === 'security' && <SecurityPage />}
        {route === 'home' && <HomePage />}
        {route === 'stream' && <SoonPage title="Stream Manager" text="Statistiques Twitch, planning des lives, idées de streams et historique des sessions." />}
        {route === 'gaming' && <SoonPage title="Gaming Tracker" text="Temps de jeu, bibliothèque, objectifs et intégration Steam." />}
      </main>
    </div>
  )
}
