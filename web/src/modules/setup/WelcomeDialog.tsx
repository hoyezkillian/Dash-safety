import { useEffect, useRef, useState } from 'react'
import { IconGamepad, IconGrid, IconServer, IconShield, IconTwitch } from '../../components/icons'
import { logoUrl } from '../../components/logo'
import { closeWelcome, shouldShowWelcome } from './steps'

// Fenêtre de bienvenue, au démarrage de l'appli : ce que fait l'outil et par où commencer.
// <dialog> natif : focus gardé dans la fenêtre, Échap pour fermer, fond assombri.
const modules = [
  { icon: <IconGrid />, name: 'Vue d’ensemble', text: 'l’état de ton PC en un coup d’œil, avec les widgets que tu choisis.' },
  { icon: <IconShield />, name: 'HUNE Security', text: 'connexions, ports ouverts, antivirus, score de risque.' },
  { icon: <IconServer />, name: 'HUNE Network', text: 'processeur, mémoire, disques et sauvegardes.' },
  { icon: <IconTwitch />, name: 'HUNE Studio', text: 'statistiques, planning et idées pour ta chaîne Twitch.' },
  { icon: <IconGamepad />, name: 'HUNE Gaming', text: 'ta bibliothèque Steam, tes objectifs et des tutos par IA.' },
]

export function WelcomeDialog() {
  const ref = useRef<HTMLDialogElement>(null)
  const [hide, setHide] = useState(false)

  useEffect(() => {
    if (shouldShowWelcome()) ref.current?.showModal()
  }, [])

  const close = (to?: string) => {
    closeWelcome(hide)
    ref.current?.close()
    if (to) window.location.hash = to
  }

  return (
    <dialog ref={ref} className="welcome" aria-labelledby="welcome-title" onCancel={() => closeWelcome(hide)}>
      <div className="welcome-head">
        <img src={logoUrl} alt="" width={44} height={44} />
        <div>
          <h2 id="welcome-title">Bienvenue sur Hune</h2>
          <p className="muted">Ton tableau de bord tout-en-un. Il tourne sur ton PC : tes données ne partent nulle part.</p>
        </div>
      </div>
      <ul className="welcome-modules">
        {modules.map((m) => (
          <li key={m.name}>{m.icon}<span><b>{m.name}</b> : {m.text}</span></li>
        ))}
      </ul>
      <p className="welcome-next">
        <b>Pour bien démarrer</b>, branche tes services en quelques minutes : alertes Discord, Twitch, Steam, IA.
        Tout est facultatif, et tu peux y revenir avec « Premier lancement » en bas du menu.
      </p>
      <div className="welcome-actions">
        <label className="check small"><input type="checkbox" checked={hide} onChange={(e) => setHide(e.target.checked)} /> Ne plus afficher au démarrage</label>
        <button type="button" className="button button-sm" onClick={() => close()}>Explorer d’abord</button>
        <button type="button" className="button button-primary button-sm" autoFocus onClick={() => close('#/setup')}>Configurer maintenant</button>
      </div>
    </dialog>
  )
}
