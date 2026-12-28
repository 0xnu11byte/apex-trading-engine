package engine

import (
	"math"
	"testing"
)

func TestLimits(t *testing.T) {
	l := Limits{100, 150}
	for _, tc := range []struct {
		price, qty, used int64
		want             error
	}{
		{10, 10, 50, nil}, {10, 10, 51, ErrLimit}, {101, 1, 0, ErrLimit}, {math.MaxInt64, 2, 0, ErrLimit}, {1, 0, 0, ErrInvalid},
	} {
		if got := l.check(Order{"x", Buy, tc.price, tc.qty}, tc.used); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}
