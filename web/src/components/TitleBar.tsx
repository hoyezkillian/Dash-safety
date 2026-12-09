// Barre de titre de l'appli installée (Chrome/Edge > « Installer Dash-safety »).
// Avec « window-controls-overlay » (manifest.webmanifest), Windows ne garde que ses boutons
// réduire/agrandir/fermer : c'est la page qui dessine le reste de la barre, aux couleurs
// de l'outil. Dans un onglet normal, cette barre est masquée (voir index.css).
import { isLive } from '../core/api'
import { logoUrl } from './logo'

export function TitleBar({ page }: { page: string }) {
  return (
    <header className="titlebar" aria-hidden>
      <img className="brand-mark" src={logoUrl} alt="" />
      <span className="titlebar-name">Dash-safety</span>
      <span className="titlebar-page">/ {page}</span>
      <span className="titlebar-status">
        <span className={`status-dot ${isLive ? '' : 'is-demo'}`} />
        {isLive ? 'en direct' : 'démo'}
      </span>
    </header>
  )
}
