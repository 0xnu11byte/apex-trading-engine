package engine

import "testing"

func place(t *testing.T, e *Engine, o Order) {
	t.Helper()
	if _, err := e.Submit(o); err != nil {
		t.Fatal(err)
	}
}
func TestStatus(t *testing.T) {
	e := New(Limits{100, 200})
	place(t, e, Order{"a", Buy, 5, 4})
	place(t, e, Order{"b", Sell, 5, 1})
	if s, _ := e.Lookup("a"); s.State != Partial {
		t.Fatal(s)
	}
	if err := e.Cancel("a"); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.Lookup("a"); s.State != Cancelled || s.Executed != 1 || s.Cancelled != 3 {
		t.Fatal(s)
	}
}
func TestReplace(t *testing.T) {
	e := New(Limits{100, 100})
	place(t, e, Order{"a", Buy, 5, 10})
	place(t, e, Order{"b", Buy, 5, 5})
	if _, err := e.Replace("a", Order{"c", Buy, 5, 16}); err != ErrLimit || e.Reserved() != 75 {
		t.Fatal(err)
	}
	if _, err := e.Replace("a", Order{"c", Buy, 5, 14}); err != nil {
		t.Fatal(err)
	}
	f, err := e.Submit(Order{"s", Sell, 5, 1})
	if err != nil || len(f) != 1 || f[0].Maker != "b" {
		t.Fatal(f, err)
	}
}
