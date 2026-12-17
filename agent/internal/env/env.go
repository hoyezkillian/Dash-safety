// Package env lit les variables d'environnement de Hune (HUNE_ADDR, HUNE_TOKEN…).
//
// Avant le renommage en Hune, elles s'appelaient DASH_… : on lit encore l'ancien
// nom en secours, pour qu'un serveur déjà installé continue de marcher sans retouche.
package env

import (
	"os"
	"strings"
)

// Get renvoie la valeur de name (ex. "HUNE_ADDR"), sinon celle de l'ancien nom
// (DASH_ADDR), sinon "".
func Get(name string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	if rest, ok := strings.CutPrefix(name, "HUNE_"); ok {
		return os.Getenv("DASH_" + rest)
	}
	return ""
}
