package engine

import "slices"

type Fill struct {
	Maker, Taker string
	Price, Qty   int64
}

type entry struct {
	Order
	remaining int64
	cancelled int64
	policy    Policy
}

type book struct {
	bids, asks []*entry
}

// better is strict so a new order joins the tail of its price level.
func better(side Side, a, b int64) bool {
	if side == Buy {
		return a > b
	}
	return a < b
}

func (b *book) match(in *entry) []Fill {
	own, opp := &b.bids, &b.asks
	if in.Side == Sell {
		own, opp = opp, own
	}
	var fills []Fill
	for in.remaining > 0 && len(*opp) > 0 {
		maker := (*opp)[0]
		if better(in.Side, maker.Price, in.Price) {
			break
		}
		qty := min(in.remaining, maker.remaining)
		fills = append(fills, Fill{maker.ID, in.ID, maker.Price, qty})
		maker.remaining -= qty
		in.remaining -= qty
		if maker.remaining == 0 {
			(*opp)[0] = nil
			*opp = (*opp)[1:]
		}
	}
	if in.remaining > 0 {
		i := 0
		for i < len(*own) && !better(in.Side, in.Price, (*own)[i].Price) {
			i++
		}
		*own = slices.Insert(*own, i, in)
	}
	return fills
}
