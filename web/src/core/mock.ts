// Données fictives pour l'étape 1.
// À l'étape 2, on remplacera ce fichier par des appels à l'API de l'agent Go,
// sans toucher aux pages : elles ne connaissent que les fonctions de api.ts.

import type { Backup, Machine, Metrics, SecurityEvent, Service } from './types'

export const machines: Machine[] = [
  { id: 'srv-home', name: 'srv-home', os: 'Debian 13', ip: '192.168.1.10', online: true, uptimeSeconds: 1_296_000 },
  { id: 'pc-gaming', name: 'pc-gaming', os: 'Windows 11', ip: '192.168.1.20', online: true, uptimeSeconds: 28_800 },
  { id: 'rpi-dns', name: 'rpi-dns', os: 'Raspberry Pi OS', ip: '192.168.1.5', online: false, uptimeSeconds: 0 },
]

const clamp = (v: number, min: number, max: number) => Math.min(max, Math.max(min, v))
/** Petite marche aléatoire pour que les courbes aient l'air vivantes */
const walk = (prev: number, step: number, min: number, max: number) =>
  clamp(prev + (Math.random() - 0.5) * step, min, max)

function seedHistory(start: number, step: number, min: number, max: number, n = 30) {
  const out = [start]
  for (let i = 1; i < n; i++) out.push(walk(out[i - 1], step, min, max))
  return out
}

const metricsState: Record<string, Metrics> = {
  'srv-home': {
    machineId: 'srv-home',
    cpuPercent: 23,
    ramUsedGb: 5.4,
    ramTotalGb: 16,
    disks: [
      { mount: '/', usedGb: 41, totalGb: 120 },
      { mount: '/srv/backup', usedGb: 812, totalGb: 1000 },
    ],
    cpuHistory: seedHistory(23, 12, 3, 95),
    ramHistory: seedHistory(34, 4, 20, 90),
  },
  'pc-gaming': {
    machineId: 'pc-gaming',
    cpuPercent: 61,
    ramUsedGb: 19.2,
    ramTotalGb: 32,
    disks: [
      { mount: 'C:', usedGb: 402, totalGb: 1000 },
      { mount: 'D:', usedGb: 1710, totalGb: 2000 },
    ],
    cpuHistory: seedHistory(61, 15, 10, 99),
    ramHistory: seedHistory(60, 4, 30, 95),
  },
}

/** Fait avancer les métriques d'un "tick", comme si l'agent envoyait une nouvelle mesure */
export function tickMetrics(): Record<string, Metrics> {
  for (const m of Object.values(metricsState)) {
    const cpu = walk(m.cpuHistory.at(-1) ?? m.cpuPercent, 14, 2, 99)
    const ramPct = walk(m.ramHistory.at(-1) ?? 50, 3, 15, 95)
    m.cpuPercent = Math.round(cpu)
    m.ramUsedGb = +((ramPct / 100) * m.ramTotalGb).toFixed(1)
    m.cpuHistory = [...m.cpuHistory.slice(1), cpu]
    m.ramHistory = [...m.ramHistory.slice(1), ramPct]
  }
  return structuredClone(metricsState)
}

export const services: Service[] = [
  { name: 'sshd', description: 'Accès SSH', status: 'running', machineId: 'srv-home' },
  { name: 'docker', description: 'Conteneurs', status: 'running', machineId: 'srv-home' },
  { name: 'nginx', description: 'Reverse proxy', status: 'running', machineId: 'srv-home' },
  { name: 'fail2ban', description: 'Blocage des IP suspectes', status: 'running', machineId: 'srv-home' },
  { name: 'restic-backup', description: 'Sauvegarde nocturne', status: 'failed', machineId: 'srv-home' },
  { name: 'jellyfin', description: 'Serveur multimédia', status: 'stopped', machineId: 'srv-home' },
  { name: 'pihole-FTL', description: 'DNS / bloqueur de pubs', status: 'failed', machineId: 'rpi-dns' },
]

const minutesAgo = (m: number) => new Date(Date.now() - m * 60_000).toISOString()

export const securityEvents: SecurityEvent[] = [
  { id: 'e1', time: minutesAgo(3), kind: 'login_failed', severity: 'critical', machineId: 'srv-home', sourceIp: '185.220.101.47', user: 'root', message: '14 échecs de connexion SSH en 2 min' },
  { id: 'e2', time: minutesAgo(4), kind: 'port_scan', severity: 'warning', machineId: 'srv-home', sourceIp: '185.220.101.47', message: 'Scan de ports détecté (22, 80, 443, 8080)' },
  { id: 'e3', time: minutesAgo(18), kind: 'login_success', severity: 'ok', machineId: 'srv-home', sourceIp: '192.168.1.20', user: 'killian', message: 'Connexion SSH par clé' },
  { id: 'e4', time: minutesAgo(19), kind: 'sudo', severity: 'ok', machineId: 'srv-home', user: 'killian', message: 'sudo apt upgrade' },
  { id: 'e5', time: minutesAgo(47), kind: 'service_down', severity: 'critical', machineId: 'rpi-dns', message: 'pihole-FTL ne répond plus' },
  { id: 'e6', time: minutesAgo(130), kind: 'service_down', severity: 'warning', machineId: 'srv-home', message: 'restic-backup a échoué (code 1)' },
  { id: 'e7', time: minutesAgo(240), kind: 'login_failed', severity: 'warning', machineId: 'srv-home', sourceIp: '45.95.147.12', user: 'admin', message: '3 échecs de connexion SSH' },
  { id: 'e8', time: minutesAgo(600), kind: 'login_success', severity: 'ok', machineId: 'pc-gaming', user: 'killian', message: 'Ouverture de session Windows' },
]

export const backups: Backup[] = [
  { name: 'Serveur complet (restic)', lastRun: minutesAgo(130), sizeGb: 0, status: 'failed' },
  { name: 'Configs Docker', lastRun: minutesAgo(60 * 22), sizeGb: 0.4, status: 'success' },
  { name: 'Photos', lastRun: minutesAgo(60 * 46), sizeGb: 212, status: 'success' },
]
