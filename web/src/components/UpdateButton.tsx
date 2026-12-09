import { useState } from 'react'
import { applyUpdate, isLive, useUpdate } from '../core/api'

// Bas de la barre latérale, juste au-dessus du trait : la version de Dash-safety, toujours
// visible, et le bouton « Mettre à jour » quand une release plus récente existe sur GitHub.
// L'agent télécharge alors le nouveau .exe, le met à la place de l'ancien et redémarre.
export function UpdateButton() {
  const { data } = useUpdate()
  const [state, setState] = useState<{ busy: boolean; error: string }>({ busy: false, error: '' })

  // Site de démo : pas d'agent, on affiche la dernière version publiée au moment du build.
  if (!isLive) {
    return __APP_VERSION__ ? <p className="side-version">Dash-safety {__APP_VERSION__} · démo</p> : null
  }
  if (!data) return null
  const info = data

  if (!data.available) {
    const status = !data.supported ? 'développement' : data.error ? 'vérification impossible' : 'à jour'
    return (
      <p className="side-version" title={data.error || undefined}>
        Dash-safety {data.current} · {status}
      </p>
    )
  }

  async function onClick() {
    setState({ busy: true, error: '' })
    try {
      await applyUpdate(info.current)
    } catch (e) {
      setState({ busy: false, error: (e as Error).message })
    }
  }

  return (
    <div className="side-update">
      <button type="button" className="button button-primary button-sm" onClick={onClick} disabled={state.busy}>
        {state.busy ? 'Installation…' : `Mettre à jour (${data.latest})`}
      </button>
      <p className="muted small" role="status">
        {state.busy ? 'Téléchargement puis redémarrage : la page se recharge toute seule.' : state.error || `Version actuelle : ${data.current}`}
      </p>
    </div>
  )
}
