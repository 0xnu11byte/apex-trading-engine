package engine

import "testing"

func TestValidate(t *testing.T) {
	for _, o := range []Order{{"", Buy, 1, 1}, {"a", "BID", 1, 1}, {"a", Sell, 0, 1}, {"a", Buy, 1, -1}} {
		if o.validate() != ErrInvalid {
			t.Errorf("accepted %+v", o)
		}
	}
	for _, s := range []Side{Buy, Sell} {
		if err := (Order{"a", s, 1, 1}).validate(); err != nil {
			t.Fatal(err)
		}
	}
}
