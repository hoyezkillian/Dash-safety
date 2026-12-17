import { useEffect, useState, type ReactNode } from 'react'
import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Card, PageHero } from '../../components/ui'
import { getAlertSettings, isLive, useGaming, useSecurity, useSystem, useTwitch } from '../../core/api'
import { GamingSettingsCard } from '../gaming/GamingSettingsCard'
import { AlertsCard } from '../security/AlertsCard'
import { ElevateButton } from '../security/ElevateButton'
import { TwitchSetup } from '../stream/TwitchSetup'
import { setupArt } from './art'
import { isDone, markSetupSeen, order, progress, type SetupStatus, type StepId } from './steps'

// Assistant de premier lancement : un seul endroit pour tout brancher, étape par étape.
// Il réutilise les cartes de réglage des modules : rien n'est dupliqué, et chaque
// réglage reste aussi modifiable depuis la page de son module.

const titles: Record<StepId, string> = {
  welcome: 'Bienvenue',
  admin: 'Mode administrateur',
  discord: 'Alertes Discord',
  twitch: 'Chaîne Twitch',
  gaming: 'Steam et IA',
  done: 'C’est prêt',
}

export function SetupPage() {
  const [step, setStep] = useState<StepId>('welcome')
  const { machines } = useSystem(10_000)
  const { reports } = useSecurity(10_000)
  const twitch = useTwitch(0)
  const gaming = useGaming(0)
  const [discord, setDiscord] = useState<boolean | null>(isLive ? null : false)

  // L'assistant compte comme « vu » dès qu'on l'ouvre : il ne reviendra pas tout seul.
  useEffect(() => markSetupSeen(), [])

  // Relire l'état Discord à chaque changement d'étape (on vient peut-être de le régler).
  useEffect(() => {
    if (!isLive) return
    getAlertSettings().then((a) => setDiscord(a?.discordConfigured ?? false)).catch(() => setDiscord(null))
  }, [step])

  const report = Object.values(reports)[0]
  const status: SetupStatus = {
    admin: report ? report.elevated : null,
    adminSupported: machines.length === 0 || /windows/i.test(machines[0].os),
    discord,
    twitch: twitch.data ? twitch.data.configured : null,
    steam: gaming.data ? gaming.data.steam.found : null,
    ai: gaming.data ? gaming.data.settings.aiReady : null,
  }
  const p = progress(status)
  const i = order.indexOf(step)
  const go = (d: number) => setStep(order[Math.min(order.length - 1, Math.max(0, i + d))])

  return (
    <>
      <AsciiBackdrop art={setupArt} />
      <PageHero
        path="setup"
        title="Premier lancement"
        lede="Branche tes services en quelques minutes. Chaque étape est facultative : tu peux la passer et y revenir plus tard."
        aside={<span className="pill mono">{p.done} / {p.total} réglées</span>}
      />

      <div className="setup">
        <nav aria-label="Étapes" className="setup-nav">
          <ol>
            {order.map((id, n) => {
              const done = isDone(id, status)
              return (
                <li key={id}>
                  <button type="button" aria-current={id === step ? 'step' : undefined} onClick={() => setStep(id)}>
                    <span className="mono setup-num">{String(n + 1).padStart(2, '0')}</span>
                    <span>{titles[id]}</span>
                    {done === true && <span className="setup-check" aria-label="réglé">✓</span>}
                  </button>
                </li>
              )
            })}
          </ol>
        </nav>

        <div className="setup-body">
          <StepContent step={step} status={status} twitch={twitch} gaming={gaming} />
          <div className="setup-actions">
            {i > 0 && <button type="button" className="button button-sm" onClick={() => go(-1)}>Retour</button>}
            {step === 'done'
              ? <a className="button button-primary button-sm" href="#/overview">Ouvrir le dashboard</a>
              : <button type="button" className="button button-primary button-sm" onClick={() => go(1)}>{step === 'welcome' ? 'Commencer' : 'Suivant'}</button>}
          </div>
        </div>
      </div>
    </>
  )
}

function StepContent({ step, status, twitch, gaming }: {
  step: StepId
  status: SetupStatus
  twitch: ReturnType<typeof useTwitch>
  gaming: ReturnType<typeof useGaming>
}) {
  switch (step) {
    case 'welcome':
      return (
        <Card title="Ce que fait Hune">
          <ul className="setup-list">
            <li><b>HUNE Security</b> : connexions, ports ouverts, antivirus, pare-feu et journal Windows, avec un score de risque.</li>
            <li><b>HUNE Network</b> : processeur, mémoire, disques, programmes gourmands et sauvegardes planifiées.</li>
            <li><b>HUNE Studio</b> : ta chaîne Twitch, tes lives, ton planning et tes idées.</li>
            <li><b>HUNE Gaming</b> : ta bibliothèque Steam, tes objectifs, tes notes et des tutos écrits par ton IA à partir des deux.</li>
          </ul>
          <p className="muted small">Tout reste sur cette machine. Les clés et mots de passe que tu colles ici sont rangés dans ton dossier personnel et ne reviennent jamais dans la page.</p>
        </Card>
      )
    case 'admin':
      return (
        <Card title="Lire le journal de sécurité">
          {!status.adminSupported ? (
            <p>Rien à faire ici : sous Linux, l’agent lit les journaux grâce à son service systemd.</p>
          ) : status.admin ? (
            <p>L’agent tourne déjà en administrateur : le journal de sécurité de Windows est lu.</p>
          ) : (
            <>
              <p>Windows ne montre les échecs de connexion qu’aux administrateurs. Sans ce mode, la page HUNE Security marche, mais sans cet historique.</p>
              <ElevateButton />
            </>
          )}
        </Card>
      )
    case 'discord':
      return (
        <>
          <Explain>Reçois un message sur ton serveur Discord quand quelque chose d’important arrive : connexion suspecte, disque plein, sauvegarde ratée. Dans Discord : Paramètres du salon › Intégrations › Webhooks › Nouveau webhook › Copier l’URL.</Explain>
          <AlertsCard />
        </>
      )
    case 'twitch':
      if (!twitch.data) return <Loading />
      return <TwitchSetup channel={twitch.data.channel} clientHint={twitch.data.clientHint} onSaved={twitch.reload} />
    case 'gaming':
      if (!gaming.data) return <Loading />
      return (
        <>
          <Explain>
            {gaming.data.steam.found
              ? <>Steam est trouvé sur ce PC : ta bibliothèque s’affiche déjà sans rien régler.</>
              : <>Steam n’est pas trouvé sur ce PC. Tu peux quand même coller une clé API Steam et ton SteamID.</>}{' '}
            Les clés ci-dessous sont facultatives : la clé Steam ajoute les succès et les guides, la clé YouTube les vidéos, et l’IA écrit les tutos (Claude, Ollama, LM Studio…).
          </Explain>
          <GamingSettingsCard s={gaming.data.settings} onSaved={gaming.reload} />
        </>
      )
    case 'done':
      return (
        <Card title="Tout est en place">
          <p>Tu peux revenir ici quand tu veux avec le lien « Premier lancement » en bas de la barre latérale.</p>
          <p className="muted small">Astuce : laisse la fenêtre noire de l’agent ouverte. La fermer arrête la surveillance.</p>
        </Card>
      )
  }
}

const Explain = ({ children }: { children: ReactNode }) => <p className="setup-explain">{children}</p>
const Loading = () => <p className="empty">{isLive ? 'Lecture des réglages…' : 'Démo : les réglages se font dans l’application.'}</p>
