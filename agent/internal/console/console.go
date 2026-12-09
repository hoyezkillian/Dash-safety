// Package console gère la fenêtre noire sous Windows. Le .exe est compilé sans console
// (-H windowsgui) : rien ne s'ouvre au double-clic. Lancé depuis un terminal (PowerShell,
// cmd), il réutilise ce terminal pour afficher ses messages ; les erreurs graves
// s'affichent sinon dans une boîte de dialogue.
package console
