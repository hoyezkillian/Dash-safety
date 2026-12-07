package system

import (
	"context"
	"testing"
)

func TestRate(t *testing.T) {
	cases := []struct {
		name      string
		prev, cur uint64
		secs      float64
		want      float64
	}{
		{"débit normal", 1000, 3000, 2, 1000},
		{"première mesure", 0, 5000, 2, 0},
		{"compteur remis à zéro", 5000, 100, 2, 0},
		{"temps nul", 1000, 2000, 0, 0},
	}
	for _, c := range cases {
		if got := Rate(c.prev, c.cur, c.secs); got != c.want {
			t.Errorf("%s : Rate(%d, %d, %v) = %v, attendu %v", c.name, c.prev, c.cur, c.secs, got, c.want)
		}
	}
}

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"  ASUSTeK COMPUTER INC. ": "ASUSTeK COMPUTER INC.",
		"To be filled by O.E.M.":   "",
		"Default string":           "",
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestMemoryTypeLabel(t *testing.T) {
	if memoryTypeLabel(26) != "DDR4" || memoryTypeLabel(34) != "DDR5" || memoryTypeLabel(0) != "" {
		t.Error("codes SMBIOS mal traduits")
	}
}

// ReadHardware doit toujours renvoyer des listes (jamais nil), sinon le JSON contiendrait null.
func TestReadHardwareNeverNil(t *testing.T) {
	hw := ReadHardware(context.Background())
	if hw.GPUs == nil || hw.Storage == nil || hw.Memory.Modules == nil {
		t.Fatalf("listes nil : %+v", hw)
	}
	if hw.CPU.Threads == 0 {
		t.Error("nombre de threads non lu")
	}
}
