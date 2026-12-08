import { useState } from 'react'
import { reloadWhenAgentIsBack, requestElevation } from '../../core/api'

// Bouton « Relancer en admin » : l'agent se relance lui-même en administrateur
// (Windows affiche sa fenêtre de confirmation), ce qui débloque le journal de sécurité.
// Pendant la relance, la page perd l'agent une ou deux secondes puis se reconnecte seule.

type Step = 'idle' | 'asking' | 'restarting' | 'cancelled' | 'unsupported' | 'demo' | 'error'

const messages: Record<Exclude<Step, 'idle'>, string> = {
  asking: 'Accepte la demande de Windows (fenêtre « Contrôle de compte d’utilisateur »)…',
  restarting: 'Redémarrage en administrateur… la page va se recharger toute seule.',
  cancelled: 'Relance annulée : Windows n’a pas reçu ton accord.',
  unsupported: 'Relance automatique impossible ici : clic droit sur le .exe › Exécuter en tant qu’administrateur.',
  demo: 'Disponible dans l’application (.exe) : ici, ce sont des données de démonstration.',
  error: 'L’agent n’a pas pu se relancer. Essaie le clic droit sur le .exe › Exécuter en tant qu’administrateur.',
}

export function ElevateButton() {
  const [step, setStep] = useState<Step>('idle')

  async function onClick() {
    setStep('asking')
    try {
      const result = await requestElevation()
      setStep(result)
      if (result === 'restarting') await reloadWhenAgentIsBack()
    } catch {
      setStep('error')
    }
  }

  const busy = step === 'asking' || step === 'restarting'
  return (
    <div className="elevate">
      <button type="button" className="button button-primary button-sm" onClick={onClick} disabled={busy}>
        Relancer en admin
      </button>
      {step !== 'idle' && <p className="muted small" role="status">{messages[step]}</p>}
    </div>
  )
}
