//go:build windows

package elevate

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Supported indique si Relaunch peut marcher ici.
func Supported() bool { return true }

// Relaunch démarre une nouvelle copie du .exe en administrateur, avec ces arguments.
// L'appel attend ta réponse à la fenêtre UAC : nil = accepté, ErrCancelled = refusé.
func Relaunch(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	// ComposeCommandLine ajoute les guillemets nécessaires (chemins avec espaces, OneDrive…).
	params, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	if err != nil {
		return err
	}
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(exe))

	err = windows.ShellExecute(0, verb, file, params, dir, windows.SW_SHOWNORMAL)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return ErrCancelled
	}
	return err
}
