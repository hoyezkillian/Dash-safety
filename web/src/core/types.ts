// Types partagés par tous les modules.
// L'agent Go renverra exactement ces formes en JSON : c'est le "contrat" entre le front et le back.

export type Status = 'ok' | 'warning' | 'critical'

export interface Machine {
  id: string
  name: string
  os: string
  ip: string
  online: boolean
  uptimeSeconds: number
}

export interface Metrics {
  machineId: string
  cpuPercent: number
  ramUsedGb: number
  ramTotalGb: number
  disks: Disk[]
  /** Historique récent du CPU (%), du plus ancien au plus récent */
  cpuHistory: number[]
  ramHistory: number[]
}

export interface Disk {
  mount: string
  usedGb: number
  totalGb: number
}

export interface Service {
  name: string
  description: string
  status: 'running' | 'stopped' | 'failed'
  machineId: string
}

export type SecurityEventKind =
  | 'login_success'
  | 'login_failed'
  | 'sudo'
  | 'port_scan'
  | 'service_down'

export interface SecurityEvent {
  id: string
  time: string // ISO 8601
  kind: SecurityEventKind
  severity: Status
  machineId: string
  sourceIp?: string
  user?: string
  message: string
}

export interface Backup {
  name: string
  lastRun: string // ISO 8601
  sizeGb: number
  status: 'success' | 'failed' | 'running'
}
