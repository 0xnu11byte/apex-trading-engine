package engine

type Level struct{ Price, Qty int64 }
type Depth struct{ Bids, Asks []Level }

// Depth returns detached levels with the best quotes first.
func (e *Engine) Depth() Depth {
	return Depth{aggregate(e.book.bids), aggregate(e.book.asks)}
}
func aggregate(entries []*entry) []Level {
	levels := []Level{}
	for _, x := range entries {
		n := len(levels)
		if n == 0 || levels[n-1].Price != x.Price {
			levels = append(levels, Level{x.Price, x.remaining})
		} else {
			levels[n-1].Qty += x.remaining
		}
	}
	return levels
}
