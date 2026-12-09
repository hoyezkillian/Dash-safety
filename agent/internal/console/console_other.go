//go:build !windows

package console

// Attach : hors Windows, le terminal est toujours là.
func Attach(bool) bool { return true }

// Alert : le message est déjà dans le terminal.
func Alert(string, string) {}
