// Package alerts envoie les nouveaux événements de sécurité sur Discord.
//
// Un « webhook » Discord est une adresse secrète qui permet de poster dans un salon
// sans bot ni compte : Paramètres du salon › Intégrations › Webhooks › Nouveau webhook.
// Cette adresse vaut un mot de passe : elle est rangée dans un fichier lisible par toi
// seul (config.json, à côté du jeton) ou dans la variable HUNE_DISCORD_WEBHOOK, jamais
// dans le code, et l'API ne la renvoie jamais en entier.
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hoyezkillian/hune/agent/internal/env"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hoyezkillian/hune/agent/internal/security"
)

// MaxAge : on n'alerte que pour des événements récents. Au premier lancement,
// l'agent découvre 24 h de journal : inutile de t'envoyer tout ça d'un coup.
const MaxAge = 15 * time.Minute

// Settings : ce que l'interface peut lire et modifier.
type Settings struct {
	DiscordWebhook string `json:"discordWebhook,omitempty"`
	MinSeverity    string `json:"minSeverity"` // "critical" ou "warning"
}

// Public : réglages renvoyés à l'interface, sans le secret.
type Public struct {
	DiscordConfigured bool       `json:"discordConfigured"`
	DiscordHint       string     `json:"discordHint"` // fin de l'adresse, pour reconnaître le salon
	FromEnv           bool       `json:"fromEnv"`     // réglé par HUNE_DISCORD_WEBHOOK : non modifiable depuis l'interface
	MinSeverity       string     `json:"minSeverity"`
	LastError         string     `json:"lastError"` // dernier échec d'envoi, "" si tout va bien
	LastSent          *time.Time `json:"lastSent"`  // dernier envoi réussi
}

type Notifier struct {
	path    string
	envHook string
	client  *http.Client
	machine string

	mu       sync.Mutex
	s        Settings
	lastErr  string
	lastSent *time.Time
}

// New charge les réglages depuis `path` (config.json). Fichier absent = alertes coupées.
func New(path, machine string) (*Notifier, error) {
	n := &Notifier{
		path: path, machine: machine,
		envHook: strings.TrimSpace(env.Get("HUNE_DISCORD_WEBHOOK")),
		client:  &http.Client{Timeout: 10 * time.Second},
		s:       Settings{MinSeverity: "critical"},
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return n, nil
	}
	if err != nil {
		return n, err
	}
	if err := json.Unmarshal(b, &n.s); err != nil {
		return n, fmt.Errorf("%s : %w", path, err)
	}
	if n.s.MinSeverity != "warning" {
		n.s.MinSeverity = "critical"
	}
	return n, nil
}

func (n *Notifier) webhook() string {
	if n.envHook != "" {
		return n.envHook
	}
	return n.s.DiscordWebhook
}

// Public renvoie les réglages sans le secret.
func (n *Notifier) Public() Public {
	n.mu.Lock()
	defer n.mu.Unlock()
	hook := n.webhook()
	p := Public{DiscordConfigured: hook != "", FromEnv: n.envHook != "", MinSeverity: n.s.MinSeverity, LastError: n.lastErr, LastSent: n.lastSent}
	if hook != "" {
		p.DiscordHint = "…" + hook[max(0, len(hook)-4):]
	}
	return p
}

// ValidWebhook n'accepte que les adresses de webhook Discord (pas n'importe quel site).
func ValidWebhook(u string) bool {
	for _, prefix := range []string{"https://discord.com/api/webhooks/", "https://discordapp.com/api/webhooks/", "https://ptb.discord.com/api/webhooks/", "https://canary.discord.com/api/webhooks/"} {
		if strings.HasPrefix(u, prefix) && len(u) > len(prefix)+10 && !strings.ContainsAny(u, " \n\r\t") {
			return true
		}
	}
	return false
}

// Update modifie les réglages. webhook : nil = inchangé, "" = supprimer.
func (n *Notifier) Update(webhook *string, minSeverity string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	s := n.s
	if webhook != nil {
		w := strings.TrimSpace(*webhook)
		if w != "" && !ValidWebhook(w) {
			return ErrInvalidWebhook
		}
		s.DiscordWebhook = w
	}
	switch minSeverity {
	case "critical", "warning":
		s.MinSeverity = minSeverity
	case "":
	default:
		return errors.New("minSeverity must be critical or warning")
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	if err := os.MkdirAll(filepath.Dir(n.path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(n.path, b, 0o600); err != nil {
		return err
	}
	n.s = s
	n.lastErr = ""
	return nil
}

var (
	ErrInvalidWebhook = errors.New("not a Discord webhook URL")
	ErrNotConfigured  = errors.New("no Discord webhook configured")
)

// Notify envoie sur Discord les événements récents et assez graves. Ne bloque pas longtemps (10 s max).
func (n *Notifier) Notify(ctx context.Context, events []security.Event) {
	n.mu.Lock()
	hook, min := n.webhook(), n.s.MinSeverity
	n.mu.Unlock()
	if hook == "" {
		return
	}
	picked := Pick(events, min, time.Now())
	if len(picked) == 0 {
		return
	}
	n.record(n.send(ctx, hook, buildMessage(n.machine, picked)))
}

// Test envoie un message d'essai pour vérifier le webhook.
func (n *Notifier) Test(ctx context.Context) error {
	n.mu.Lock()
	hook := n.webhook()
	n.mu.Unlock()
	if hook == "" {
		return ErrNotConfigured
	}
	err := n.send(ctx, hook, message{
		Username: "Hune",
		Content:  fmt.Sprintf("✅ Test réussi : les alertes de **%s** arriveront dans ce salon.", n.machine),
	})
	n.record(err)
	return err
}

func (n *Notifier) record(err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if err != nil {
		n.lastErr = err.Error()
		return
	}
	now := time.Now().UTC()
	n.lastErr, n.lastSent = "", &now
}

// Pick garde les événements assez graves et récents, les plus graves d'abord, 10 au plus.
func Pick(events []security.Event, minSeverity string, now time.Time) []security.Event {
	var out []security.Event
	for _, e := range events {
		if now.Sub(e.Time) > MaxAge {
			continue
		}
		if e.Severity == "critical" || (minSeverity == "warning" && e.Severity == "warning") {
			out = append(out, e)
		}
	}
	// les critiques d'abord, sans changer l'ordre des autres
	crit := 0
	for i := range out {
		if out[i].Severity == "critical" {
			out[crit], out[i] = out[i], out[crit]
			crit++
		}
	}
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

// Format d'un message Discord (https://discord.com/developers/docs/resources/webhook).
type message struct {
	Username string  `json:"username,omitempty"`
	Content  string  `json:"content,omitempty"`
	Embeds   []embed `json:"embeds,omitempty"`
}

type embed struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Color       int    `json:"color"`
	Timestamp   string `json:"timestamp"`
}

func buildMessage(machine string, events []security.Event) message {
	m := message{Username: "Hune"}
	for _, e := range events {
		color, icon := 0xd29922, "⚠️"
		if e.Severity == "critical" {
			color, icon = 0xe5735f, "🚨"
		}
		var details []string
		if e.User != "" {
			details = append(details, "compte `"+e.User+"`")
		}
		if e.SourceIP != "" {
			details = append(details, "depuis `"+e.SourceIP+"`")
		}
		desc := e.Message
		if len(details) > 0 {
			desc += "\n" + strings.Join(details, " · ")
		}
		m.Embeds = append(m.Embeds, embed{
			Title: icon + " " + machine, Description: desc, Color: color, Timestamp: e.Time.UTC().Format(time.RFC3339),
		})
	}
	return m
}

func (n *Notifier) send(ctx context.Context, hook string, m message) error {
	body, _ := json.Marshal(m)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := n.client.Do(req)
	if err != nil {
		// l'erreur contient l'adresse du webhook : on ne la recopie pas
		return errors.New("Discord injoignable (connexion Internet ?)")
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("Discord a répondu %d", res.StatusCode)
	}
	return nil
}

// Post envoie un message simple (titre + texte) à un webhook Discord.
// Sert aux autres modules (brief du matin, message « en live »).
func Post(ctx context.Context, hook, title, description string, color int) error {
	if !ValidWebhook(hook) {
		return errors.New("webhook Discord invalide")
	}
	if r := []rune(description); len(r) > 4000 { // limite de Discord : 4096 caractères
		description = string(r[:4000]) + "…"
	}
	n := &Notifier{client: &http.Client{Timeout: 10 * time.Second}}
	return n.send(ctx, hook, message{Username: "Hune", Embeds: []embed{{
		Title: title, Description: description, Color: color, Timestamp: time.Now().UTC().Format(time.RFC3339),
	}}})
}

// PostText envoie un message texte simple (les liens Twitch y affichent leur aperçu).
func PostText(ctx context.Context, hook, text string) error {
	if !ValidWebhook(hook) {
		return errors.New("webhook Discord invalide")
	}
	if r := []rune(text); len(r) > 1900 { // limite de Discord : 2000 caractères
		text = string(r[:1900]) + "…"
	}
	n := &Notifier{client: &http.Client{Timeout: 10 * time.Second}}
	return n.send(ctx, hook, message{Username: "Hune", Content: text})
}
