// Package httpx regroupe de petites aides HTTP partagées par les modules
// (réponse JSON, lecture d'un corps JSON limité, message d'erreur).
package httpx

import (
	"encoding/json"
	"log"
	"net/http"
)

// JSON écrit v en JSON avec le bon en-tête.
func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode json: %v", err)
	}
}

// Error renvoie {"error": msg} avec le code HTTP donné.
func Error(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// Decode lit un corps JSON d'au plus maxBytes octets (protège contre les envois énormes).
func Decode(w http.ResponseWriter, r *http.Request, maxBytes int64, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(v); err != nil {
		Error(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}
