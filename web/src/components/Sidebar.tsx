import type { Route } from '../App'
import { isLive } from '../core/api'

const items: { route: Route; label: string; icon: string; soon?: boolean }[] = [
  { route: 'overview', label: "Vue d'ensemble", icon: '◎' },
  { route: 'security', label: 'Sécurité', icon: '⛨' },
  { route: 'home', label: 'Home Manager', icon: '▤' },
  { route: 'stream', label: 'Stream', icon: '▶', soon: true },
  { route: 'gaming', label: 'Gaming', icon: '◆', soon: true },
]

export function Sidebar({ current }: { current: Route }) {
  return (
    <nav className="sidebar" aria-label="Navigation principale">
      <div className="brand">
        <img src={`${import.meta.env.BASE_URL}favicon.svg`} alt="" width={26} height={26} />
        <span>Dash-safety</span>
      </div>
      <ul>
        {items.map((it) => (
          <li key={it.route}>
            <a href={`#/${it.route}`} className={current === it.route ? 'active' : ''} aria-current={current === it.route ? 'page' : undefined}>
              <span className="nav-icon" aria-hidden>{it.icon}</span>
              {it.label}
              {it.soon && <span className="soon">bientôt</span>}
            </a>
          </li>
        ))}
      </ul>
      <p className="demo-note">{isLive ? 'Connecté à l’agent' : 'Mode démo · données fictives'}</p>
    </nav>
  )
}
