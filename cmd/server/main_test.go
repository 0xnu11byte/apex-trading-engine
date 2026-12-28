package main

import (
	"example.com/apex/internal/paper"

	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestSession(t *testing.T) {
	h := handler()
	post := func(body string, code int) paper.Snapshot {
		t.Helper()
		r := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/session", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatal(w.Code, w.Body.String())
		}
		var v paper.Snapshot
		if code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
		}
		return v
	}
	post("{}", 422)
	post("{", 400)
	buy := `{"Action":"submit","Order":{"ID":"usr-b","Side":"BUY","Price":10025,"Qty":2},"Policy":"GTC"}`
	post(buy, 200)
	if v := post(buy, 200); v.Position != 2 || v.Cash != -20050 || len(v.Orders) != 1 {
		t.Fatal(v)
	}
	post(`{"Action":"submit","Order":{"ID":"usr-s","Side":"SELL","Price":10040,"Qty":1},"Policy":"GTC"}`, 200)
	if v := post(`{"Action":"halt"}`, 200); !v.Halted || v.Orders[0].Remaining != 0 {
		t.Fatal(v)
	}
	post(buy, 422)
	post(`{"Action":"resume"}`, 200)
	if v := post(`{"Action":"reset"}`, 200); len(v.Orders) != 0 || v.Position != 0 {
		t.Fatal(v)
	}
}
func TestConcurrent(t *testing.T) {
	h := handler()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("POST", "http://localhost:8080/api/session", strings.NewReader(`{"Action":"reset"}`))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 200 {
				t.Error(w.Code)
			}
		}()
	}
	wg.Wait()
}

func TestLocalPort(t *testing.T) {
	h := localHandler("45061")
	for host, want := range map[string]int{"127.0.0.1:45061": 200, "localhost:45061": 200, "localhost:8080": 403, "example.org:45061": 403} {
		r := httptest.NewRequest("GET", "http://"+host+"/api/session", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", host, w.Code, want)
		}
	}
}
