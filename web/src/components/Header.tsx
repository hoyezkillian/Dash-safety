// En-tête façon barre de terminal, repris du portfolio (khoyez.me) : liens entre crochets, thème clair/sombre.
import { useEffect, useState } from 'react'
import type { Route } from '../App'
import { isLive } from '../core/api'

const items: { route: Route; label: string; soon?: boolean }[] = [
  { route: 'overview', label: 'Vue d’ensemble' },
  { route: 'security', label: 'Sécurité' },
  { route: 'home', label: 'Home' },
  { route: 'stream', label: 'Stream', soon: true },
  { route: 'gaming', label: 'Gaming', soon: true },
]

type Theme = 'dark' | 'light'

function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(() => (document.documentElement.dataset.theme as Theme) || 'dark')
  useEffect(() => {
    document.documentElement.dataset.theme = theme
    try {
      localStorage.setItem('theme', theme)
    } catch {
      /* navigation privée : on ne mémorise pas */
    }
  }, [theme])
  return [theme, () => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))]
}

export function Header({ current }: { current: Route }) {
  const [theme, toggle] = useTheme()
  return (
    <header className="site-header">
      <div className="wrap header-inner">
        <a className="brand" href="#/overview">
          <span className="brand-mark" aria-hidden>DS</span>Dash-safety
        </a>
        <nav className="site-nav" aria-label="Navigation principale">
          {items.map((it) => (
            <a key={it.route} href={`#/${it.route}`} aria-current={current === it.route ? 'page' : undefined} className={it.soon ? 'is-soon' : undefined}>
              {it.label}
            </a>
          ))}
        </nav>
        <div className="header-tools">
          {!isLive && (
            <a className="download" href="https://github.com/hoyezkillian/Dash-safety/releases/latest" target="_blank" rel="noopener noreferrer">
              télécharger ↗
            </a>
          )}
          <span className="mode" title={isLive ? 'Données lues sur ton agent' : 'Données fictives de démonstration'}>
            <span className={`status-dot ${isLive ? '' : 'is-demo'}`} aria-hidden />
            {isLive ? 'live' : 'démo'}
          </span>
          <button className="icon-button" type="button" onClick={toggle} aria-label={theme === 'dark' ? 'Passer en thème clair' : 'Passer en thème sombre'}>
            {theme === 'dark' ? (
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
            ) : (
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" /></svg>
            )}
          </button>
        </div>
      </div>
    </header>
  )
}
