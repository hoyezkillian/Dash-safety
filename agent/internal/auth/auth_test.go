package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := SetPassword(path, "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path, false)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func login(s *Store, pw string) (*httptest.ResponseRecorder, error) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	r.RemoteAddr = "203.0.113.7:5555"
	return w, s.Login(w, r, pw)
}

func TestShortPasswordRefused(t *testing.T) {
	if err := SetPassword(filepath.Join(t.TempDir(), "a.json"), "court"); !errors.Is(err, ErrTooShort) {
		t.Fatalf("got %v", err)
	}
}

func TestNoPasswordMeansDisabled(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "absent.json"), false)
	if err != nil || s.Enabled() {
		t.Fatalf("enabled=%v err=%v", s.Enabled(), err)
	}
}

func TestLoginCreatesSession(t *testing.T) {
	s := newStore(t)
	w, err := login(s, "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("bad cookie: %+v", cookies)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/metrics", nil)
	r.AddCookie(cookies[0])
	if !s.Valid(r) {
		t.Fatal("session should be valid")
	}

	// une fois déconnecté, le même cookie ne marche plus
	s.Logout(httptest.NewRecorder(), r)
	if s.Valid(r) {
		t.Fatal("session should be closed")
	}
}

func TestSessionExpires(t *testing.T) {
	s := newStore(t)
	w, _ := login(s, "correct horse battery")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(w.Result().Cookies()[0])
	s.now = func() time.Time { return time.Now().Add(sessionTTL + time.Minute) }
	if s.Valid(r) {
		t.Fatal("expired session accepted")
	}
}

func TestLockoutAfterFailures(t *testing.T) {
	s := newStore(t)
	var got []Failure
	s.OnFailure = func(f Failure) { got = append(got, f) }
	for range maxFailures {
		if _, err := login(s, "mauvais"); !errors.Is(err, ErrInvalid) {
			t.Fatalf("got %v", err)
		}
	}
	if !got[len(got)-1].Locked {
		t.Fatal("last failure should lock")
	}
	// même le bon mot de passe est refusé pendant le blocage
	if _, err := login(s, "correct horse battery"); !errors.Is(err, ErrTooMany) {
		t.Fatalf("got %v", err)
	}
	// la fenêtre passée, on peut réessayer
	s.now = func() time.Time { return time.Now().Add(failWindow + time.Minute) }
	if _, err := login(s, "correct horse battery"); err != nil {
		t.Fatal(err)
	}
}
