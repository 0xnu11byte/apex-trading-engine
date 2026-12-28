package paper

import (
	"errors"
	"example.com/apex/internal/engine"
	"fmt"
	"strings"
)

type Command struct {
	Action, Target string
	Order          engine.Order
	Policy         engine.Policy
}

type Session struct {
	book   *engine.Engine
	ids    []string
	fills  []engine.Fill
	halted bool
}

var limits = engine.Limits{MaxOrder: 250000, MaxOpen: 5000000}

func New() *Session {
	s := &Session{book: engine.New(limits)}
	add := func(id string, side engine.Side, price, qty int64) {
		f, err := s.book.Submit(engine.Order{ID: "sim-" + id, Side: side, Price: price, Qty: qty})
		if err != nil {
			panic(err)
		}
		s.fills = append(s.fills, f...)
	}
	for i, p := range []int64{10016, 10010, 10018, 10025, 10020, 10022} {
		q := int64(1 + i%3)
		add(fmt.Sprintf("maker%d", i), engine.Sell, p, q)
		add(fmt.Sprintf("taker%d", i), engine.Buy, p, q)
	}
	for i, q := range []int64{4, 8, 3, 12, 5, 9, 7, 15} {
		add(fmt.Sprintf("bid%d", i), engine.Buy, 10020-int64(i)*5, q)
		add(fmt.Sprintf("ask%d", i), engine.Sell, 10025+int64(i)*5, 16-q)
	}
	return s
}

func (s *Session) Apply(c Command) error {
	switch c.Action {
	case "reset":
		*s = *New()
		return nil
	case "halt":
		s.halted = true
		for _, id := range s.ids {
			if st, _ := s.book.Lookup(id); st.Remaining > 0 {
				if err := s.book.Cancel(id); err != nil {
					return err
				}
			}
		}
		return nil
	case "resume":
		s.halted = false
		return nil
	case "cancel", "replace":
		if !strings.HasPrefix(c.Target, "usr-") {
			return engine.ErrClosed
		}
		if c.Action == "cancel" {
			return s.book.Cancel(c.Target)
		}
	case "submit":
	default:
		return errors.New("unknown command")
	}
	if s.halted {
		return errors.New("trading halted")
	}
	o := c.Order
	if !strings.HasPrefix(o.ID, "usr-") || len(o.ID) > 64 || o.Price > 250000 || o.Qty > 250000 {
		return engine.ErrInvalid
	}
	_, exists := s.book.Lookup(o.ID)
	if !exists && len(s.ids) >= 2000 {
		return errors.New("session full, reset to continue")
	}
	var f []engine.Fill
	var err error
	if c.Action == "replace" {
		if c.Policy != engine.GTC {
			return engine.ErrInvalid
		}
		f, err = s.book.Replace(c.Target, o)
	} else {
		f, err = s.book.Place(o, c.Policy)
	}
	if err != nil {
		return err
	}
	if !exists {
		s.ids = append(s.ids, o.ID)
	}
	s.fills = append(s.fills, f...)
	return nil
}

type Snapshot struct {
	Depth                               engine.Depth
	Orders                              []engine.Status
	Trades                              []engine.Fill
	Limits                              engine.Limits
	Reserved, Position, Cash, PnL, Last int64
	Halted                              bool
}

func (s *Session) View() Snapshot {
	v := Snapshot{Depth: s.book.Depth(), Orders: []engine.Status{}, Limits: limits, Reserved: s.book.Reserved(), Halted: s.halted}
	for i := len(s.ids) - 1; i >= 0; i-- {
		st, _ := s.book.Lookup(s.ids[i])
		v.Orders = append(v.Orders, st)
	}
	for i := len(s.fills) - 1; i >= 0; i-- {
		f := s.fills[i]
		if len(v.Trades) < 60 {
			v.Trades = append(v.Trades, f)
		}
		for _, id := range []string{f.Maker, f.Taker} {
			if !strings.HasPrefix(id, "usr-") {
				continue
			}
			st, _ := s.book.Lookup(id)
			q := f.Qty
			if st.Side == engine.Sell {
				q = -q
			}
			v.Position += q
			v.Cash -= q * f.Price
		}
	}
	v.Last = v.Trades[0].Price
	v.PnL = v.Cash + v.Position*v.Last
	return v
}
