//go:build windows

package gaming

import (
	"context"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// runningAppID : Steam écrit le jeu en cours dans HKCU\Software\Valve\Steam\RunningAppID (0 = aucun).
func runningAppID() int {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("RunningAppID")
	if err != nil {
		return 0
	}
	return int(v)
}

// command : le .exe tourne sans console, il faut cacher celle des outils lancés.
func command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd
}
