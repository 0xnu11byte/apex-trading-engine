// Package handler exposes a stateless, browser-owned demonstration.
package handler

import (
	"encoding/json"
	"example.com/apex/internal/paper"
	"io"
	"net/http"
)

// Handler replays a bounded history from the caller. No account is persisted.
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var history []paper.Command
	switch r.Method {
	case "POST":
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		d.DisallowUnknownFields()
		if d.Decode(&history) != nil || history == nil || d.Decode(&struct{}{}) != io.EOF {
			http.Error(w, "expected a JSON command array", 400)
			return
		}
		if len(history) > 250 {
			http.Error(w, "demo limit reached, reset to continue", 422)
			return
		}
	case "GET":
	default:
		http.Error(w, "method not allowed", 405)
		return
	}
	s := paper.New()
	for _, c := range history {
		if err := s.Apply(c); err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.View())
}
