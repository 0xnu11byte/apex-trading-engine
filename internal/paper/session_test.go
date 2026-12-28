package paper

import (
	"example.com/apex/internal/engine"
	"testing"
)

func TestReplayIsolation(t *testing.T) {
	c := Command{Action: "submit", Order: engine.Order{ID: "usr-x", Side: engine.Buy, Qty: 2}, Policy: engine.Market}
	for i := 0; i < 2; i++ {
		s := New()
		if err := s.Apply(c); err != nil {
			t.Fatal(err)
		}
		if v := s.View(); v.Position != 2 || v.Cash != -20050 || len(v.Orders) != 1 {
			t.Fatal(v)
		}
		if New().View().Position != 0 {
			t.Fatal("shared position")
		}
	}
}
