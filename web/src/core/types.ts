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
  /** % par cœur logique */
  cpuPerCore: number[]
  swapUsedGb: number
  swapTotalGb: number
  processes: number
  /** Débits en octets par seconde */
  netRxBps: number
  netTxBps: number
  diskReadBps: number
  diskWriteBps: number
  netRxHistory: number[]
  netTxHistory: number[]
  diskReadHistory: number[]
  diskWriteHistory: number[]
  /** Secondes entre deux points d'historique */
  intervalSeconds: number
}

export interface Disk {
  mount: string
  /** Système de fichiers (NTFS, ext4…) */
  fs: string
  usedGb: number
  totalGb: number
}

/** Fiche des composants, lue une fois au démarrage de l'agent. Chaîne vide = inconnu. */
export interface Hardware {
  machineId: string
  system: Board
  board: Board
  bios: string
  cpu: { model: string; vendor: string; cores: number; threads: number; baseMhz: number }
  gpus: Gpu[]
  memory: { totalGb: number; slotsTotal: number; modules: MemoryModule[] }
  storage: Drive[]
  os: { name: string; kernel: string; arch: string }
}

export interface Board {
  manufacturer: string
  product: string
}

export interface Gpu {
  name: string
  vramGb: number
  driverVersion: string
}

export interface MemoryModule {
  slot: string
  manufacturer: string
  partNumber: string
  capacityGb: number
  speedMhz: number
  /** DDR4, DDR5… */
  type: string
}

export interface Drive {
  model: string
  sizeGb: number
  /** SSD, HDD ou vide */
  media: string
  /** NVMe, SATA, USB… */
  bus: string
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
