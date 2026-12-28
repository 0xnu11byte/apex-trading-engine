package engine

type State string

const (
	Open      State = "OPEN"
	Partial   State = "PARTIAL"
	Filled    State = "FILLED"
	Cancelled State = "CANCELLED"
)

type Status struct {
	Order
	State                          State
	Executed, Remaining, Cancelled int64
}

func (e *Engine) Lookup(id string) (Status, bool) {
	x := e.orders[id]
	if x == nil {
		return Status{}, false
	}
	s := Status{x.Order, Open, x.Qty - x.remaining - x.cancelled, x.remaining, x.cancelled}
	switch {
	case s.Cancelled > 0:
		s.State = Cancelled
	case s.Remaining == 0:
		s.State = Filled
	case s.Executed > 0:
		s.State = Partial
	}
	return s, true
}
