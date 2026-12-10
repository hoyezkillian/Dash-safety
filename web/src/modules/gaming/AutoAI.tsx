import { useEffect, useState } from 'react'
import { getAIStatus, isLive, pullModel } from '../../core/api'
import type { OllamaStatus } from '../../core/types'

const RECOMMENDED = 'qwen2.5:7b'

/**
 * IA automatique : l'agent cherche Ollama sur ce PC et prend le meilleur modèle installé.
 * Pendant un téléchargement de modèle, on relit l'état toutes les 2 s.
 */
export function AutoAI({ initial }: { initial: OllamaStatus }) {
  const [st, setSt] = useState(initial)
  const [err, setErr] = useState('')

  useEffect(() => {
    if (!isLive || !st.pulling) return
    const id = setInterval(() => { getAIStatus().then((s) => setSt(s.ollama)).catch(() => {}) }, 2000)
    return () => clearInterval(id)
  }, [st.pulling])

  async function download() {
    setErr('')
    try {
      await pullModel(RECOMMENDED)
      setSt((s) => ({ ...s, pulling: RECOMMENDED, progress: 0 }))
    } catch (e) {
      setErr((e as Error).message)
    }
  }
  const recheck = () => { getAIStatus().then((s) => setSt(s.ollama)).catch((e) => setErr((e as Error).message)) }

  if (st.pulling) {
    return (
      <div className="auto-ai">
        <p className="small">Téléchargement de <b>{st.pulling}</b>… {st.progress.toFixed(0)} %</p>
        <div className="meter" role="progressbar" aria-valuenow={Math.round(st.progress)} aria-valuemin={0} aria-valuemax={100}><div className="meter-fill fill-ok" style={{ width: `${st.progress}%` }} /></div>
        <p className="muted small">Environ 4,7 Go : tu peux continuer à utiliser l’outil pendant ce temps.</p>
      </div>
    )
  }
  return (
    <div className="auto-ai">
      {st.running && st.model && <p className="small"><span className="status-dot" aria-hidden />Ollama est détecté, avec le modèle <b>{st.model}</b> choisi tout seul. Rien d’autre à régler.</p>}
      {st.running && !st.model && (
        <>
          <p className="small">Ollama est lancé, mais il n’a encore aucun modèle.</p>
          <button type="button" className="button button-primary button-sm" onClick={download} disabled={!isLive}>Télécharger {RECOMMENDED} (4,7 Go, conseillé)</button>
        </>
      )}
      {!st.running && (
        <>
          <p className="small">Ollama n’est pas lancé sur ce PC. Installe-le depuis <a href="https://ollama.com/download" target="_blank" rel="noopener noreferrer">ollama.com</a> (gratuit) : il sera détecté tout seul, et tu pourras télécharger un modèle d’ici en un clic.</p>
          <button type="button" className="button button-sm" onClick={recheck} disabled={!isLive}>J’ai installé Ollama, revérifier</button>
        </>
      )}
      {(err || st.error) && <p className="accent-text-warn small">{err || st.error}</p>}
    </div>
  )
}
