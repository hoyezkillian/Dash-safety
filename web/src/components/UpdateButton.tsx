import { useState } from 'react'
import { applyUpdate, useUpdate } from '../core/api'

// Bouton « Mettre à jour » de la barre latérale : visible seulement quand une release
// plus récente existe sur GitHub. L'agent télécharge, remplace son .exe et redémarre.
export function UpdateButton() {
  const { data } = useUpdate()
  const [state, setState] = useState<{ busy: boolean; error: string }>({ busy: false, error: '' })
  if (!data?.available) return null

  async function onClick() {
    setState({ busy: true, error: '' })
    try {
      await applyUpdate(data!.current)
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
