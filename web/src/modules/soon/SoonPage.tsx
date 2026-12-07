import { Card } from '../../components/ui'

export function SoonPage({ title, text }: { title: string; text: string }) {
  return (
    <>
      <h1>{title}</h1>
      <Card>
        <p className="muted">Ce module arrive après la base Sécurité + Home Manager.</p>
        <p>{text}</p>
      </Card>
    </>
  )
}
