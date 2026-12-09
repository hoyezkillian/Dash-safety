import { useState, type FormEvent } from 'react'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { login } from '../../core/api'
import { lockArt } from '../security/lockArt'
import { logoUrl } from '../../components/logo'

// Écran de connexion (mode mot de passe, quand le dashboard est ouvert depuis le réseau).
// Le mot de passe part une seule fois vers l'agent, qui répond par un cookie de session.

export function LoginPage({ onDone }: { onDone: () => void }) {
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const err = await login(password)
      if (err) setError(err)
      else onDone()
    } catch {
      setError('Agent injoignable.')
    } finally {
      setBusy(false)
      setPassword('')
    }
  }

  return (
    <main className="login" id="contenu">
      <AsciiBackdrop art={lockArt} />
      <form className="login-card" onSubmit={submit}>
        <img className="brand-mark" src={logoUrl} alt="" />
        <h1>Dash-safety</h1>
        <p className="muted small">Accès protégé. Entre le mot de passe défini avec <span className="mono">dash-agent -set-password</span>.</p>
        <label className="sr-only" htmlFor="pw">Mot de passe</label>
        <input id="pw" className="input" type="password" autoComplete="current-password" placeholder="Mot de passe" value={password}
          onChange={(e) => setPassword(e.target.value)} required autoFocus />
        <button className="button button-primary" type="submit" disabled={busy}>{busy ? 'Vérification…' : 'Se connecter'}</button>
        {error && <p className="login-error" role="alert">{error}</p>}
      </form>
    </main>
  )
}
