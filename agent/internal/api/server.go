// Package api expose les mesures de l'agent en JSON, protégées par un jeton.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/alerts"
	"github.com/hoyezkillian/dash-safety/agent/internal/elevate"
	"github.com/hoyezkillian/dash-safety/agent/internal/security"
	"github.com/hoyezkillian/dash-safety/agent/internal/system"
)

// SecuritySource fournit le rapport de sécurité (connexions, antivirus, journal…).
type SecuritySource interface {
	Report() security.Report
}

// Source est ce dont l'API a besoin pour répondre. Le Collector la satisfait,
// et les tests peuvent fournir une fausse source sans toucher au vrai système.
// HistorySource : événements gardés en base (package history).
type HistorySource interface {
	List(ctx context.Context, machineID string, since time.Time, limit int) ([]security.Event, error)
}

// AlertSettings : réglages des alertes (package alerts).
type AlertSettings interface {
	Public() alerts.Public
	Update(webhook *string, minSeverity string) error
	Test(ctx context.Context) error
}

type Source interface {
	Machine() system.Machine
	Metrics() system.Metrics
	Hardware() system.Hardware
}

type Config struct {
	Token          string         // jeton secret attendu dans l'en-tête Authorization
	AllowedOrigins []string       // sites web autorisés à appeler l'API depuis un navigateur (CORS)
	AllowedHosts   []string       // noms d'hôte acceptés (protection DNS rebinding) ; vide = tous
	UI             http.Handler   // interface embarquée, servie sur "/" (optionnel)
	Launcher       http.Handler   // fenêtre de choix, servie sur "/launcher" (optionnel)
	Security       SecuritySource // module Sécurité (optionnel)
	// Launch ouvre le dashboard en mode "app" ou "web" (optionnel, appelé par la fenêtre de choix)
	Launch  func(mode string) error
	History HistorySource // historique SQLite (optionnel)
	Alerts  AlertSettings // réglages des alertes Discord (optionnel)
	// Elevate relance l'agent en administrateur (POST /api/elevate). Optionnel.
	Elevate func() error
	// Modules : Home Manager, Twitch, Gaming… Chacun déclare ses routes dans son
	// propre package ; elles sont toutes protégées par le jeton.
	Modules []Module
}

// Module : un module de l'outil qui ajoute ses propres routes à l'API.
// add enregistre une route (ex. "GET /api/twitch") derrière la vérification du jeton.
type Module interface {
	Routes(add func(pattern string, h http.HandlerFunc))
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

	mux.Handle("GET /api/hardware", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
		hw := src.Hardware()
		writeJSON(w, map[string]system.Hardware{hw.MachineID: hw})
	}))

	if cfg.Security != nil {
		mux.Handle("GET /api/security", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			rep := cfg.Security.Report()
			writeJSON(w, map[string]security.Report{rep.MachineID: rep})
		}))
	}

	if cfg.History != nil && cfg.Security != nil {
		mux.Handle("GET /api/history", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			days, err := strconv.Atoi(r.URL.Query().Get("days"))
			if err != nil || days < 1 || days > 90 {
				days = 7
			}
			id := cfg.Security.Report().MachineID
			events, err := cfg.History.List(r.Context(), id, time.Now().Add(-time.Duration(days)*24*time.Hour), 1000)
			if err != nil {
				log.Printf("history: %v", err)
				http.Error(w, `{"error":"history unavailable"}`, http.StatusInternalServerError)
				return
			}
			writeJSON(w, map[string][]security.Event{id: events})
		}))
	}

	if cfg.Alerts != nil {
		mux.Handle("GET /api/settings/alerts", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, cfg.Alerts.Public())
		}))
		mux.Handle("PUT /api/settings/alerts", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				DiscordWebhook *string `json:"discordWebhook"` // absent = inchangé, "" = supprimer
				MinSeverity    string  `json:"minSeverity"`
			}
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
				http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
				return
			}
			if body.DiscordWebhook != nil && cfg.Alerts.Public().FromEnv {
				http.Error(w, `{"error":"webhook is set by DASH_DISCORD_WEBHOOK"}`, http.StatusConflict)
				return
			}
			if err := cfg.Alerts.Update(body.DiscordWebhook, body.MinSeverity); err != nil {
				if errors.Is(err, alerts.ErrInvalidWebhook) {
					http.Error(w, `{"error":"invalid webhook"}`, http.StatusBadRequest)
					return
				}
				http.Error(w, `{"error":"invalid settings"}`, http.StatusBadRequest)
				return
			}
			writeJSON(w, cfg.Alerts.Public())
		}))
		mux.Handle("POST /api/settings/alerts/test", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			if err := cfg.Alerts.Test(r.Context()); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadGateway)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}))
	}

	for _, m := range cfg.Modules {
		m.Routes(func(pattern string, h http.HandlerFunc) {
			mux.Handle(pattern, requireToken(cfg.Token, h))
		})
	}

	if cfg.UI != nil {
		mux.Handle("GET /", cfg.UI)
	}
	if cfg.Launcher != nil {
		mux.Handle("GET /launcher", cfg.Launcher)
	}
	if cfg.Launch != nil {
		mux.Handle("POST /api/launch", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			mode := r.URL.Query().Get("mode")
			if mode != "app" && mode != "web" {
				http.Error(w, `{"error":"mode must be app or web"}`, http.StatusBadRequest)
				return
			}
			if err := cfg.Launch(mode); err != nil {
				http.Error(w, `{"error":"launch failed"}`, http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}))
	}

	if cfg.Elevate != nil {
		mux.Handle("POST /api/elevate", requireToken(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
			switch err := cfg.Elevate(); {
			case err == nil:
				w.WriteHeader(http.StatusAccepted) // accepté : l'agent va redémarrer
			case errors.Is(err, elevate.ErrCancelled):
				http.Error(w, `{"error":"cancelled"}`, http.StatusConflict)
			case errors.Is(err, elevate.ErrUnsupported):
				http.Error(w, `{"error":"unsupported"}`, http.StatusNotImplemented)
			default:
				log.Printf("elevate: %v", err)
				http.Error(w, `{"error":"elevate failed"}`, http.StatusInternalServerError)
			}
		}))
	}

	return checkHost(cfg.AllowedHosts, cors(cfg.AllowedOrigins, mux))
}

// checkHost refuse les requêtes dont l'en-tête Host n'est pas attendu.
// Ça bloque l'attaque "DNS rebinding" : un site piégé dont le nom pointe soudain vers
// 127.0.0.1 pourrait sinon lire la page (et donc le jeton) comme s'il était l'agent.
func checkHost(allowed []string, next http.Handler) http.Handler {
	if len(allowed) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if !slices.Contains(allowed, strings.ToLower(host)) {
			http.Error(w, "host not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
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
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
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
