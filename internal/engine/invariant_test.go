package engine

import (
	"math/rand"
	"strconv"
	"testing"
)

func TestInvariants(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	e := New(Limits{2000, 10000})
	for i := 0; i < 500; i++ {
		o := Order{strconv.Itoa(i), []Side{Buy, Sell}[r.Intn(2)], int64(95 + r.Intn(11)), int64(1 + r.Intn(12))}
		p := []Policy{GTC, IOC, FOK, Market}[r.Intn(4)]
		if p == Market {
			o.Price = 0
		}
		_, err := e.Place(o, p)
		if err != nil && err != ErrLiquidity && err != ErrLimit {
			t.Fatal(err)
		}
		if i%5 == 0 {
			e.Cancel(strconv.Itoa(r.Intn(i + 1)))
		}
		d := e.Depth()
		if len(d.Bids) > 0 && len(d.Asks) > 0 && d.Bids[0].Price >= d.Asks[0].Price {
			t.Fatal("crossed book", i)
		}
		var total, net int64
		for id := range e.orders {
			s, _ := e.Lookup(id)
			if s.Executed < 0 || s.Remaining < 0 || s.Cancelled < 0 || (s.Policy != GTC && s.Remaining != 0) {
				t.Fatal(i, s)
			}
			total += s.Price * s.Remaining
			if s.Side == Buy {
				net += s.Executed
			} else {
				net -= s.Executed
			}
		}
		if net != 0 || total != e.Reserved() {
			t.Fatal(i, total, net, e.Reserved())
		}
	}
}
func BenchmarkCross(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e := New(Limits{100, 200})
		e.Submit(Order{"a", Buy, 100, 1})
		e.Submit(Order{"b", Sell, 100, 1})
	}
}
