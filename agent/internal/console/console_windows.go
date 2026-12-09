//go:build windows

package console

import (
	"log"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32       = windows.NewLazySystemDLL("kernel32.dll")
	procAttach     = kernel32.NewProc("AttachConsole")
	procAlloc      = kernel32.NewProc("AllocConsole")
	procMessageBox = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW")
	attachParent   = ^uintptr(0) // ATTACH_PARENT_PROCESS
	hasConsole     bool
)

// Attach rebranche les sorties sur le terminal qui a lancé le .exe, s'il y en a un.
// need = true (ex. -set-password, qui pose une question) : ouvre une console sinon.
// Renvoie true si une console est disponible.
func Attach(need bool) bool {
	// Compilé en mode console (go run), ou sortie redirigée : rien à faire.
	if hasStdout() {
		hasConsole = true
		return true
	}
	ok, _, _ := procAttach.Call(attachParent)
	if ok == 0 && need {
		ok, _, _ = procAlloc.Call()
	}
	if ok == 0 {
		return false
	}
	if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout, os.Stderr = out, out
		log.SetOutput(out)
	}
	if in, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		os.Stdin = in
	}
	hasConsole = true
	return true
}

// hasStdout : une vraie sortie existe (console ou redirection vers un fichier).
func hasStdout() bool {
	h, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	return err == nil && h != 0 && h != windows.InvalidHandle
}

// Alert affiche une erreur dans une boîte de dialogue quand aucune console n'est là.
func Alert(title, text string) {
	if hasConsole {
		return
	}
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	procMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10) // MB_ICONERROR
}
