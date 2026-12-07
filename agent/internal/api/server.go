// Package api expose les mesures de l'agent en JSON, protégées par un jeton.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/hoyezkillian/dash-safety/agent/internal/system"
)

// Source est ce dont l'API a besoin pour répondre. Le Collector la satisfait,
// et les tests peuvent fournir une fausse source sans toucher au vrai système.
type Source interface {
	Machine() system.Machine
	Metrics() system.Metrics
}

type Config struct {
	Token          string   // jeton secret attendu dans l'en-tête Authorization
	AllowedOrigins []string // sites web autorisés à appeler l'API depuis un navigateur (CORS)
}

// NewHandler construit le routeur HTTP de l'agent.
func NewHandler(src Source, cfg Config) http.Handler {
	mux := http.NewServeMux()

	// Route publique : permet de vérifier que l'agent tourne.
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	// Routes protégées par le jeton.
	mux.Handle("GET /api/machines", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, []system.Machine{src.Machine()})
	}))
	mux.Handle("GET /api/metrics", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
		m := src.Metrics()
		writeJSON(w, map[string]system.Metrics{m.MachineID: m})
	}))

	return cors(cfg.AllowedOrigins, mux)
}

// requireToken refuse la requête (401) si l'en-tête "Authorization: Bearer <jeton>" est absent ou faux.
func requireToken(token string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		// ConstantTimeCompare : la comparaison prend le même temps que le jeton soit
		// presque bon ou complètement faux, ce qui empêche de le deviner caractère par caractère.
		if !ok || token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	})
}

// cors autorise seulement les origines listées. Sans ça, n'importe quel site ouvert
// dans ton navigateur pourrait essayer d'interroger l'agent.
func cors(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(allowed, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions { // requête de vérification envoyée par le navigateur
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode json: %v", err)
	}
}
