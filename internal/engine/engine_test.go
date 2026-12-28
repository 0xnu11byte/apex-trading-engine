package engine

import "testing"

func TestOrderLifecycle(t *testing.T) {
	e := New(Limits{100, 100})
	ask := Order{"s", Sell, 10, 6}
	buy := Order{"b", Buy, 11, 4}
	if _, err := e.Submit(ask); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Submit(buy); err != ErrLimit || e.Reserved() != 60 {
		t.Fatal("failed risk check changed state")
	}
	buy.Qty = 3
	fills, err := e.Submit(buy)
	if err != nil || len(fills) != 1 || fills[0] != (Fill{"s", "b", 10, 3}) || e.Reserved() != 30 {
		t.Fatal(fills, err, e.Reserved())
	}
	if err := e.Cancel("b"); err != ErrClosed {
		t.Fatal("cancelled filled buy")
	}
	if err := e.Cancel("s"); err != nil || e.Reserved() != 0 {
		t.Fatal(err, e.Reserved())
	}
	for _, o := range []Order{ask, buy} {
		if f, err := e.Submit(o); err != nil || len(f) != 0 || e.Reserved() != 0 {
			t.Fatal("duplicate changed state")
		}
	}
	ask.Price++
	if _, err := e.Submit(ask); err != ErrConflict {
		t.Fatal(err)
	}
	if e.Cancel("s") != ErrClosed {
		t.Fatal("double cancel")
	}
}

func TestCancelRemovesLiquidity(t *testing.T) {
	e := New(Limits{100, 200})
	if _, err := e.Submit(Order{"b", Buy, 12, 5}); err != nil {
		t.Fatal(err)
	}
	if err := e.Cancel("b"); err != nil {
		t.Fatal(err)
	}
	if f, err := e.Submit(Order{"s", Sell, 10, 5}); err != nil || len(f) > 0 || e.Reserved() != 50 {
		t.Fatal(f, err)
	}
}
