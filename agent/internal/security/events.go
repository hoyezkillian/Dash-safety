package security

import (
	"fmt"
	"sort"
	"time"
)

// eventHours : on lit les événements des dernières 24 heures.
const eventHours = 24

// Seuil de "force brute" : à partir de 5 échecs en 10 minutes pour la même source
// (même IP, ou même compte si l'IP est inconnue), les échecs passent en critique.
const (
	bruteForceCount  = 5
	bruteForceWindow = 10 * time.Minute
)

// MarkBruteForce repère les rafales d'échecs de connexion et les passe en "critical".
func MarkBruteForce(events []Event) {
	bySource := map[string][]int{}
	for i, e := range events {
		if e.Kind != "login_failed" {
			continue
		}
		key := e.SourceIP
		if key == "" {
			key = "user:" + e.User
		}
		bySource[key] = append(bySource[key], i)
	}
	for _, idx := range bySource {
		sort.Slice(idx, func(a, b int) bool { return events[idx[a]].Time.Before(events[idx[b]].Time) })
		// fenêtre glissante : start..end couvre au plus 10 minutes
		start := 0
		for end := range idx {
			for events[idx[end]].Time.Sub(events[idx[start]].Time) > bruteForceWindow {
				start++
			}
			if end-start+1 >= bruteForceCount {
				for k := start; k <= end; k++ {
					e := &events[idx[k]]
					if e.Severity != "critical" {
						e.Severity = "critical"
						e.Message += fmt.Sprintf(" · rafale d’au moins %d échecs en 10 min", bruteForceCount)
					}
				}
			}
		}
	}
}

// sortEvents : du plus récent au plus ancien, et au plus `max` éléments.
func sortEvents(events []Event, max int) []Event {
	sort.Slice(events, func(i, j int) bool { return events[i].Time.After(events[j].Time) })
	if len(events) > max {
		events = events[:max]
	}
	return events
}
