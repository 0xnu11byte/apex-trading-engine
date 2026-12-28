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
