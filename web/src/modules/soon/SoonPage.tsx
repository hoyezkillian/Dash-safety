import { AsciiBackdrop } from '../../components/AsciiBackdrop'
import { Card, PageHero } from '../../components/ui'

export function SoonPage({ path, title, text, art }: { path: string; title: string; text: string; art?: string[] }) {
  return (
    <>
      {art && <AsciiBackdrop art={art} />}
      <PageHero path={path} title={title} />
      <Card title="Bientôt">
        <p className="empty">{text}</p>
        <p className="muted small">Ce module arrive après la base Sécurité + Home Manager.</p>
      </Card>
    </>
  )
}
