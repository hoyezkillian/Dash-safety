package appdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveMovesOldFolder(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, legacy)
	if err := os.MkdirAll(old, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "token"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := resolve(base)
	if got != filepath.Join(base, Name) {
		t.Fatalf("resolve = %s", got)
	}
	if b, err := os.ReadFile(filepath.Join(got, "token")); err != nil || string(b) != "secret" {
		t.Fatalf("jeton perdu : %q %v", b, err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("l'ancien dossier existe encore")
	}
}

func TestResolveKeepsNewFolder(t *testing.T) {
	base := t.TempDir()
	for _, d := range []string{Name, legacy} {
		if err := os.MkdirAll(filepath.Join(base, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if got := resolve(base); got != filepath.Join(base, Name) {
		t.Fatalf("resolve = %s", got)
	}
}

func TestResolveFreshInstall(t *testing.T) {
	base := t.TempDir()
	if got := resolve(base); got != filepath.Join(base, Name) {
		t.Fatalf("resolve = %s", got)
	}
}
