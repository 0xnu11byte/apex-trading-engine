// Command server serves a local, shared paper-trading session.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"example.com/apex/internal/engine"
)

type command struct {
	Action, Target string
	Order          engine.Order
	Policy         engine.Policy
}

type session struct {
	book   *engine.Engine
	ids    []string
	fills  []engine.Fill
	halted bool
}

var limits = engine.Limits{MaxOrder: 250000, MaxOpen: 5000000}

func seeded() *session {
	s := &session{book: engine.New(limits)}
	add := func(id string, side engine.Side, price, qty int64) {
		f, err := s.book.Submit(engine.Order{ID: "sim-" + id, Side: side, Price: price, Qty: qty})
		if err != nil {
			panic(err)
		}
		s.fills = append(s.fills, f...)
	}
	for i, p := range []int64{10016, 10010, 10018, 10025, 10020, 10022} {
		q := int64(1 + i%3)
		add(fmt.Sprintf("maker%d", i), engine.Sell, p, q)
		add(fmt.Sprintf("taker%d", i), engine.Buy, p, q)
	}
	for i, q := range []int64{4, 8, 3, 12, 5, 9, 7, 15} {
		add(fmt.Sprintf("bid%d", i), engine.Buy, 10020-int64(i)*5, q)
		add(fmt.Sprintf("ask%d", i), engine.Sell, 10025+int64(i)*5, 16-q)
	}
	return s
}

func (s *session) apply(c command) error {
	switch c.Action {
	case "reset":
		*s = *seeded()
		return nil
	case "halt":
		s.halted = true
		for _, id := range s.ids {
			if st, _ := s.book.Lookup(id); st.Remaining > 0 {
				if err := s.book.Cancel(id); err != nil {
					return err
				}
			}
		}
		return nil
	case "resume":
		s.halted = false
		return nil
	case "cancel", "replace":
		if !strings.HasPrefix(c.Target, "usr-") {
			return engine.ErrClosed
		}
		if c.Action == "cancel" {
			return s.book.Cancel(c.Target)
		}
	case "submit":
	default:
		return errors.New("unknown command")
	}
	if s.halted {
		return errors.New("trading halted")
	}
	o := c.Order
	if !strings.HasPrefix(o.ID, "usr-") || len(o.ID) > 64 || o.Price > 250000 || o.Qty > 250000 {
		return engine.ErrInvalid
	}
	_, exists := s.book.Lookup(o.ID)
	if !exists && len(s.ids) >= 2000 {
		return errors.New("session full, reset to continue")
	}
	var f []engine.Fill
	var err error
	if c.Action == "replace" {
		if c.Policy != engine.GTC {
			return engine.ErrInvalid
		}
		f, err = s.book.Replace(c.Target, o)
	} else {
		f, err = s.book.Place(o, c.Policy)
	}
	if err != nil {
		return err
	}
	if !exists {
		s.ids = append(s.ids, o.ID)
	}
	s.fills = append(s.fills, f...)
	return nil
}

type snapshot struct {
	Depth                               engine.Depth
	Orders                              []engine.Status
	Trades                              []engine.Fill
	Limits                              engine.Limits
	Reserved, Position, Cash, PnL, Last int64
	Halted                              bool
}

func (s *session) view() snapshot {
	v := snapshot{Depth: s.book.Depth(), Orders: []engine.Status{}, Limits: limits, Reserved: s.book.Reserved(), Halted: s.halted}
	for i := len(s.ids) - 1; i >= 0; i-- {
		st, _ := s.book.Lookup(s.ids[i])
		v.Orders = append(v.Orders, st)
	}
	for i := len(s.fills) - 1; i >= 0; i-- {
		f := s.fills[i]
		if len(v.Trades) < 60 {
			v.Trades = append(v.Trades, f)
		}
		for _, id := range []string{f.Maker, f.Taker} {
			if !strings.HasPrefix(id, "usr-") {
				continue
			}
			st, _ := s.book.Lookup(id)
			q := f.Qty
			if st.Side == engine.Sell {
				q = -q
			}
			v.Position += q
			v.Cash -= q * f.Price
		}
	}
	v.Last = v.Trades[0].Price
	v.PnL = v.Cash + v.Position*v.Last
	return v
}

func handler() http.Handler {
	var mu sync.Mutex
	s := seeded()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/session", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var c command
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
			if err := s.apply(c); err != nil {
				mu.Unlock()
				http.Error(w, err.Error(), 422)
				return
			}
		}
		v := s.view()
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
