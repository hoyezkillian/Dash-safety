// dash-agent : le programme à lancer sur chaque machine à surveiller.
// Il mesure la machine, expose l'API et sert le dashboard : double-clic, et le navigateur s'ouvre.
//
// Configuration par variables d'environnement (toutes optionnelles) :
//
//	DASH_ADDR             adresse d'écoute (défaut 127.0.0.1:8484 = accessible depuis ce PC uniquement)
//	DASH_TOKEN            jeton secret ; sinon il est lu ou créé dans DASH_TOKEN_FILE
//	DASH_TOKEN_FILE       défaut : <dossier de config utilisateur>/dash-safety/token
//	DASH_ALLOWED_ORIGINS  sites autorisés en CORS, séparés par des virgules (défaut http://localhost:5173, pour le dev)
//	DASH_NO_BROWSER       mettre à 1 pour ne rien ouvrir au démarrage
//	DASH_OPEN             "app" ou "web" pour sauter la fenêtre de choix
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/api"
	"github.com/hoyezkillian/dash-safety/agent/internal/launcher"
	"github.com/hoyezkillian/dash-safety/agent/internal/security"
	"github.com/hoyezkillian/dash-safety/agent/internal/system"
	"github.com/hoyezkillian/dash-safety/agent/internal/webui"
)

// version est remplie à la compilation par scripts/build.sh (-ldflags "-X main.version=v0.4.0").
var version = "dev"

func main() {
	addr := envOr("DASH_ADDR", "127.0.0.1:8484")
	origins := strings.Split(envOr("DASH_ALLOWED_ORIGINS", "http://localhost:5173"), ",")

	tokenFile := os.Getenv("DASH_TOKEN_FILE")
	if tokenFile == "" {
		tokenFile = defaultTokenFile()
	}
	token, err := loadOrCreateToken(tokenFile)
	if err != nil {
		fail("jeton : %v", err)
	}

	// On ouvre le port avant tout : si l'agent tourne déjà, on ouvre juste le navigateur.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if isLoopback(addr) {
			fmt.Println("Dash-safety semble déjà lancé : ouverture du dashboard.")
			_ = launcher.OpenBrowser("http://" + addr)
			return
		}
		fail("impossible d'écouter sur %s : %v", addr, err)
	}

	// ctx est annulé quand on fait Ctrl + C : tout s'arrête proprement.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Une mesure toutes les 2 s, 150 points gardés = les 5 dernières minutes.
	collector := system.NewCollector(2*time.Second, 150)
	go collector.Run(ctx) // "go" lance la boucle en parallèle (une goroutine)

	// Sécurité : connexions toutes les 5 s, antivirus / services / journal toutes les 30 s.
	sec := security.NewCollector(5*time.Second, 30*time.Second)
	go sec.Run(ctx)

	srv := &http.Server{
		Handler: api.NewHandler(collector, api.Config{
			Token:          token,
			AllowedOrigins: origins,
			AllowedHosts:   allowedHosts(addr),
			UI:             webui.Handler(token),
			Launcher:       launcher.Handler(token, version),
			Security:       sec,
			Launch: func(mode string) error {
				return launcher.Open(launcher.Mode(mode), "http://"+addr)
			},
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	url := "http://" + addr
	fmt.Println()
	fmt.Println("  Dash-safety est lancé.")
	fmt.Printf("  Dashboard : %s\n", url)
	fmt.Println("  Laisse cette fenêtre ouverte. Ferme-la (ou Ctrl + C) pour arrêter.")
	fmt.Println()

	if os.Getenv("DASH_NO_BROWSER") != "1" {
		go func() {
			time.Sleep(300 * time.Millisecond)
			startUI(url)
		}()
	}

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fail("%v", err)
	}
}

// defaultTokenFile range le jeton dans le dossier de configuration de l'utilisateur
// (Windows : %AppData%\dash-safety\token), pour qu'il soit le même quel que soit
// l'endroit d'où on lance le .exe.
func defaultTokenFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ".dash-token"
	}
	return filepath.Join(dir, "dash-safety", "token")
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
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

// allowedHosts : noms acceptés dans l'en-tête Host quand on écoute en local.
// Si on écoute sur une autre adresse (serveur), la vérification est désactivée.
func allowedHosts(addr string) []string {
	if !isLoopback(addr) {
		return nil
	}
	return []string{"localhost", "127.0.0.1", "::1"}
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// startUI ouvre la fenêtre de choix « Application / Navigateur ».
// Sans Edge ni Chrome, ou avec DASH_OPEN, on ouvre directement le dashboard.
func startUI(url string) {
	var err error
	switch mode := os.Getenv("DASH_OPEN"); {
	case mode == "app" || mode == "web":
		err = launcher.Open(launcher.Mode(mode), url)
	case launcher.CanOpenApp():
		err = launcher.OpenAppWindow(url+"/launcher", 980, 640)
	default:
		err = launcher.OpenBrowser(url)
	}
	if err != nil {
		fmt.Printf("  Ouvre %s dans ton navigateur.\n", url)
	}
}

// fail affiche l'erreur et attend Entrée : en double-clic, la fenêtre ne se ferme pas avant qu'on ait pu lire.
func fail(format string, args ...any) {
	log.Printf(format, args...)
	if runtime.GOOS == "windows" {
		fmt.Println("Appuie sur Entrée pour fermer.")
		_, _ = fmt.Scanln()
	}
	os.Exit(1)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
