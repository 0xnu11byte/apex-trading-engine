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
func TestIOC(t *testing.T) {
	e := New(Limits{100, 200})
	place(t, e, Order{"a", Sell, 5, 1})
	place(t, e, Order{"b", Sell, 6, 1})
	f, err := e.Place(Order{"m", Buy, 5, 3}, IOC)
	s, _ := e.Lookup("m")
	if err != nil || len(f) != 1 || s.Cancelled != 2 || e.Reserved() != 6 {
		t.Fatal(f, err, s)
	}
}
func TestFOK(t *testing.T) {
	e := New(Limits{100, 200})
	place(t, e, Order{"a", Sell, 5, 1})
	place(t, e, Order{"b", Sell, 6, 1})
	if _, err := e.Place(Order{"m", Buy, 5, 2}, FOK); err != ErrLiquidity || e.Reserved() != 11 {
		t.Fatal(err)
	}
	if f, err := e.Place(Order{"m", Buy, 6, 2}, FOK); err != nil || len(f) != 2 || e.Reserved() != 0 {
		t.Fatal(f, err)
	}
}
