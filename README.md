# Apex

A deterministic trading simulator in Go. No exchange connections or real funds.

## Quick start

Use Go 1.22 or later. The project uses only the standard library.

    go run ./cmd/apex
    go test ./...
    go vet ./...
    go test -race ./...

The race detector requires a supported platform and a C compiler.

## Design

Start with one instrument and one writer. Process commands in arrival order.
Keep the order lifecycle and account checks in the engine. The simulated
exchange owns price/time priority. Represent prices as ticks and sizes as
lots. Add packages as their behavior becomes testable.

The first milestone is a repeatable local scenario. Durable replay, venue
reconciliation, and account-level risk are separate future milestones.
