// Package tray affiche l'icône de Dash-safety près de l'horloge Windows (zone de
// notification), avec un menu « Ouvrir » / « Quitter ». Elle remplace la fenêtre noire
// de la console : le .exe tourne en arrière-plan, et on le retrouve là.
//
// Hors Windows, Run ne fait qu'attendre la fin du programme.
package tray

// Options : ce qu'affiche l'icône et ce que font ses commandes.
type Options struct {
	Tooltip string // texte au survol, ex. « Dash-safety v0.8.5 »
	Notice  string // bulle affichée une fois au démarrage (vide = aucune)
	OnOpen  func() // clic sur l'icône ou « Ouvrir Dash-safety »
	OnQuit  func() // « Quitter »
}
