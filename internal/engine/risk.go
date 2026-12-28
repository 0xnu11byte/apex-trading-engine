package engine

import "errors"

var ErrLimit = errors.New("notional limit exceeded")

// Limits are measured in tick-lots. Zero disables order entry.
type Limits struct {
	MaxOrder int64
	MaxOpen  int64
}

// Check the entire incoming order before matching, even if it could fill immediately.
func (l Limits) check(o Order, reserved int64) error {
	if err := o.validate(); err != nil {
		return err
	}
	// Divide before multiplying to prevent signed overflow.
	if reserved < 0 || reserved > l.MaxOpen || o.Price > l.MaxOrder/o.Qty || o.Price > (l.MaxOpen-reserved)/o.Qty {
		return ErrLimit
	}
	return nil
}
