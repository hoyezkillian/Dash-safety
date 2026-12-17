//go:build windows

// Package winwmi centralise les requêtes WMI (Windows) de l'agent.
// WMI n'aime pas les requêtes lancées en même temps depuis plusieurs goroutines
// (fiche matérielle + module HUNE Security au démarrage) : on les fait passer une par une,
// et on retente une fois si Windows répond par une erreur passagère.
package winwmi

import (
	"errors"
	"sync"
	"time"

	"github.com/yusufpapurcu/wmi"
)

var mu sync.Mutex

// Query remplit dst avec les objets de la classe WMI demandée.
// namespace vide = espace par défaut (root\cimv2).
func Query[T any](class, namespace string) ([]T, error) {
	mu.Lock()
	defer mu.Unlock()
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		var dst []T
		q := wmi.CreateQuery(&dst, "", class)
		if namespace == "" {
			err = wmi.Query(q, &dst)
		} else {
			err = wmi.QueryNamespace(q, &dst, namespace)
		}
		var mismatch *wmi.ErrFieldMismatch
		if err == nil || errors.As(err, &mismatch) {
			return dst, nil // une propriété absente sur ce PC n'est pas grave
		}
		time.Sleep(time.Second)
	}
	return nil, err
}
