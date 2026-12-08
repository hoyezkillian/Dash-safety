package home

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/system"
)

func TestAggregateGroupsByName(t *testing.T) {
	samples := []procSample{
		{pid: 1, name: "chrome.exe", cpu: 12, rss: 100 << 20},
		{pid: 2, name: "Chrome.exe", cpu: 4, rss: 50 << 20},
		{pid: 3, name: "game.exe", cpu: 30, rss: 2000 << 20},
		{pid: 4, name: "new.exe", cpu: 99, rss: 1 << 20}, // pas de relevé précédent : 0 % de CPU
	}
	prev := map[int32]float64{1: 10, 2: 2, 3: 22}
	// 2 s écoulées, 4 cœurs : chrome = (2+2)/2/4 = 50 %, game = 8/2/4 = 100 %
	top := Aggregate(samples, prev, 2, 4, 2)
	if len(top.ByCPU) != 2 || top.ByCPU[0].Name != "game.exe" || top.ByCPU[0].CPUPercent != 100 || top.ByCPU[1].CPUPercent != 50 || top.ByCPU[1].Count != 2 {
		t.Fatalf("par CPU : %+v", top.ByCPU)
	}
	if top.ByRAM[0].Name != "game.exe" || top.ByRAM[1].RAMMB != 150 {
		t.Fatalf("par RAM : %+v", top.ByRAM)
	}
}

func TestWatcherNeedsSustainedLoad(t *testing.T) {
	var w Watcher
	start := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	busy := system.Metrics{MachineID: "pc", CPUPercent: 95, RAMUsedGB: 4, RAMTotalGB: 16}
	if ev := w.Check(busy, start); len(ev) != 0 {
		t.Fatalf("un pic seul ne doit rien déclencher : %+v", ev)
	}
	ev := w.Check(busy, start.Add(6*time.Minute))
	if len(ev) != 1 || ev[0].Kind != "resource" {
		t.Fatalf("5 min à fond : une alerte attendue, eu %+v", ev)
	}
	again := w.Check(busy, start.Add(7*time.Minute))
	if len(again) != 1 || again[0].ID != ev[0].ID {
		t.Fatalf("même incident = même identifiant (pas de doublon dans l'historique)")
	}
	calm := busy
	calm.CPUPercent = 20
	if ev := w.Check(calm, start.Add(8*time.Minute)); len(ev) != 0 {
		t.Fatalf("retour au calme : %+v", ev)
	}
}

func TestWatcherDisks(t *testing.T) {
	var w Watcher
	m := system.Metrics{MachineID: "pc", Disks: []system.Disk{{Mount: "C:", UsedGB: 98, TotalGB: 100}, {Mount: "D:", UsedGB: 91, TotalGB: 100}, {Mount: "E:", UsedGB: 10, TotalGB: 100}}}
	ev := w.Check(m, time.Now())
	if len(ev) != 2 || ev[0].Severity != "critical" || ev[1].Severity != "warning" {
		t.Fatalf("disques : %+v", ev)
	}
}

func TestBackupRunAndPrune(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Photos")
	os.MkdirAll(filepath.Join(src, "2026"), 0o755)
	os.WriteFile(filepath.Join(src, "2026", "a.txt"), []byte("bonjour"), 0o644)
	dst := filepath.Join(dir, "backups")

	if _, err := Validate(JobInput{Name: "x", Source: src, Destination: filepath.Join(src, "in")}); err == nil {
		t.Fatal("une destination dans la source doit être refusée")
	}
	in, err := Validate(JobInput{Name: "Mes photos", Source: src, Destination: dst, Keep: 2})
	if err != nil {
		t.Fatal(err)
	}
	j := Job{ID: "abc", Name: in.Name, Source: in.Source, Destination: in.Destination, Keep: in.Keep}
	other := filepath.Join(dst, "autre-fichier.zip")
	os.MkdirAll(dst, 0o755)
	os.WriteFile(other, nil, 0o644)

	base := time.Date(2026, 12, 8, 10, 0, 0, 0, time.Local)
	var last string
	for i := range 3 {
		name, size, skipped, err := RunJob(context.Background(), j, base.Add(time.Duration(i)*time.Hour))
		if err != nil || size == 0 || skipped != 0 {
			t.Fatalf("passage %d : %s %d %d %v", i, name, size, skipped, err)
		}
		last = name
	}
	entries, _ := os.ReadDir(dst)
	if len(entries) != 3 { // 2 archives gardées + le fichier qui n'est pas à nous
		t.Fatalf("après 3 passages avec keep=2 : %d fichiers", len(entries))
	}
	zr, err := zip.OpenReader(filepath.Join(dst, last))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if len(zr.File) != 1 || zr.File[0].Name != "Photos/2026/a.txt" {
		t.Fatalf("contenu de l'archive : %v", zr.File[0].Name)
	}
}
