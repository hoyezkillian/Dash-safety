package security

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Sous Linux (ton futur serveur Debian) : services via systemd, connexions SSH et sudo via journalctl.

func isElevated() bool { return os.Geteuid() == 0 }

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}

func readProtection(ctx context.Context) Protection {
	p := Protection{Available: true, Antivirus: []string{}, AntivirusLeftovers: []string{}, Firewall: []Firewall{}, QuickScanAgeDays: -1, ThreatsDetected: -1, ThreatsActive: -1}
	for _, fw := range []string{"ufw", "firewalld", "nftables", "fail2ban"} {
		out, err := run(ctx, "systemctl", "is-active", fw)
		state := strings.TrimSpace(string(out))
		if state == "" && err != nil {
			continue
		}
		if state == "inactive" || state == "active" || state == "failed" {
			p.FirewallAvailable = true
			p.Firewall = append(p.Firewall, Firewall{Profile: fw, Enabled: state == "active"})
		}
	}
	if out, err := run(ctx, "systemctl", "is-active", "clamav-daemon"); err == nil && strings.TrimSpace(string(out)) == "active" {
		p.Antivirus = append(p.Antivirus, "ClamAV")
	}
	return p
}

var importantLinux = map[string]bool{"ssh": true, "sshd": true, "fail2ban": true, "ufw": true, "nftables": true, "firewalld": true, "docker": true, "nginx": true, "cron": true, "unattended-upgrades": true}

func readServices(ctx context.Context) ServiceList {
	list := ServiceList{Items: []Service{}}
	out, err := run(ctx, "systemctl", "list-units", "--type=service", "--all", "--no-legend", "--plain", "--no-pager")
	if err != nil {
		return list
	}
	list.Available = true
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		// colonnes : unité, chargement, état actif, sous-état, description
		f := strings.Fields(sc.Text())
		if len(f) < 4 {
			continue
		}
		name := strings.TrimSuffix(f[0], ".service")
		state := f[2] // active, inactive, failed
		switch state {
		case "active":
			state = "running"
			list.Running++
		case "failed":
			list.Stopped++
		default:
			state = "stopped"
			list.Stopped++
		}
		list.Total++
		if importantLinux[name] || state == "failed" {
			expected := ""
			if importantLinux[name] {
				expected = "running"
			}
			list.Items = append(list.Items, Service{Name: name, DisplayName: strings.Join(f[4:], " "), State: state, Important: importantLinux[name], Expected: expected})
		}
	}
	return list
}

func readEvents(ctx context.Context, elevated bool) EventLog {
	log := EventLog{Items: []Event{}, Hours: eventHours}
	out, err := run(ctx, "journalctl", "--since", "24 hours ago", "-o", "short-iso", "--no-pager", "-t", "sshd", "-t", "sshd-session", "-t", "sudo")
	if err != nil {
		log.Reason = "journalctl indisponible : " + err.Error()
		return log
	}
	if !elevated && len(bytes.TrimSpace(out)) == 0 {
		log.Reason = "Le journal système n’est lisible qu’en root ou membre du groupe adm."
		return log
	}
	log.Available = true
	log.Items = ParseJournal(out)
	MarkBruteForce(log.Items)
	log.Items = sortEvents(log.Items, 200)
	return log
}

// processNames : sous Linux, gopsutil lit /proc directement, pas besoin de table préparée.
func processNames() map[int32]string { return nil }
