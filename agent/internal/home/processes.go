// Package home : partie « Home Manager » de l'agent (processus gourmands,
// alertes de ressources, sauvegardes). Les mesures de base (CPU, RAM, disques)
// restent dans le package system, partagé avec les autres modules.
package home

import (
	"context"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// Proc : un programme, toutes ses copies regroupées (Chrome lance souvent 30 processus).
type Proc struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`      // nombre de processus de ce nom
	CPUPercent float64 `json:"cpuPercent"` // part de tout le processeur, comme le Gestionnaire des tâches
	RAMMB      float64 `json:"ramMb"`
}

// Top : les programmes qui consomment le plus.
type Top struct {
	MachineID string    `json:"machineId"`
	UpdatedAt time.Time `json:"updatedAt"`
	ByCPU     []Proc    `json:"byCpu"`
	ByRAM     []Proc    `json:"byRam"`
}

// ProcSampler mesure les processus à intervalle régulier.
// Le CPU d'un processus se calcule par différence : temps CPU consommé entre deux
// relevés, divisé par le temps écoulé et par le nombre de cœurs.
type ProcSampler struct {
	interval time.Duration
	limit    int

	mu   sync.RWMutex
	top  Top
	prev map[int32]float64 // pid → temps CPU cumulé (secondes) au relevé précédent
	at   time.Time
}

func NewProcSampler(interval time.Duration, limit int) *ProcSampler {
	return &ProcSampler{interval: interval, limit: limit, prev: map[int32]float64{}, top: Top{ByCPU: []Proc{}, ByRAM: []Proc{}}}
}

func (s *ProcSampler) Run(ctx context.Context, machineID func() string) {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		s.sample(ctx, machineID())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *ProcSampler) Top() Top {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.top
}

type procSample struct {
	pid  int32
	name string
	cpu  float64 // secondes de CPU cumulées
	rss  uint64
}

func (s *ProcSampler) sample(ctx context.Context, machineID string) {
	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return
	}
	var samples []procSample
	for _, p := range procs {
		name, err := p.NameWithContext(ctx)
		if err != nil || name == "" {
			continue // processus système protégé ou déjà terminé
		}
		ps := procSample{pid: p.Pid, name: name}
		if t, err := p.TimesWithContext(ctx); err == nil {
			ps.cpu = t.User + t.System
		}
		if m, err := p.MemoryInfoWithContext(ctx); err == nil {
			ps.rss = m.RSS
		}
		samples = append(samples, ps)
	}
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	top := Aggregate(samples, s.prev, now.Sub(s.at).Seconds(), runtime.NumCPU(), s.limit)
	top.MachineID, top.UpdatedAt = machineID, now.UTC()
	s.top, s.at = top, now
	s.prev = map[int32]float64{}
	for _, p := range samples {
		s.prev[p.pid] = p.cpu
	}
}

// Aggregate regroupe les processus par nom et garde les `limit` plus gourmands.
// Séparé de sample pour pouvoir le tester sans vrais processus.
func Aggregate(samples []procSample, prev map[int32]float64, seconds float64, cores, limit int) Top {
	byName := map[string]*Proc{}
	for _, p := range samples {
		key := strings.ToLower(p.name)
		g := byName[key]
		if g == nil {
			g = &Proc{Name: p.name}
			byName[key] = g
		}
		g.Count++
		g.RAMMB += float64(p.rss) / (1024 * 1024)
		if before, ok := prev[p.pid]; ok && seconds > 0 && cores > 0 && p.cpu >= before {
			g.CPUPercent += (p.cpu - before) / seconds / float64(cores) * 100
		}
	}
	all := make([]Proc, 0, len(byName))
	for _, g := range byName {
		g.CPUPercent = round1(g.CPUPercent)
		g.RAMMB = round1(g.RAMMB)
		all = append(all, *g)
	}
	pick := func(less func(a, b Proc) bool) []Proc {
		out := append([]Proc{}, all...)
		sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
		if len(out) > limit {
			out = out[:limit]
		}
		return out
	}
	return Top{
		ByCPU: pick(func(a, b Proc) bool {
			return a.CPUPercent > b.CPUPercent || (a.CPUPercent == b.CPUPercent && a.Name < b.Name)
		}),
		ByRAM: pick(func(a, b Proc) bool { return a.RAMMB > b.RAMMB || (a.RAMMB == b.RAMMB && a.Name < b.Name) }),
	}
}

func round1(v float64) float64 { return float64(int64(v*10+0.5)) / 10 }
