package engine

import "testing"

func TestMarket(t *testing.T) {
	e := New(Limits{100, 200})
	place(t, e, Order{"a", Buy, 5, 1})
	place(t, e, Order{"b", Buy, 4, 1})
	f, err := e.Place(Order{"m", Sell, 0, 3}, Market)
	s, _ := e.Lookup("m")
	if err != nil || len(f) != 2 || s.Cancelled != 1 || e.Reserved() != 0 || len(e.book.asks) != 0 {
		t.Fatal(f, err, s, e.Reserved())
	}
}
