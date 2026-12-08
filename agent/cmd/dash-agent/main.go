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
//	DASH_DATA_DIR         dossier de l'historique et des réglages (défaut : celui du jeton)
//	DASH_DISCORD_WEBHOOK  adresse du webhook Discord des alertes (sinon réglée depuis l'interface)
//	DASH_STEAM_PATH       dossier de Steam s'il n'est pas trouvé tout seul
//	DASH_TWITCH_CLIENT_ID, DASH_TWITCH_CLIENT_SECRET  application Twitch (sinon réglée depuis l'interface)
//
// Options en ligne de commande (utilisées par le bouton « Relancer en admin ») :
//
//	-addr, -token-file    remplacent DASH_ADDR et DASH_TOKEN_FILE
//	-restart              attendre que l'ancienne copie libère le port, sans rouvrir de fenêtre
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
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

	"github.com/hoyezkillian/dash-safety/agent/internal/alerts"
	"github.com/hoyezkillian/dash-safety/agent/internal/api"
	"github.com/hoyezkillian/dash-safety/agent/internal/elevate"
	"github.com/hoyezkillian/dash-safety/agent/internal/gaming"
	"github.com/hoyezkillian/dash-safety/agent/internal/history"
	"github.com/hoyezkillian/dash-safety/agent/internal/home"
	"github.com/hoyezkillian/dash-safety/agent/internal/launcher"
	"github.com/hoyezkillian/dash-safety/agent/internal/security"
	"github.com/hoyezkillian/dash-safety/agent/internal/system"
	"github.com/hoyezkillian/dash-safety/agent/internal/twitch"
	"github.com/hoyezkillian/dash-safety/agent/internal/webui"
)

// version est remplie à la compilation par scripts/build.sh (-ldflags "-X main.version=v0.4.0").
var version = "dev"

func main() {
	// flag lit les options passées au programme (ex. dash-agent.exe -restart).
	// Les variables d'environnement servent de valeurs par défaut.
	addrFlag := flag.String("addr", envOr("DASH_ADDR", "127.0.0.1:8484"), "adresse d'écoute")
	tokenFlag := flag.String("token-file", envOr("DASH_TOKEN_FILE", defaultTokenFile()), "fichier du jeton")
	restart := flag.Bool("restart", false, "relance (en admin) : attendre que le port se libère")
	flag.Parse()
	addr, tokenFile := *addrFlag, *tokenFlag
	origins := strings.Split(envOr("DASH_ALLOWED_ORIGINS", "http://localhost:5173"), ",")

	token, err := loadOrCreateToken(tokenFile)
	if err != nil {
		fail("jeton : %v", err)
	}

	// On ouvre le port avant tout : si l'agent tourne déjà, on ouvre juste le navigateur.
	// Lors d'une relance, l'ancienne copie met une fraction de seconde à s'arrêter : on patiente.
	wait := time.Duration(0)
	if *restart {
		wait = 15 * time.Second
	}
	ln, err := listenWithRetry(addr, wait)
	if err != nil {
		if isLoopback(addr) && !*restart {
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

	// Historique (SQLite) et alertes Discord, rangés à côté du jeton.
	dataDir := envOr("DASH_DATA_DIR", filepath.Dir(tokenFile))
	notifier, err := alerts.New(filepath.Join(dataDir, "config.json"), sec.Report().MachineID)
	if err != nil {
		log.Printf("alertes : %v", err)
	}
	var hist api.HistorySource
	var store *history.Store
	if store, err = history.Open(filepath.Join(dataDir, "history.db")); err != nil {
		log.Printf("historique désactivé : %v", err)
		store = nil
	} else {
		defer store.Close()
		hist = store
		go func() {
			time.Sleep(3 * time.Second) // laisser le collecteur faire son premier relevé
			history.Record(ctx, store, sec, 30*time.Second, func(added []security.Event) {
				notifier.Notify(ctx, added)
			})
		}()
	}

	// emit range des événements venus d'autres modules (Home Manager…) dans l'historique,
	// et alerte sur Discord pour ceux qui sont nouveaux. Sans base, pas d'alerte
	// (on ne saurait pas dire ce qui a déjà été envoyé).
	emit := func(evs []security.Event) {
		if store == nil {
			return
		}
		added, err := store.Add(ctx, evs)
		if err != nil {
			log.Printf("historique : %v", err)
			return
		}
		if len(added) > 0 {
			notifier.Notify(ctx, added)
		}
	}

	// Home Manager : processus gourmands, alertes de ressources, sauvegardes.
	homeMod, err := home.New(collector, filepath.Join(dataDir, "backups.json"), emit)
	if err != nil {
		log.Printf("sauvegardes : %v", err)
	}
	go homeMod.Run(ctx)

	// Stream Manager : chaîne Twitch, historique des lives, planning et idées.
	twitchMod, err := twitch.New(filepath.Join(dataDir, "twitch.json"), filepath.Join(dataDir, "twitch.db"))
	if err != nil {
		log.Printf("twitch : %v", err)
	}
	go twitchMod.Run(ctx)

	// Gaming Tracker : bibliothèque Steam, objectifs, builds, recherche de tutos et IA.
	gamingMod, err := gaming.New(filepath.Join(dataDir, "gaming.json"), filepath.Join(dataDir, "gaming.db"))
	if err != nil {
		log.Printf("gaming : %v", err)
	}
	go gamingMod.Run(ctx)

	srv := &http.Server{
		Handler: api.NewHandler(collector, api.Config{
			Token:          token,
			AllowedOrigins: origins,
			AllowedHosts:   allowedHosts(addr),
			UI:             webui.Handler(token),
			Launcher:       launcher.Handler(token, version),
			Security:       sec,
			History:        hist,
			Alerts:         notifier,
			Modules:        []api.Module{homeMod, twitchMod, gamingMod},
			Launch: func(mode string) error {
				return launcher.Open(launcher.Mode(mode), "http://"+addr)
			},
			Elevate: func() error {
				// Avec DASH_TOKEN, la copie admin (lancée par Windows, sans nos variables
				// d'environnement) n'aurait pas le même jeton : on ne propose pas la relance.
				if os.Getenv("DASH_TOKEN") != "" {
					return elevate.ErrUnsupported
				}
				err := elevate.Relaunch([]string{"-restart", "-addr", addr, "-token-file", tokenFile})
				if err == nil {
					fmt.Println("  Relance en administrateur : cette fenêtre va se fermer.")
					go func() {
						time.Sleep(300 * time.Millisecond) // le temps d'envoyer la réponse à la page
						stop()
					}()
				}
				return err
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

	// Lors d'une relance, la page déjà ouverte se reconnecte : pas de nouvelle fenêtre.
	if os.Getenv("DASH_NO_BROWSER") != "1" && !*restart {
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

// listenWithRetry ouvre le port, en réessayant pendant `wait` s'il est encore pris.
func listenWithRetry(addr string, wait time.Duration) (net.Listener, error) {
	deadline := time.Now().Add(wait)
	for {
		ln, err := net.Listen("tcp", addr)
		if err == nil || time.Now().After(deadline) {
			return ln, err
		}
		time.Sleep(200 * time.Millisecond)
	}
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
