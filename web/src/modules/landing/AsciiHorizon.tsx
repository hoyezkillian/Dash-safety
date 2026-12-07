// Horizon de planète dessiné en caractères ASCII, clin d'œil à l'ISS du portfolio.
// Tout est calculé (pas d'image) : un arc de cercle rempli de caractères plus ou moins denses,
// avec une ligne de "scan" qui balaie lentement la surface (seule touche de vert).
import { useEffect, useRef } from 'react'

const RAMP = ' .·:-=+*#%@'

export function AsciiHorizon() {
  const ref = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = ref.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches
    let frame = 0
    let raf = 0

    const draw = (t: number) => {
      const ratio = Math.min(window.devicePixelRatio || 1, 2)
      const w = canvas.clientWidth
      const h = canvas.clientHeight
      if (canvas.width !== w * ratio || canvas.height !== h * ratio) {
        canvas.width = w * ratio
        canvas.height = h * ratio
      }
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0)
      ctx.clearRect(0, 0, w, h)

      const styles = getComputedStyle(document.documentElement)
      const fg = styles.getPropertyValue('--fg').trim()
      const dim = styles.getPropertyValue('--dim').trim()
      const green = styles.getPropertyValue('--green').trim()
      const cell = w < 700 ? 7 : 8
      ctx.font = `${cell + 2}px ui-monospace, Consolas, monospace`
      ctx.textBaseline = 'top'

      // planète : grand cercle dont on ne voit que le haut
      const r = Math.max(w * 1.15, 900)
      const cx = w / 2
      const cy = h * 0.8 + r
      const scan = ((t / 9000) % 1) * w * 1.4 - w * 0.2 // position de la ligne qui balaie

      for (let y = 0; y < h; y += cell) {
        for (let x = 0; x < w; x += cell) {
          const d = Math.hypot(x - cx, y - cy)
          const edge = r - d // > 0 : dans la planète
          let v = 0
          if (edge > 0) {
            // plus dense près du bord (atmosphère), puis texture "nuages" pseudo-aléatoire
            const rim = Math.exp(-edge / 38)
            const noise = (Math.sin(x * 0.045 + y * 0.09) + Math.sin(x * 0.013 - y * 0.05 + 1.7)) * 0.25 + 0.5
            v = 0.18 + rim * 0.75 + noise * 0.22 * Math.min(1, edge / 120)
          } else if (edge > -26) {
            v = (1 + edge / 26) * 0.35 // halo au-dessus de l'horizon
          }
          if (v <= 0.05) continue
          const near = Math.abs(x - scan) < 40 && edge > -10
          const ch = RAMP[Math.min(RAMP.length - 1, Math.floor(v * (RAMP.length - 1)))]
          // gris partout, seule la ligne de balayage garde une pointe de vert
          ctx.globalAlpha = Math.min(1, v * (near ? 0.9 : 0.5))
          ctx.fillStyle = near ? green : edge < 14 ? fg : dim
          ctx.fillText(ch, x, y)
        }
      }
      ctx.globalAlpha = 1
    }

    const loop = (t: number) => {
      // ~20 images/s suffisent pour un balayage lent
      if (frame++ % 3 === 0) draw(t)
      raf = requestAnimationFrame(loop)
    }
    if (reduce) {
      draw(0)
    } else {
      raf = requestAnimationFrame(loop)
    }
    const onResize = () => draw(performance.now())
    window.addEventListener('resize', onResize)
    return () => {
      cancelAnimationFrame(raf)
      window.removeEventListener('resize', onResize)
    }
  }, [])

  return <canvas ref={ref} className="ascii-horizon" aria-hidden />
}
