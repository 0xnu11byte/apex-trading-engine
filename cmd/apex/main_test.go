package main

import (
	"bytes"
	"testing"
)

func TestDemo(t *testing.T) {
	var out bytes.Buffer
	if err := demo(&out); err != nil {
		t.Fatal(err)
	}
	const want = `Apex | simulation only
fill maker=a taker=c lots=150 ticks=100
fill maker=b taker=c lots=50 ticks=101
open tick-lots=5050
cancel b | open tick-lots=0
`
	if out.String() != want {
		t.Fatalf("unexpected demo output:\n%s", out.String())
	}
}
