package api

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"net/http/httptest"

	"github.com/hoyezkillian/dash-safety/agent/internal/auth"
)

// Mode mot de passe : connexion, cookie de session, protection CSRF des écritures.
func TestPasswordLogin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := auth.SetPassword(path, "un mot de passe long"); err != nil {
		t.Fatal(err)
	}
	store, err := auth.Load(path, false)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(fakeSource{}, Config{Token: "secret", Auth: store, Modules: []Module{echoModule{}}})

	post := func(path, body string, cookie *http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := post("/api/login", `{"password":"faux"}`, nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad password: %d", rec.Code)
	}
	rec := post("/api/login", `{"password":"un mot de passe long"}`, nil, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("login: %d", rec.Code)
	}
	cookie := rec.Result().Cookies()[0]

	// lecture avec le cookie : OK
	req := httptest.NewRequest("GET", "/api/metrics", nil)
	req.AddCookie(cookie)
	got := httptest.NewRecorder()
	h.ServeHTTP(got, req)
	if got.Code != http.StatusOK {
		t.Fatalf("metrics with session: %d", got.Code)
	}

	// écriture sans l'en-tête X-Dash : refusée (un autre site pourrait l'envoyer)
	if rec := post("/api/echo", "", cookie, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("write without X-Dash: %d", rec.Code)
	}
	if rec := post("/api/echo", "", cookie, map[string]string{"X-Dash": "1"}); rec.Code != http.StatusNoContent {
		t.Fatalf("write with X-Dash: %d", rec.Code)
	}
	// le jeton marche toujours (scripts, outils)
	if rec := post("/api/echo", "", nil, map[string]string{"Authorization": "Bearer secret"}); rec.Code != http.StatusNoContent {
		t.Fatalf("write with token: %d", rec.Code)
	}
}

type echoModule struct{}

func (echoModule) Routes(add func(string, http.HandlerFunc)) {
	add("POST /api/echo", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
}
