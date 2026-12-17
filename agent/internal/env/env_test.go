package env

import "testing"

func TestGetFallsBackToOldName(t *testing.T) {
	t.Setenv("HUNE_TEST_X", "")
	t.Setenv("DASH_TEST_X", "ancien")
	if got := Get("HUNE_TEST_X"); got != "ancien" {
		t.Fatalf("Get = %q, want ancien", got)
	}
	t.Setenv("HUNE_TEST_X", "nouveau")
	if got := Get("HUNE_TEST_X"); got != "nouveau" {
		t.Fatalf("Get = %q, want nouveau (le nouveau nom passe en premier)", got)
	}
}
