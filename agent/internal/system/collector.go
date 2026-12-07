package system

import (
	"context"
	"log"
	"math"
	"net"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

const gb = 1024 * 1024 * 1024

// Collector mesure la machine à intervalle régulier et garde la dernière mesure en mémoire.
// L'API lit cette mesure au lieu d'interroger le système à chaque requête.
type Collector struct {
	interval time.Duration

	mu         sync.RWMutex // protège les champs ci-dessous : lus par l'API, écrits par la boucle
	machine    Machine
	metrics    Metrics
	cpuHistory *History
	ramHistory *History
}

// NewCollector : interval = temps entre deux mesures, historySize = nombre de points gardés.
func NewCollector(interval time.Duration, historySize int) *Collector {
	return &Collector{
		interval:   interval,
		cpuHistory: NewHistory(historySize),
		ramHistory: NewHistory(historySize),
	}
}

// Run mesure en boucle jusqu'à ce que ctx soit annulé (Ctrl + C).
func (c *Collector) Run(ctx context.Context) {
	// Le CPU se mesure par différence entre deux lectures : on fait une première
	// lecture "à blanc", sinon la toute première valeur serait fausse (souvent 100 %).
	_, _ = cpu.PercentWithContext(ctx, 0, false)
	time.Sleep(500 * time.Millisecond)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		c.sample(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Collector) sample(ctx context.Context) {
	info, err := host.InfoWithContext(ctx)
	if err != nil {
		log.Printf("host info: %v", err)
		return
	}

	// cpu.Percent avec une durée de 0 compare avec l'appel précédent : pas d'attente.
	cpuPct := 0.0
	if p, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(p) > 0 {
		cpuPct = p[0]
	}

	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		log.Printf("memory: %v", err)
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cpuHistory.Add(round(cpuPct, 1))
	c.ramHistory.Add(round(vm.UsedPercent, 1))

	c.machine = Machine{
		ID:            info.Hostname,
		Name:          info.Hostname,
		OS:            osLabel(info),
		IP:            localIP(),
		Online:        true,
		UptimeSeconds: info.Uptime,
	}
	c.metrics = Metrics{
		MachineID:  info.Hostname,
		CPUPercent: round(cpuPct, 0),
		RAMUsedGB:  round(float64(vm.Used)/gb, 1),
		RAMTotalGB: round(float64(vm.Total)/gb, 1),
		Disks:      readDisks(ctx),
		CPUHistory: c.cpuHistory.Values(),
		RAMHistory: c.ramHistory.Values(),
	}
}

// Machine et Metrics renvoient la dernière mesure (lecture protégée par le verrou).
func (c *Collector) Machine() Machine {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.machine
}

func (c *Collector) Metrics() Metrics {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.metrics
}

func readDisks(ctx context.Context) []Disk {
	parts, err := disk.PartitionsWithContext(ctx, false) // false = disques physiques seulement
	if err != nil {
		log.Printf("disk partitions: %v", err)
		return nil
	}
	disks := []Disk{}
	for _, p := range parts {
		u, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil || u.Total < gb {
			continue // lecteur vide ou minuscule (CD, partition système…)
		}
		disks = append(disks, Disk{
			Mount:   p.Mountpoint,
			UsedGB:  round(float64(u.Used)/gb, 1),
			TotalGB: round(float64(u.Total)/gb, 1),
		})
	}
	return disks
}

func osLabel(info *host.InfoStat) string {
	if info.Platform == "" {
		return info.OS
	}
	if info.PlatformVersion == "" {
		return info.Platform
	}
	return info.Platform + " " + info.PlatformVersion
}

// localIP trouve l'IP locale utilisée pour sortir sur le réseau.
// Avec UDP, Dial n'envoie aucun paquet : il choisit juste l'interface.
func localIP() string {
	conn, err := net.Dial("udp", "192.0.2.1:80") // adresse réservée à la documentation
	if err != nil {
		return ""
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}

func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}
