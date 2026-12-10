package gaming

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrackerStartsAndEndsSessions(t *testing.T) {
	var tr tracker
	t0 := time.Date(2026, 12, 10, 20, 0, 0, 0, time.UTC)
	if e := tr.step(t0, 0, "", Sample{}); e != nil || tr.cur != nil {
		t.Fatal("aucun jeu : pas de session")
	}
	tr.step(t0, 1245620, "ELDEN RING", Sample{CPU: 40, RAM: 50, GPU: 90, GPUTemp: 70, HasGPU: true})
	tr.step(t0.Add(20*time.Minute), 1245620, "ELDEN RING", Sample{CPU: 60, RAM: 55, GPU: 80, GPUTemp: 75, HasGPU: true})
	c := tr.cur
	if c == nil || !c.Live || c.Minutes != 20 || c.CPUAvg != 50 || c.CPUMax != 60 || c.RAMMax != 55 {
		t.Fatalf("session en cours inattendue : %+v", c)
	}
	if *c.GPUAvg != 85 || *c.GPUMax != 90 || *c.GPUTempMax != 75 {
		t.Fatalf("GPU : %v %v %v", *c.GPUAvg, *c.GPUMax, *c.GPUTempMax)
	}
	// changement de jeu : la première partie se termine, une autre commence
	ended := tr.step(t0.Add(25*time.Minute), 730, "Counter-Strike 2", Sample{CPU: 30})
	if ended == nil || ended.AppID != 1245620 || ended.Live {
		t.Fatalf("la partie d'Elden Ring aurait dû se terminer : %+v", ended)
	}
	if tr.cur == nil || tr.cur.AppID != 730 || tr.cur.GPUAvg != nil {
		t.Fatalf("nouvelle partie inattendue : %+v", tr.cur)
	}
	if ended := tr.step(t0.Add(30*time.Minute), 0, "", Sample{}); ended == nil || tr.cur != nil {
		t.Fatal("le jeu fermé doit terminer la partie")
	}
}

func TestParseNvidiaSMI(t *testing.T) {
	l, tp, ok := parseNvidiaSMI("87, 71\n12, 40\n")
	if !ok || l != 87 || tp != 71 {
		t.Fatalf("got %v %v %v", l, tp, ok)
	}
	if _, _, ok := parseNvidiaSMI("[N/A], 40"); ok {
		t.Fatal("valeur illisible acceptée")
	}
}

func TestMatchGameDir(t *testing.T) {
	dir := filepath.Join("games", "steamapps", "common", "ELDEN RING")
	// les clés sont en minuscules, comme dans gameFromProcesses
	dirs := map[string]int{strings.ToLower(filepath.Clean(dir)) + string(filepath.Separator): 1245620}
	if id := matchGameDir(filepath.Join(dir, "Game", "eldenring.exe"), dirs); id != 1245620 {
		t.Fatalf("got %d", id)
	}
	if id := matchGameDir(filepath.Join("games", "steamapps", "common", "ELDEN RING NIGHTREIGN", "x.exe"), dirs); id != 0 {
		t.Fatal("un dossier au nom proche ne doit pas compter")
	}
}

func TestSessionStatsCountsThisWeekOnly(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC) // jeudi
	list := []Session{
		{Name: "ELDEN RING", Start: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC), Minutes: 90},
		{Name: "ELDEN RING", Start: time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC), Minutes: 60},
		{Name: "Hades", Start: time.Date(2026, 12, 7, 0, 30, 0, 0, time.UTC), Minutes: 100},
		{Name: "Hades", Start: time.Date(2026, 12, 6, 22, 0, 0, 0, time.UTC), Minutes: 300}, // dimanche dernier
	}
	st := ComputeSessionStats(list, now)
	if st.WeekMinutes != 250 || st.WeekSessions != 3 || st.TopGame != "ELDEN RING" {
		t.Fatalf("stats : %+v", st)
	}
	if st.DaysMinutes != [7]int{100, 60, 0, 90, 0, 0, 0} {
		t.Fatalf("jours : %v", st.DaysMinutes)
	}
}

func TestStoreSessionsRoundTrip(t *testing.T) {
	st, err := OpenStore(filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	start := time.Now().Add(-time.Hour).Truncate(time.Second).UTC()
	temp := 71.0
	s := Session{ID: "a", AppID: 1, Name: "Jeu", Start: start, End: start.Add(30 * time.Minute), CPUAvg: 40, GPUTempMax: &temp}
	if err := st.SaveSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	s.End = start.Add(45 * time.Minute) // mise à jour au fil de l'eau
	if err := st.SaveSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := st.Sessions(ctx, start.Add(-time.Minute), 10)
	if err != nil || len(got) != 1 || got[0].Minutes != 45 || got[0].GPUTempMax == nil || *got[0].GPUTempMax != 71 || got[0].GPUAvg != nil {
		t.Fatalf("got %+v, %v", got, err)
	}
}
