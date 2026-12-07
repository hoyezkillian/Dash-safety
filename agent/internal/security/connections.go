package security

import (
	"context"
	"fmt"
	"net"
	"sort"

	psnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// maxConns limite la liste envoyée à l'interface (un navigateur peut ouvrir des centaines de connexions).
const maxConns = 300

// readConnections liste les ports TCP en écoute et les connexions établies,
// avec le nom du programme responsable. Ne demande pas de droits administrateur.
func readConnections(ctx context.Context) ([]Listener, []Conn, error) {
	all, err := psnet.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, nil, err
	}
	names := processNames() // table complète si le système sait la fournir (Windows)
	if names == nil {
		names = map[int32]string{}
	}
	nameOf := func(pid int32) string {
		if n, ok := names[pid]; ok {
			return n
		}
		n := ""
		if pid == 4 {
			n = "System" // le noyau Windows (partage de fichiers, etc.)
		} else if pid > 0 {
			if p, err := process.NewProcessWithContext(ctx, pid); err == nil {
				n, _ = p.NameWithContext(ctx)
			}
		}
		if n == "" && pid > 0 {
			n = fmt.Sprintf("pid %d", pid)
		} else if n == "" {
			n = "inconnu" // processus non identifiable (connexion en cours de fermeture, droits…)
		}
		names[pid] = n
		return n
	}

	listening := []Listener{}
	seen := map[string]int{} // même port ouvert en IPv4 et IPv6 = une seule ligne
	conns := []Conn{}
	for _, c := range all {
		switch c.Status {
		case "LISTEN":
			key := fmt.Sprintf("%d/%d", c.Laddr.Port, c.Pid)
			exposed := !isLoopback(c.Laddr.IP)
			if i, ok := seen[key]; ok {
				listening[i].Exposed = listening[i].Exposed || exposed
				continue
			}
			seen[key] = len(listening)
			listening = append(listening, Listener{Port: c.Laddr.Port, Address: c.Laddr.IP, Process: nameOf(c.Pid), PID: c.Pid, Exposed: exposed})
		case "ESTABLISHED":
			if isLoopback(c.Raddr.IP) {
				continue // dialogue entre deux programmes du même PC : pas du trafic réseau
			}
			conns = append(conns, Conn{
				Process: nameOf(c.Pid), PID: c.Pid, LocalPort: c.Laddr.Port,
				RemoteIP: c.Raddr.IP, RemotePort: c.Raddr.Port, Scope: Scope(c.Raddr.IP),
			})
		}
	}
	sort.Slice(listening, func(i, j int) bool {
		if listening[i].Exposed != listening[j].Exposed {
			return listening[i].Exposed // les ports exposés d'abord
		}
		return listening[i].Port < listening[j].Port
	})
	sort.Slice(conns, func(i, j int) bool {
		if conns[i].Process != conns[j].Process {
			return conns[i].Process < conns[j].Process
		}
		return conns[i].RemoteIP < conns[j].RemoteIP
	})
	if len(conns) > maxConns {
		conns = conns[:maxConns]
	}
	return listening, conns, nil
}

func isLoopback(ip string) bool {
	p := net.ParseIP(ip)
	return p != nil && p.IsLoopback()
}

// Scope dit si une adresse est sur le réseau local (box, autres appareils) ou sur Internet.
func Scope(ip string) string {
	p := net.ParseIP(ip)
	if p != nil && (p.IsPrivate() || p.IsLinkLocalUnicast() || p.IsLoopback()) {
		return "lan"
	}
	return "internet"
}
