package engine

import "errors"

type Policy string

const (
	GTC    Policy = "GTC"
	FOK    Policy = "FOK"
	IOC    Policy = "IOC"
	Market Policy = "MARKET"
)

var ErrLiquidity = errors.New("insufficient liquidity")

func (e *Engine) opposite(s Side) []*entry {
	if s == Buy {
		return e.book.asks
	}
	return e.book.bids
}

// Price a market request at the highest executable tick for risk.
// A sell needs the lowest reachable limit for matching, handled separately.
func (e *Engine) priced(o Order, p Policy) (Order, error) {
	if p == FOK {
		if err := o.validate(); err != nil {
			return o, err
		}
		left := o.Qty
		for _, x := range e.opposite(o.Side) {
			if better(o.Side, x.Price, o.Price) {
				break
			}
			if x.remaining >= left {
				return o, nil
			}
			left -= x.remaining
		}
		return o, ErrLiquidity
	}
	if p == GTC || p == IOC {
		return o, o.validate()
	}
	if p != Market || o.Price != 0 {
		return o, ErrInvalid
	}
	o.Price = 1
	if err := o.validate(); err != nil {
		return o, err
	}
	levels := e.opposite(o.Side)
	if len(levels) == 0 {
		return o, ErrLiquidity
	}
	o.Price = levels[0].Price
	left := o.Qty
	for _, x := range levels {
		o.Price = max(o.Price, x.Price)
		if x.remaining >= left {
			break
		}
		left -= x.remaining
	}
	return o, nil
}
