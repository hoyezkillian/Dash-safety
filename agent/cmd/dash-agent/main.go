// dash-agent : le programme à lancer sur chaque machine à surveiller.
//
// Configuration par variables d'environnement (toutes optionnelles) :
//
//	DASH_ADDR             adresse d'écoute (défaut 127.0.0.1:8484 = accessible depuis ce PC uniquement)
//	DASH_TOKEN            jeton secret ; sinon il est lu ou créé dans le fichier DASH_TOKEN_FILE
//	DASH_TOKEN_FILE       défaut .dash-token (dans le dossier où tu lances l'agent)
//	DASH_ALLOWED_ORIGINS  sites autorisés, séparés par des virgules (défaut http://localhost:5173)
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/api"
	"github.com/hoyezkillian/dash-safety/agent/internal/system"
)

func main() {
	addr := envOr("DASH_ADDR", "127.0.0.1:8484")
	origins := strings.Split(envOr("DASH_ALLOWED_ORIGINS", "http://localhost:5173"), ",")

	token, err := loadOrCreateToken(envOr("DASH_TOKEN_FILE", ".dash-token"))
	if err != nil {
		log.Fatalf("jeton : %v", err)
	}

	// ctx est annulé quand on fait Ctrl + C : tout s'arrête proprement.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Une mesure toutes les 2 s, 30 points gardés = les 60 dernières secondes.
	collector := system.NewCollector(2*time.Second, 30)
	go collector.Run(ctx) // "go" lance la boucle en parallèle (une goroutine)

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.NewHandler(collector, api.Config{Token: token, AllowedOrigins: origins}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("\nDash-safety agent en écoute sur http://%s\n", addr)
	fmt.Printf("Jeton : %s\n", token)
	fmt.Printf("Origines autorisées : %s\n", strings.Join(origins, ", "))
	fmt.Println("Ctrl + C pour arrêter.")

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// loadOrCreateToken utilise DASH_TOKEN s'il existe, sinon lit le fichier,
// sinon génère un jeton aléatoire et l'enregistre (lisible par toi seul).
func loadOrCreateToken(path string) (string, error) {
	if t := strings.TrimSpace(os.Getenv("DASH_TOKEN")); t != "" {
		return t, nil
	}
	if b, err := os.ReadFile(path); err == nil {
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	fmt.Printf("Nouveau jeton créé dans %s\n", path)
	return token, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
