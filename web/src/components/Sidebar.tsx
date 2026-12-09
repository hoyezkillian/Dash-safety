// Barre latérale de l'outil (inspirée d'Hermes), aux couleurs du portfolio.
import type { ReactNode } from 'react'
import type { Route } from '../App'
import { isLive, logout, needsLogin } from '../core/api'
import { IconGamepad, IconGrid, IconHome, IconLock, IconMoon, IconServer, IconShield, IconSliders, IconSun, IconTwitch } from './icons'
import { useTheme } from './theme'
import { InstallButton } from './InstallButton'
import { UpdateButton } from './UpdateButton'
import { logoUrl } from './logo'

const items: { route: Route; label: string; icon: ReactNode; soon?: boolean }[] = [
  { route: 'overview', label: 'Vue d’ensemble', icon: <IconGrid /> },
  { route: 'security', label: 'Sécurité', icon: <IconShield /> },
  { route: 'home', label: 'Home Manager', icon: <IconServer /> },
  { route: 'stream', label: 'Stream', icon: <IconTwitch /> },
  { route: 'gaming', label: 'Gaming', icon: <IconGamepad /> },
]

export function Sidebar({ current }: { current: Route }) {
  const [theme, toggle] = useTheme()
  return (
    <aside className="sidebar">
      <a className="side-brand" href={isLive ? '#/overview' : '#/'}>
        <img className="brand-mark" src={logoUrl} alt="" />
        <span>Dash-safety</span>
      </a>
      <nav aria-label="Modules">
        <ul>
          {items.map((it) => (
            <li key={it.route}>
              <a href={`#/${it.route}`} aria-current={current === it.route ? 'page' : undefined}>
                {it.icon}
                <span>{it.label}</span>
                {it.soon && <span className="kbd">bientôt</span>}
              </a>
            </li>
          ))}
        </ul>
      </nav>

      <div className="side-foot">
        <UpdateButton />
        <div className="side-bottom">
          {!isLive && (
            <a className="side-link" href="#/">
              <IconHome />
              <span>Accueil du site</span>
            </a>
          )}
          <InstallButton />
          <a className="side-link" href="#/setup" aria-current={current === 'setup' ? 'page' : undefined}>
            <IconSliders />
            <span>Premier lancement</span>
          </a>
          <button className="side-link" type="button" onClick={toggle}>
            {theme === 'dark' ? <IconSun /> : <IconMoon />}
            <span>{theme === 'dark' ? 'Thème clair' : 'Thème sombre'}</span>
          </button>
          {needsLogin && (
            <button className="side-link" type="button" onClick={logout}>
              <IconLock />
              <span>Se déconnecter</span>
            </button>
          )}
          <p className="side-mode">
            <span className={`status-dot ${isLive ? '' : 'is-demo'}`} aria-hidden />
            {isLive ? 'Connecté à l’agent' : 'Démo · données fictives'}
          </p>
        </div>
      </div>
    </aside>
  )
}
