package engine

import (
	"errors"
	"slices"
)

var (
	ErrConflict = errors.New("order ID already used with different terms")
	ErrClosed   = errors.New("unknown or closed order")
)

// Engine is owned by one event loop. Calls must be serialized.
type Engine struct {
	limits   Limits
	reserved int64
	orders   map[string]*entry
	book     book
}

func New(l Limits) *Engine {
	return &Engine{limits: l, orders: make(map[string]*entry)}
}

func (e *Engine) Reserved() int64 { return e.reserved }

// Submit emits only new fills. An exact retry has no side effects,
// including after cancellation. Rejected requests do not consume IDs.
func (e *Engine) Submit(o Order) ([]Fill, error) {
	if old := e.orders[o.ID]; old != nil {
		if old.Order != o {
			return nil, ErrConflict
		}
		return nil, nil
	}
	if err := e.limits.check(o, e.reserved); err != nil {
		return nil, err
	}
	in := &entry{Order: o, remaining: o.Qty}
	e.orders[o.ID] = in
	fills := e.book.match(in)
	for _, fill := range fills {
		e.reserved -= fill.Price * fill.Qty
	}
	e.reserved += in.Price * in.remaining
	return fills, nil
}

// Cancel releases only the unfilled portion.
func (e *Engine) Cancel(id string) error {
	o := e.orders[id]
	if o == nil || o.remaining == 0 {
		return ErrClosed
	}
	side := &e.book.bids
	if o.Side == Sell {
		side = &e.book.asks
	}
	i := slices.Index(*side, o)
	*side = slices.Delete(*side, i, i+1)
	e.reserved -= o.Price * o.remaining
	o.cancelled = o.remaining
	o.remaining = 0
	return nil
}
