// Command server serves a local, shared paper-trading session.
package main

import (
	"encoding/json"

	"io"
	"log"
	"net/http"

	"sync"
	"time"

	"example.com/apex/internal/paper"
)

func handler() http.Handler {
	var mu sync.Mutex
	s := paper.New()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/session", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var c paper.Command
		switch r.Method {
		case "POST":
			if r.Header.Get("Content-Type") != "application/json" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host) {
				http.Error(w, "expected same-origin JSON", 403)
				return
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			d.DisallowUnknownFields()
			if d.Decode(&c) != nil || d.Decode(&struct{}{}) != io.EOF {
				http.Error(w, "invalid JSON", 400)
				return
			}
		case "GET":
		default:
			http.Error(w, "method not allowed", 405)
			return
		}
		mu.Lock()
		if r.Method == "POST" {
			if err := s.Apply(c); err != nil {
				mu.Unlock()
				http.Error(w, err.Error(), 422)
				return
			}
		}
		v := s.View()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	})
	mux.Handle("/", http.FileServer(http.Dir("web/dist")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:8080" && r.Host != "localhost:8080" {
			http.Error(w, "local only", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	srv := http.Server{Addr: "127.0.0.1:8080", Handler: handler(), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Print("Apex simulator http://127.0.0.1:8080")
	log.Fatal(srv.ListenAndServe())
}
