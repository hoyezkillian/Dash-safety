package security

import (
	"testing"
	"time"
)

func TestScope(t *testing.T) {
	for ip, want := range map[string]string{
		"192.168.1.93":   "lan",
		"10.0.0.4":       "lan",
		"fe80::1":        "lan",
		"35.186.224.39":  "internet",
		"2a00:1450::200": "internet",
	} {
		if got := Scope(ip); got != want {
			t.Errorf("Scope(%s) = %s, attendu %s", ip, got, want)
		}
	}
}

func TestMarkBruteForce(t *testing.T) {
	base := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	var evs []Event
	for i := range 5 { // 5 échecs en 4 minutes depuis la même IP → critique
		evs = append(evs, Event{Kind: "login_failed", Severity: "warning", SourceIP: "185.220.101.47", Time: base.Add(time.Duration(i) * time.Minute)})
	}
	// 2 échecs espacés d'une heure depuis une autre IP → reste un avertissement
	evs = append(evs,
		Event{Kind: "login_failed", Severity: "warning", SourceIP: "45.95.147.12", Time: base},
		Event{Kind: "login_failed", Severity: "warning", SourceIP: "45.95.147.12", Time: base.Add(time.Hour)},
	)
	MarkBruteForce(evs)
	for i, e := range evs {
		want := "warning"
		if i < 5 {
			want = "critical"
		}
		if e.Severity != want {
			t.Errorf("événement %d (%s) : gravité %s, attendu %s", i, e.SourceIP, e.Severity, want)
		}
	}
}

const sampleXML = `<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><EventID>4625</EventID><EventRecordID>1234</EventRecordID><TimeCreated SystemTime='2026-12-07T14:10:00.1234567Z'/></System><EventData><Data Name='TargetUserName'>killian</Data><Data Name='LogonType'>10</Data><Data Name='IpAddress'>45.95.147.12</Data></EventData></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><EventID>4624</EventID><EventRecordID>1235</EventRecordID><TimeCreated SystemTime='2026-12-07T14:11:00.0000000Z'/></System><EventData><Data Name='TargetUserName'>DWM-3</Data><Data Name='LogonType'>2</Data><Data Name='IpAddress'>-</Data></EventData></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><EventID>4624</EventID><EventRecordID>1236</EventRecordID><TimeCreated SystemTime='2026-12-07T14:12:00.0000000Z'/></System><EventData><Data Name='TargetUserName'>ghost</Data><Data Name='LogonType'>7</Data><Data Name='IpAddress'>127.0.0.1</Data></EventData></Event>`

func TestWindowsEvents(t *testing.T) {
	raw, err := ParseWinEvents([]byte(sampleXML))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 3 {
		t.Fatalf("%d événements lus, attendu 3", len(raw))
	}
	var got []Event
	for _, r := range raw {
		if e, ok := InterpretWinEvent(r); ok {
			got = append(got, e)
		}
	}
	if len(got) != 2 { // DWM-3 est un compte technique : ignoré
		t.Fatalf("%d événements gardés, attendu 2 : %+v", len(got), got)
	}
	if got[0].Kind != "login_failed" || got[0].User != "killian" || got[0].SourceIP != "45.95.147.12" || got[0].Message != "Échec d’ouverture de session · bureau à distance" {
		t.Errorf("échec mal interprété : %+v", got[0])
	}
	if got[1].Kind != "login_success" || got[1].User != "ghost" || got[1].SourceIP != "" {
		t.Errorf("déverrouillage mal interprété : %+v", got[1])
	}
}

func TestParseJournal(t *testing.T) {
	out := []byte(`2026-12-07T15:00:01+0100 srv sshd[812]: Failed password for invalid user admin from 45.95.147.12 port 51234 ssh2
2026-12-07T15:00:05+0100 srv sshd[812]: Accepted publickey for killian from 192.168.1.20 port 50022 ssh2: ED25519 SHA256:abc
2026-12-07T15:01:00+0100 srv sudo[900]:  killian : TTY=pts/0 ; PWD=/home/killian ; USER=root ; COMMAND=/usr/bin/apt upgrade
2026-12-07T15:02:00+0100 srv sshd[812]: Connection closed by 1.2.3.4 port 22`)
	evs := ParseJournal(out)
	if len(evs) != 3 {
		t.Fatalf("%d événements, attendu 3 : %+v", len(evs), evs)
	}
	if evs[0].Kind != "login_failed" || evs[0].User != "admin" || evs[0].SourceIP != "45.95.147.12" {
		t.Errorf("échec SSH : %+v", evs[0])
	}
	if evs[1].Kind != "login_success" || evs[1].Message != "Connexion SSH par clé" {
		t.Errorf("connexion SSH : %+v", evs[1])
	}
	if evs[2].Kind != "sudo" || evs[2].Message != "sudo /usr/bin/apt upgrade" {
		t.Errorf("sudo : %+v", evs[2])
	}
}

func TestFirewallsFromUnits(t *testing.T) {
	// Cas réel : Linux Mint avec ufw actif, nftables installé mais arrêté, firewalld absent.
	out := "Id=ufw.service\nLoadState=loaded\nActiveState=active\n\n" +
		"Id=firewalld.service\nLoadState=not-found\nActiveState=inactive\n\n" +
		"Id=nftables.service\nLoadState=loaded\nActiveState=inactive\n"
	got := firewallsFromUnits(parseSystemctlShow(out))
	if len(got) != 1 || got[0].Profile != "ufw" || !got[0].Enabled {
		t.Fatalf("ufw actif seul attendu, obtenu %+v", got)
	}

	// Aucun pare-feu actif : on montre les installés, désactivés.
	out = "Id=ufw.service\nLoadState=loaded\nActiveState=inactive\n\n" +
		"Id=firewalld.service\nLoadState=not-found\nActiveState=inactive\n"
	got = firewallsFromUnits(parseSystemctlShow(out))
	if len(got) != 1 || got[0].Profile != "ufw" || got[0].Enabled {
		t.Fatalf("ufw désactivé attendu, obtenu %+v", got)
	}

	// Rien d'installé : liste vide (et non nil, pour le JSON).
	if got = firewallsFromUnits(parseSystemctlShow("Id=ufw.service\nLoadState=not-found\n")); got == nil || len(got) != 0 {
		t.Fatalf("liste vide attendue, obtenu %#v", got)
	}
}
