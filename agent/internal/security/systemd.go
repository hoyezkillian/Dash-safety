package security

import "strings"

// Outils Linux de la carte « Pare-feu ». nftables et firewalld sont des alternatives à ufw :
// si l'un d'eux est actif, les autres ne sont pas un problème.
var linuxFirewalls = []string{"ufw", "firewalld", "nftables"}

// unitState est l'état d'une unité systemd, lu par `systemctl show -p Id,LoadState,ActiveState`.
type unitState struct {
	Loaded bool   // false = service non installé (LoadState=not-found)
	Active string // active, inactive, failed…
}

// parseSystemctlShow lit la sortie de `systemctl show u1 u2 … -p Id,LoadState,ActiveState` :
// un bloc « clé=valeur » par unité, séparés par une ligne vide.
func parseSystemctlShow(out string) map[string]unitState {
	units := map[string]unitState{}
	for _, block := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n\n") {
		var id string
		var st unitState
		for _, line := range strings.Split(block, "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok {
				continue
			}
			switch k {
			case "Id":
				id = strings.TrimSuffix(v, ".service")
			case "LoadState":
				st.Loaded = v == "loaded"
			case "ActiveState":
				st.Active = v
			}
		}
		if id != "" {
			units[id] = st
		}
	}
	return units
}

// firewallsFromUnits garde les pare-feu installés. Si l'un est actif, on n'affiche que
// les actifs : un nftables arrêté à côté d'un ufw actif est normal (ufw s'en sert en interne).
// Si aucun n'est actif, on les montre tous, désactivés, pour lever l'alerte.
func firewallsFromUnits(units map[string]unitState) []Firewall {
	var all, active []Firewall
	for _, name := range linuxFirewalls {
		u, ok := units[name]
		if !ok || !u.Loaded {
			continue
		}
		fw := Firewall{Profile: name, Enabled: u.Active == "active"}
		all = append(all, fw)
		if fw.Enabled {
			active = append(active, fw)
		}
	}
	if len(active) > 0 {
		return active
	}
	if all == nil {
		return []Firewall{}
	}
	return all
}
