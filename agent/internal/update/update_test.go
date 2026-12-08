package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v0.7.0", "v0.8.0", true},
		{"v0.7.0", "v0.7.1", true},
		{"v0.7.0", "v1.0.0", true},
		{"v0.10.0", "v0.9.0", false},
		{"v0.7.0", "v0.7.0", false},
		{"dev", "v0.7.0", false},
		{"v0.7.0", "v0.8.0-beta", false},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestSwap(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "app.exe")
	must(t, os.WriteFile(exe, []byte("old"), 0o755))
	must(t, os.WriteFile(exe+".new", []byte("new"), 0o755))
	must(t, Swap(exe))
	if b, _ := os.ReadFile(exe); string(b) != "new" {
		t.Fatalf("exe = %q", b)
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "old" {
		t.Fatalf("old = %q", b)
	}
}

func TestDownloadChecksDigest(t *testing.T) {
	body := []byte("binary")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer srv.Close()
	sum := sha256.Sum256(body)
	dst := filepath.Join(t.TempDir(), "x")

	if err := download(context.Background(), srv.Client(), srv.URL, "sha256:"+hex.EncodeToString(sum[:]), dst); err != nil {
		t.Fatalf("bonne empreinte refusée : %v", err)
	}
	if err := download(context.Background(), srv.Client(), srv.URL, "sha256:00", dst); err == nil {
		t.Fatal("mauvaise empreinte acceptée")
	}
}

func TestCheck(t *testing.T) {
	// Les machines de la CI GitHub tournent sous systemd (INVOCATION_ID défini) :
	// on simule un lancement normal du .exe.
	t.Setenv("INVOCATION_ID", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v0.8.0","html_url":"https://example/r"}`)
	}))
	defer srv.Close()
	m := &Module{Version: "v0.7.0", URL: srv.URL, Client: srv.Client()}
	if info := m.Check(context.Background()); !info.Available || info.Latest != "v0.8.0" {
		t.Fatalf("info = %+v", info)
	}
	if info := (&Module{Version: "dev"}).Check(context.Background()); info.Supported {
		t.Fatal("dev ne doit pas proposer de mise à jour")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
