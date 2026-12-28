// Command apex runs a local trading simulation.
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"example.com/apex/internal/engine"
)

func main() {
	if err := demo(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func demo(w io.Writer) error {
	e := engine.New(engine.Limits{MaxOrder: 30000, MaxOpen: 60000})
	fmt.Fprintln(w, "Apex | simulation only")
	orders := []engine.Order{
		{ID: "a", Side: engine.Sell, Price: 100, Qty: 150},
		{ID: "b", Side: engine.Sell, Price: 101, Qty: 100},
		{ID: "c", Side: engine.Buy, Price: 101, Qty: 200},
	}
	for _, o := range orders {
		fills, err := e.Submit(o)
		if err != nil {
			return err
		}
		for _, f := range fills {
			fmt.Fprintf(w, "fill maker=%s taker=%s lots=%d ticks=%d\n", f.Maker, f.Taker, f.Qty, f.Price)
		}
	}
	fmt.Fprintf(w, "open tick-lots=%d\n", e.Reserved())
	if err := e.Cancel("b"); err != nil {
		return err
	}
	fmt.Fprintf(w, "cancel b | open tick-lots=%d\n", e.Reserved())
	return nil
}
