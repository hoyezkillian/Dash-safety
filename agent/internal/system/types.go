// Package system lit les informations de la machine (CPU, RAM, disques, uptime).
// Ces données alimentent les modules Home Manager et Sécurité de l'interface.
package system

// Les noms JSON (camelCase) correspondent exactement aux types TypeScript
// de web/src/core/types.ts : c'est le contrat entre l'agent et l'interface.

type Machine struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	OS            string `json:"os"`
	IP            string `json:"ip"`
	Online        bool   `json:"online"`
	UptimeSeconds uint64 `json:"uptimeSeconds"`
}

type Disk struct {
	Mount   string  `json:"mount"`
	UsedGB  float64 `json:"usedGb"`
	TotalGB float64 `json:"totalGb"`
}

type Metrics struct {
	MachineID  string    `json:"machineId"`
	CPUPercent float64   `json:"cpuPercent"`
	RAMUsedGB  float64   `json:"ramUsedGb"`
	RAMTotalGB float64   `json:"ramTotalGb"`
	Disks      []Disk    `json:"disks"`
	CPUHistory []float64 `json:"cpuHistory"`
	RAMHistory []float64 `json:"ramHistory"`
}
