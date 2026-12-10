package gaming

import (
	"strings"
	"testing"
	"time"
)

func TestFrameWindowFPSAndLow(t *testing.T) {
	var w frameWindow
	for i := 0; i < 990; i++ {
		w.add(10) // 100 FPS
	}
	for i := 0; i < 10; i++ {
		w.add(50) // 1 % de saccades à 20 FPS
	}
	if f := w.fps(); f < 96 || f > 97 {
		t.Fatalf("fps = %v", f) // 1000 images en 10,4 s
	}
	if l := w.low1(); l < 19.5 || l > 20.5 {
		t.Fatalf("1 %% low = %v", l)
	}
}

func TestPresentMonOutputIsReadByColumnName(t *testing.T) {
	out := strings.Join([]string{
		"Application,ProcessID,SwapChainAddress,PresentRuntime,MsBetweenPresents",
		"eldenring.exe,4242,0x1,DXGI,16.6",
		"eldenring.exe,4242,0x1,DXGI,16.8",
		"chrome.exe,77,0x2,DXGI,8.3", // autre programme : ignoré
		"eldenring.exe,4242,0x1,DXGI,abc",
	}, "\n")
	f := newFPSMonitor(t.TempDir())
	f.pids = map[int32]bool{4242: true}
	f.read(strings.NewReader(out))
	w, ok := f.take()
	if !ok || w.frames != 2 {
		t.Fatalf("images : %d", w.frames)
	}
	if _, ok := f.take(); ok {
		t.Fatal("take doit remettre le compteur à zéro")
	}
	if _, ok := parseHeader([]string{"Application", "ProcessID", "FrameTime"}); !ok {
		t.Fatal("colonne FrameTime (PresentMon 2) non reconnue")
	}
}

func TestTrackerAddsFPS(t *testing.T) {
	var tr tracker
	t0 := time.Now()
	w := frameWindow{}
	for i := 0; i < 100; i++ {
		w.add(10)
	}
	tr.step(t0, 1, "Jeu", Sample{Frames: &w})
	c := tr.cur
	if c.FPSAvg == nil || *c.FPSAvg != 100 || c.FPSNow == nil || *c.FPSNow != 100 {
		t.Fatalf("fps : %+v", c)
	}
	tr.step(t0.Add(20*time.Second), 1, "Jeu", Sample{})
	if tr.cur.FPSNow != nil || tr.cur.FPSAvg == nil {
		t.Fatal("sans images, FPSNow s'efface mais la moyenne reste")
	}
}
