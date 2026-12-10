//go:build !windows

package gaming

import (
	"context"
	"os/exec"
)

// Hors Windows, Steam ne laisse pas de trace simple : on regarde les processus (gameFromProcesses).
func runningAppID() int { return 0 }

func command(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}
