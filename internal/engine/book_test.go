package engine

import (
	"slices"
	"testing"
)

func TestPriceTime(t *testing.T) {
	var b book
	add := func(id string, s Side, p, q int64) []Fill {
		return b.match(&entry{Order: Order{id, s, p, q}, remaining: q})
	}
	add("a", Sell, 101, 3)
	add("b", Sell, 100, 2)
	add("c", Sell, 100, 1)
	if got := add("d", Buy, 99, 1); len(got) != 0 {
		t.Fatal(got)
	}
	want := []Fill{{"b", "e", 100, 2}, {"c", "e", 100, 1}, {"a", "e", 101, 1}}
	if got := add("e", Buy, 102, 4); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	if len(b.asks) != 1 || b.asks[0].remaining != 2 {
		t.Fatal("incorrect residual")
	}
	add("f", Buy, 100, 2)
	if got := add("g", Sell, 99, 3); !slices.Equal(got, []Fill{{"f", "g", 100, 2}, {"d", "g", 99, 1}}) {
		t.Fatal(got)
	}
}
