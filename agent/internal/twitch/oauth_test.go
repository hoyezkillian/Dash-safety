package twitch

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedirectURIUsesLocalhost(t *testing.T) {
	r := httptest.NewRequest("GET", "http://127.0.0.1:8484/api/twitch/auth/start", nil)
	if got := RedirectURI(r); got != "http://localhost:8484/api/twitch/auth/callback" {
		t.Fatal(got)
	}
	r = httptest.NewRequest("GET", "https://pc.tailnet.ts.net/x", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := RedirectURI(r); got != "https://pc.tailnet.ts.net/api/twitch/auth/callback" {
		t.Fatal(got)
	}
}

func TestConnectAccountThenChangeTitle(t *testing.T) {
	var patched map[string]string
	var patchedFor string
	fake := http.NewServeMux()
	fake.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("grant_type") == "authorization_code" && (r.Form.Get("code") != "good" || r.Form.Get("redirect_uri") == "") {
			w.WriteHeader(400)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"user-tok","refresh_token":"ref","expires_in":14000}`)
	})
	fake.HandleFunc("GET /helix/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer user-tok" {
			w.WriteHeader(401)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"id":"42","login":"keywoz","display_name":"Keywoz"}]}`)
	})
	fake.HandleFunc("PATCH /helix/channels", func(w http.ResponseWriter, r *http.Request) {
		patchedFor = r.URL.Query().Get("broadcaster_id")
		_ = json.NewDecoder(r.Body).Decode(&patched)
		w.WriteHeader(204)
	})
	srv := httptest.NewServer(fake)
	defer srv.Close()

	m, err := New(filepath.Join(t.TempDir(), "twitch.json"), filepath.Join(t.TempDir(), "twitch.db"))
	if err != nil {
		t.Fatal(err)
	}
	m.s.ClientID, m.s.ClientSecret = "cid", "secret"
	m.resetClient()
	m.client.AuthURL, m.client.APIURL = srv.URL+"/token", srv.URL+"/helix"

	mux := http.NewServeMux()
	m.Routes(func(p string, h http.HandlerFunc) { mux.HandleFunc(p, h) })
	m.PublicRoutes(func(p string, h http.HandlerFunc) { mux.HandleFunc(p, h) })
	do := func(method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}

	rec := do("POST", "http://127.0.0.1:8484/api/twitch/auth/start", "")
	var start struct{ URL string }
	_ = json.Unmarshal(rec.Body.Bytes(), &start)
	u, _ := url.Parse(start.URL)
	state := u.Query().Get("state")
	if state == "" || u.Query().Get("scope") != "channel:manage:broadcast" {
		t.Fatalf("adresse de connexion : %s", start.URL)
	}

	// un state inventé est refusé
	do("GET", "/api/twitch/auth/callback?state=forged&code=good", "")
	if m.Overview(t.Context()).Account != nil {
		t.Fatal("connexion acceptée avec un state inventé")
	}
	rec = do("GET", "/api/twitch/auth/callback?state="+state+"&code=good", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("retour : %d", rec.Code)
	}
	ov := m.Overview(t.Context())
	if ov.Account == nil || ov.Account.Login != "keywoz" || ov.AuthError != "" || ov.Channel != "keywoz" {
		t.Fatalf("compte : %+v %q", ov.Account, ov.AuthError)
	}
	// le state ne sert qu'une fois
	do("GET", "/api/twitch/auth/callback?state="+state+"&code=good", "")
	if m.Overview(t.Context()).AuthError == "" {
		t.Fatal("state réutilisé accepté")
	}

	if rec := do("PUT", "/api/twitch/channel", `{"title":"Malenia no hit","gameId":"1245620"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("titre : %d %s", rec.Code, rec.Body)
	}
	if patchedFor != "42" || patched["title"] != "Malenia no hit" || patched["game_id"] != "1245620" {
		t.Fatalf("envoyé à Twitch : %s %v", patchedFor, patched)
	}
	// le jeton ne repart jamais vers la page
	if b, _ := json.Marshal(m.Overview(t.Context())); strings.Contains(string(b), "user-tok") || strings.Contains(string(b), "ref") && strings.Contains(string(b), "refreshToken") {
		t.Fatal("jeton exposé")
	}
}
