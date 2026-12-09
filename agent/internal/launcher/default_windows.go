//go:build windows

package launcher

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

// defaultChromium lit le navigateur par défaut de Windows (choix de l'utilisateur pour
// les liens https) et renvoie son .exe s'il est basé sur Chromium, "" sinon (Firefox…).
func defaultChromium() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	progID, _, err := k.GetStringValue("ProgId")
	k.Close()
	if err != nil || progID == "" {
		return ""
	}
	c, err := registry.OpenKey(registry.CLASSES_ROOT, progID+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer c.Close()
	cmd, _, err := c.GetStringValue("")
	if err != nil {
		return ""
	}
	exe := commandExe(cmd)
	if _, err := os.Stat(exe); exe == "" || err != nil {
		return ""
	}
	return exe
}
