import { useState, type FormEvent, type ReactNode } from 'react'
import { Card } from '../../components/ui'
import { useAction } from '../../components/useAction'
import { saveGamingSettings } from '../../core/api'
import type { AiKind, GamingSettings } from '../../core/types'
import { AutoAI } from './AutoAI'

const presets: Record<string, { baseUrl: string; model: string }> = {
  lmstudio: { baseUrl: 'http://localhost:1234/v1', model: '' },
  openai: { baseUrl: 'https://api.openai.com/v1', model: '' },
  mistral: { baseUrl: 'https://api.mistral.ai/v1', model: 'mistral-large-latest' },
}

/**
 * Réglages du Gaming Tracker. Les clés partent dans l'agent (gaming.json) et ne reviennent
 * jamais : la page sait seulement si elles sont réglées.
 */
export function GamingSettingsCard({ s, onSaved }: { s: GamingSettings; onSaved: () => void }) {
  const [steamKey, setSteamKey] = useState('')
  const [steamId, setSteamId] = useState(s.steamId)
  const [ytKey, setYtKey] = useState('')
  const [ai, setAi] = useState({ kind: s.aiKind, baseUrl: s.aiBaseUrl, model: s.aiModel, apiKey: '' })
  const { busy, msg, run } = useAction(onSaved)

  const save = (e: FormEvent) => {
    e.preventDefault()
    run(() => saveGamingSettings({
      steamId,
      ...(steamKey.trim() ? { steamApiKey: steamKey } : {}),
      ...(ytKey.trim() ? { youtubeApiKey: ytKey } : {}),
      ai: { kind: ai.kind, baseUrl: ai.baseUrl, model: ai.model, ...(ai.apiKey.trim() ? { apiKey: ai.apiKey } : {}) },
    }).then(() => { setSteamKey(''); setYtKey(''); setAi((a) => ({ ...a, apiKey: '' })) }), 'Réglages enregistrés.')
  }
  const remove = (field: 'steamApiKey' | 'youtubeApiKey') => run(() => saveGamingSettings({ [field]: '' }), 'Clé retirée.')

  return (
    <Card title="Réglages Gaming">
      <form className="stack-form settings-grid" onSubmit={save}>
        <fieldset>
          <legend>Steam <span className="muted small">(optionnel : sans clé, l’outil lit Steam sur ce PC)</span></legend>
          <label>Clé API Steam {s.steamKey && <span className="muted">réglée · <button type="button" className="linklike" onClick={() => remove('steamApiKey')}>retirer</button></span>}
            <input className="input" type="password" value={steamKey} onChange={(e) => setSteamKey(e.target.value)} placeholder={s.steamKey ? '•••••••• (laisser vide pour garder)' : 'steamcommunity.com/dev/apikey'} autoComplete="new-password" />
          </label>
          <label>SteamID64 <span className="muted">(vide = dernier compte connecté sur ce PC)</span>
            <input className="input" value={steamId} onChange={(e) => setSteamId(e.target.value)} placeholder="7656119…" />
          </label>
          <p className="muted small">Avec la clé : toute ta bibliothèque, les succès et les guides de la communauté. Pense à mettre « Détails des jeux » en public dans la confidentialité de ton profil.</p>
        </fieldset>
        <fieldset>
          <legend>YouTube <span className="muted small">(optionnel)</span></legend>
          <label>Clé API YouTube Data v3 {s.youtubeKey && <span className="muted">réglée · <button type="button" className="linklike" onClick={() => remove('youtubeApiKey')}>retirer</button></span>}
            <input className="input" type="password" value={ytKey} onChange={(e) => setYtKey(e.target.value)} placeholder={s.youtubeKey ? '•••••••• (laisser vide pour garder)' : 'console.cloud.google.com'} autoComplete="new-password" />
          </label>
          <p className="muted small">Sans clé, la recherche ouvre YouTube dans ton navigateur. Avec, les vidéos les plus aimées s’affichent ici (environ 100 recherches gratuites par jour).</p>
        </fieldset>
        <fieldset>
          <legend>Ton IA</legend>
          <div className="segmented" role="group" aria-label="Type d’IA">
            {([['', 'Automatique'], ['anthropic', 'Claude'], ['openai', 'Autre IA'], ['off', 'Aucune']] as [AiKind, string][]).map(([k, label]) => (
              <button key={k} type="button" className={ai.kind === k ? 'is-active' : ''} aria-pressed={ai.kind === k} onClick={() => setAi({ ...ai, kind: k })}>{label}</button>
            ))}
          </div>
          {ai.kind === '' && <AutoAI initial={s.ollama} />}
          {ai.kind === 'off' && <p className="muted small">Pas d’IA : le brief du matin reste une liste simple, et les tutos ne sont pas générés.</p>}
          {ai.kind === 'openai' && (
            <>
              <p className="muted small">
                Marche avec une IA locale gratuite (Ollama, LM Studio) ou un service en ligne. Raccourcis :{' '}
                {Object.entries(presets).map(([name, p]) => <button key={name} type="button" className="linklike" onClick={() => setAi({ ...ai, ...p })}>{name}</button>).reduce<ReactNode[]>((acc, el, i) => (i ? [...acc, ' · ', el] : [el]), [])}
              </p>
              <label>Adresse<input className="input" value={ai.baseUrl} onChange={(e) => setAi({ ...ai, baseUrl: e.target.value })} placeholder="http://localhost:11434/v1" /></label>
            </>
          )}
          {(ai.kind === 'anthropic' || ai.kind === 'openai') && (
            <>
              <label>Modèle<input className="input" value={ai.model} onChange={(e) => setAi({ ...ai, model: e.target.value })} placeholder={ai.kind === 'anthropic' ? 'claude-opus-5-5 (par défaut)' : 'llama3.1, gpt-…, mistral-large-latest'} /></label>
              <label>Clé API {s.aiKeySet && ai.kind === s.aiKind && <span className="muted">réglée</span>}
                <input className="input" type="password" value={ai.apiKey} onChange={(e) => setAi({ ...ai, apiKey: e.target.value })} placeholder={ai.kind === 'anthropic' ? 'console.anthropic.com' : 'vide pour une IA locale'} autoComplete="new-password" />
              </label>
            </>
          )}
        </fieldset>
        <button type="submit" className="button button-primary button-sm" disabled={busy}>Enregistrer</button>
        {msg && <p className={`small ${msg.ok ? 'muted' : 'accent-text-warn'}`} role="status">{msg.text}</p>}
      </form>
    </Card>
  )
}
