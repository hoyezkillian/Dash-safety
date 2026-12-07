//go:build !windows && !linux

package security

import "context"

// Autres systèmes (macOS…) : seules les connexions réseau sont surveillées pour l'instant.
func isElevated() bool { return false }

func readProtection(context.Context) Protection {
	return Protection{Antivirus: []string{}, AntivirusLeftovers: []string{}, Firewall: []Firewall{}, QuickScanAgeDays: -1, ThreatsDetected: -1, ThreatsActive: -1}
}

func readServices(context.Context) ServiceList { return ServiceList{Items: []Service{}} }

func readEvents(context.Context, bool) EventLog {
	return EventLog{Items: []Event{}, Hours: eventHours, Reason: "Journal de sécurité pas encore pris en charge sur ce système."}
}

func processNames() map[int32]string { return nil }
