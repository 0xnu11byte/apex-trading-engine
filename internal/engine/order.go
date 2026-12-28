// Package engine implements a single-instrument trading simulation.
package engine

import "errors"

type Side string

const (
	Buy  Side = "BUY"
	Sell Side = "SELL"
)

// Order is an immutable limit request. IDs are unique within a session.
type Order struct {
	ID    string
	Side  Side
	Price int64 // ticks
	Qty   int64 // lots
}

var ErrInvalid = errors.New("invalid order")

func (o Order) validate() error {
	if o.ID == "" || (o.Side != Buy && o.Side != Sell) || o.Price <= 0 || o.Qty <= 0 {
		return ErrInvalid
	}
	return nil
}
