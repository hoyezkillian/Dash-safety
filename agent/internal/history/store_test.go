package history

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/security"
)

func TestStore(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	ev := func(id string, ago time.Duration) security.Event {
		return security.Event{ID: id, MachineID: "pc", Time: now.Add(-ago), Kind: "login_failed", Severity: "warning", SourceIP: "1.2.3.4", Method: "rdp", Message: "échec"}
	}

	added, err := s.Add(ctx, []security.Event{ev("a", time.Hour), ev("b", 48*time.Hour)})
	if err != nil || len(added) != 2 {
		t.Fatalf("premier ajout : %d nouveaux, err %v", len(added), err)
	}
	// "a" est déjà connu : seul "c" est nouveau
	added, err = s.Add(ctx, []security.Event{ev("a", time.Hour), ev("c", time.Minute)})
	if err != nil || len(added) != 1 || added[0].ID != "c" {
		t.Fatalf("second ajout : %+v, err %v", added, err)
	}

	got, err := s.List(ctx, "pc", now.Add(-24*time.Hour), 100)
	if err != nil || len(got) != 2 || got[0].ID != "c" || got[1].Method != "rdp" {
		t.Fatalf("liste des 24 h : %+v, err %v", got, err)
	}
	if other, _ := s.List(ctx, "autre-pc", time.Time{}, 100); len(other) != 0 {
		t.Fatalf("une autre machine ne voit rien : %+v", other)
	}

	if err := s.Prune(ctx, now.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if all, _ := s.List(ctx, "pc", time.Time{}, 100); len(all) != 2 {
		t.Fatalf("après nettoyage, \"b\" a disparu : %+v", all)
	}
}

func TestFindingsAreStable(t *testing.T) {
	r := security.Report{MachineID: "pc", Protection: security.Protection{Firewall: []security.Firewall{{Profile: "Public"}}}}
	now := time.Now()
	a, b := security.Findings(r, now), security.Findings(r, now.Add(time.Minute))
	if len(a) != 1 || a[0].ID != b[0].ID {
		t.Fatalf("le même problème doit garder le même identifiant : %+v / %+v", a, b)
	}
}
