//go:build windows

package gaming

import "golang.org/x/sys/windows/registry"

// steamPathFromSystem lit le dossier de Steam dans le registre (HKCU\Software\Valve\Steam).
func steamPathFromSystem() []string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	if p, _, err := k.GetStringValue("SteamPath"); err == nil && p != "" {
		return []string{p}
	}
	return nil
}
