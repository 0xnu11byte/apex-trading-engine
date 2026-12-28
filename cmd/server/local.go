// Command server serves a local, shared paper-trading session.
package main

import (
	"encoding/json"

	"io"
	"log"
	"net/http"
	"os"
	"strconv"

	"sync"
	"time"

	"example.com/apex/internal/paper"
)

// Keep this local-only command out of Vercel's cmd/server/main.go detection.
// Production uses the stateless function in api/session.go.
func handler() http.Handler { return localHandler("8080") }

func localHandler(port string) http.Handler {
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
		if r.Host != "127.0.0.1:"+port && r.Host != "localhost:"+port {
			http.Error(w, "local only", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		log.Fatal("PORT must be between 1 and 65535")
	}
	port = strconv.FormatUint(n, 10)
	srv := http.Server{Addr: "127.0.0.1:" + port, Handler: localHandler(port), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Printf("Apex simulator http://%s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
