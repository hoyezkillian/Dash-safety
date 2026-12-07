import { Block, PageHero } from '../../components/ui'

export function SoonPage({ path, title, text }: { path: string; title: string; text: string }) {
  return (
    <>
      <PageHero path={path} title={title} lede={text} />
      <Block label="Statut">
        <p className="muted">Ce module arrive après la base Sécurité + Home Manager.</p>
      </Block>
    </>
  )
}
