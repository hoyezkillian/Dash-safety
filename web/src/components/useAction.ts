import { useState } from 'react'

/**
 * Petit assistant pour les boutons qui écrivent dans l'agent :
 * désactive les boutons pendant l'envoi et garde un message de réussite ou d'erreur.
 */
export function useAction(after?: () => void) {
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null)
  async function run(action: () => Promise<unknown>, okText = '') {
    setBusy(true)
    setMsg(null)
    try {
      await action()
      if (okText) setMsg({ ok: true, text: okText })
      after?.()
      return true
    } catch (e) {
      setMsg({ ok: false, text: (e as Error).message })
      return false
    } finally {
      setBusy(false)
    }
  }
  return { busy, msg, run, clear: () => setMsg(null) }
}
