// Baie serveur 19 pouces dessinée en caractères, pour le fond du Home Manager.
// ● = LED qui clignote (voir AsciiBackdrop).

const W = 40 // largeur intérieure d'une unité

const units: string[][] = [
  // switch réseau 1U
  [':::::::::::: ::::::::::::   ● ●   [==]'],
  // serveur 1U
  ['● ● o  ################   ===   (|)'],
  // serveur 2U avec baies de disques
  ['[●=] [●=] [●=] [●=] [●=]   ●  ####', '[●=] [●=] [●=] [●=] [●=]   o  ####'],
  // panneau passe-câbles
  ['o  o  o  o  o  o  o  o  o  o  o  o'],
  // serveur 1U
  ['● o o  ################   ===   (|)'],
  // NAS 2U
  ['▐█▌ ▐█▌ ▐█▌ ▐█▌    ● ● ●    ╞══╡', '▐●▌ ▐●▌ ▐●▌ ▐●▌    ░░░░░    ╞══╡'],
  // onduleur
  ['UPS  [████████░░] 82%    ●   (|)'],
  // serveur 1U
  ['● ● ●  ################   ===   (|)'],
  // tiroir vide
  [''],
  // serveur 2U
  ['● o  ###################   ▒▒', 'o o  ###################   ▒▒'],
]

const pad = (s: string) => {
  const len = [...s].length
  return s + ' '.repeat(Math.max(0, W - len))
}

function build() {
  const out: string[] = []
  out.push('    ╔' + '═'.repeat(W + 6) + '╗')
  out.push('    ║  ' + pad('  rack-01 · home') + '    ║')
  out.push('    ╠' + '═'.repeat(W + 6) + '╣')
  let u = 1
  for (const unit of units) {
    out.push(`    ║ ┌${'─'.repeat(W + 2)}┐ ║`)
    for (const row of unit) {
      out.push(`${String(u).padStart(2, '0')}  ║ │ ${pad(row)} │ ║`)
      u++
    }
    out.push(`    ║ └${'─'.repeat(W + 2)}┘ ║`)
  }
  out.push('    ╚' + '═'.repeat(W + 6) + '╝')
  out.push('     ▀▀                                    ▀▀')
  return out
}

export const rackArt = build()
