package history

import (
	"context"
	"log"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/security"
)

// ReportSource : ce dont le Recorder a besoin (le collecteur du module Sécurité).
type ReportSource interface {
	Report() security.Report
}

// Record copie régulièrement le journal et les détections dans la base.
// onNew reçoit les événements jamais vus auparavant (c'est là que partent les alertes).
func Record(ctx context.Context, store *Store, src ReportSource, every time.Duration, onNew func([]security.Event)) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	lastPrune := time.Time{}
	for {
		r := src.Report()
		now := time.Now()
		events := append(append([]security.Event{}, r.Events.Items...), security.Findings(r, now)...)
		added, err := store.Add(ctx, events)
		if err != nil {
			log.Printf("historique : %v", err)
		} else if len(added) > 0 && onNew != nil {
			onNew(added)
		}
		if now.Sub(lastPrune) > 24*time.Hour {
			if err := store.Prune(ctx, now.Add(-Retention)); err != nil {
				log.Printf("historique (nettoyage) : %v", err)
			}
			lastPrune = now
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
