package launcher

import (
	"slices"
	"testing"
)

func TestAppArgs(t *testing.T) {
	a := appArgs("http://127.0.0.1:8484", 1280, 860, `C:\\Users\\x\\AppData\\Roaming\\dash-safety\\browser`)
	for _, want := range []string{"--app=http://127.0.0.1:8484", "--window-size=1280,860", "--no-first-run", "--disable-sync", `--user-data-dir=C:\\Users\\x\\AppData\\Roaming\\dash-safety\\browser`} {
		if !slices.Contains(a, want) {
			t.Errorf("il manque %q dans %v", want, a)
		}
	}
	if slices.ContainsFunc(appArgs("u", 1, 1, ""), func(s string) bool { return len(s) > 15 && s[:16] == "--user-data-dir=" }) {
		t.Error("pas de --user-data-dir sans dossier")
	}
}
