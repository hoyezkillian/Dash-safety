import { useEffect, useState, type FormEvent } from 'react'
import { Card, StatusDot } from '../../components/ui'
import { getAlertSettings, isLive, saveAlertSettings, testAlert } from '../../core/api'
import { timeAgo } from '../../core/format'
import type { AlertSettings } from '../../core/types'

// Réglage des alertes Discord. L'adresse du webhook est un secret : on l'envoie à
// l'agent qui la range sur la machine, et elle ne revient jamais en entier dans la page.

export function AlertsCard() {
  const [s, setS] = useState<AlertSettings | null>(null)
  const [hook, setHook] = useState('')
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    getAlertSettings().then(setS).catch(() => setS(null))
  }, [])

  async function run(action: () => Promise<string>) {
    setBusy(true)
    setMsg(null)
    try {
      setMsg({ ok: true, text: await action() })
    } catch (e) {
      setMsg({ ok: false, text: (e as Error).message })
    } finally {
      setBusy(false)
    }
  }

  const save = (e: FormEvent) => {
    e.preventDefault()
    run(async () => {
      setS(await saveAlertSettings({ discordWebhook: hook.trim() }))
      setHook('')
      return 'Webhook enregistré. Clique sur « Tester » pour vérifier.'
    })
  }
  const test = () => run(async () => {
    const err = await testAlert()
    if (err) throw new Error(err)
    setS(await getAlertSettings())
    return 'Message d’essai envoyé : regarde ton salon Discord.'
  })
  const remove = () => run(async () => {
    setS(await saveAlertSettings({ discordWebhook: '' }))
    return 'Alertes Discord coupées.'
  })
  const level = (minSeverity: AlertSettings['minSeverity']) => run(async () => {
    setS(await saveAlertSettings({ minSeverity }))
    return minSeverity === 'warning' ? 'Tu recevras aussi les avertissements.' : 'Tu ne recevras que les alertes critiques.'
  })

  if (!isLive) {
    return (
      <Card title="Alertes Discord" flush>
        <p className="empty muted small">Disponible dans l’application (.exe) : l’agent t’envoie un message Discord dès qu’il repère une attaque, un antivirus coupé ou un nouveau port.</p>
      </Card>
    )
  }

  return (
    <Card
      title="Alertes Discord"
      flush
      action={s && <StatusDot status={s.discordConfigured ? (s.lastError ? 'warning' : 'ok') : 'warning'} label={<span className="small">{s.discordConfigured ? 'actives' : 'coupées'}</span>} />}
    >
      <div className="alerts-form">
        {s?.discordConfigured ? (
          <>
            <p className="small">
              Webhook <span className="mono">{s.discordHint}</span>
              {s.fromEnv && <span className="muted"> (réglé par DASH_DISCORD_WEBHOOK)</span>}
              {s.lastSent && <span className="muted"> · dernier envoi {timeAgo(s.lastSent)}</span>}
            </p>
            {s.lastError && <p className="small accent-text-warn">Dernier envoi raté : {s.lastError}</p>}
            <div className="segmented" role="group" aria-label="Niveau des alertes">
              <button type="button" className={s.minSeverity === 'critical' ? 'is-active' : ''} aria-pressed={s.minSeverity === 'critical'} onClick={() => level('critical')} disabled={busy}>Critiques</button>
              <button type="button" className={s.minSeverity === 'warning' ? 'is-active' : ''} aria-pressed={s.minSeverity === 'warning'} onClick={() => level('warning')} disabled={busy}>+ avertissements</button>
            </div>
            <div className="row-buttons">
              <button type="button" className="button button-primary button-sm" onClick={test} disabled={busy}>Tester</button>
              {!s.fromEnv && <button type="button" className="button button-sm" onClick={remove} disabled={busy}>Retirer</button>}
            </div>
          </>
        ) : (
          <form onSubmit={save}>
            <p className="muted small">Dans Discord : paramètres du salon › Intégrations › Webhooks › Nouveau webhook › Copier l’URL. Colle-la ici.</p>
            <input
              type="password"
              className="input"
              placeholder="https://discord.com/api/webhooks/…"
              value={hook}
              onChange={(e) => setHook(e.target.value)}
              autoComplete="new-password"
              aria-label="Adresse du webhook Discord"
            />
            <button type="submit" className="button button-primary button-sm" disabled={busy || !hook.trim()}>Enregistrer</button>
          </form>
        )}
        {msg && <p className={`small ${msg.ok ? 'muted' : 'accent-text-warn'}`} role="status">{msg.text}</p>}
      </div>
    </Card>
  )
}
