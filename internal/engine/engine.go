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
	return e.Place(o, GTC)
}

func (e *Engine) Place(o Order, p Policy) ([]Fill, error) {
	if old := e.orders[o.ID]; old != nil {
		if old.Order != o || old.policy != p {
			return nil, ErrConflict
		}
		return nil, nil
	}
	checked, err := e.priced(o, p)
	if err != nil {
		return nil, err
	}
	if err := e.limits.check(checked, e.reserved); err != nil {
		return nil, err
	}
	in := &entry{Order: checked, remaining: o.Qty, policy: p}
	e.orders[o.ID] = in
	if p == Market && o.Side == Sell {
		in.Price = 1
	}
	fills := e.book.match(in)
	for _, fill := range fills {
		e.reserved -= fill.Price * fill.Qty
	}
	e.reserved += in.Price * in.remaining
	if p != GTC && in.remaining > 0 {
		e.Cancel(o.ID)
	}
	in.Order = o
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

// Replace assigns fresh priority. Qty is the new outstanding size.
// All fallible checks run before cancellation under single-writer ownership.
func (e *Engine) Replace(id string, next Order) ([]Fill, error) {
	old := e.orders[id]
	if old == nil || old.remaining == 0 {
		return nil, ErrClosed
	}
	if e.orders[next.ID] != nil {
		return nil, ErrConflict
	}
	if old.Side != next.Side {
		return nil, ErrInvalid
	}
	if err := e.limits.check(next, e.reserved-old.Price*old.remaining); err != nil {
		return nil, err
	}
	if err := e.Cancel(id); err != nil {
		return nil, err
	}
	return e.Submit(next)
}
