package gaming

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// gpuReader lit la charge et la température d'une carte NVIDIA avec nvidia-smi,
// installé avec le pilote. Sans carte NVIDIA, il abandonne après le premier essai.
type gpuReader struct {
	path    string
	checked bool
}

func newGPUReader() *gpuReader { return &gpuReader{} }

func (g *gpuReader) read(ctx context.Context) (load, temp float64, ok bool) {
	if !g.checked {
		g.checked = true
		g.path, _ = exec.LookPath("nvidia-smi")
	}
	if g.path == "" {
		return 0, 0, false
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := command(ctx, g.path, "--query-gpu=utilization.gpu,temperature.gpu", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return 0, 0, false
	}
	return parseNvidiaSMI(string(out))
}

// parseNvidiaSMI lit « 87, 71 » (première carte seulement).
func parseNvidiaSMI(out string) (load, temp float64, ok bool) {
	line, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	a, b, found := strings.Cut(line, ",")
	if !found {
		return 0, 0, false
	}
	l, err1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
	t, err2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return l, t, true
}
