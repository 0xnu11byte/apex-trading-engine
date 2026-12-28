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

## First simulation

A buy for 200 lots consumes 150 at 100 ticks and 50 at 101. The remaining
50 lots at 101 reserve 5,050 tick-lots until cancellation.

- Use one serialized caller per engine. All orders share one book and one
  gross open-order budget. There are no accounts or self-trade checks.
- Admission counts the full limit value against both limits before matching.
  This can reject a crossing order even if it would reduce the resting total.
  Filled exposure is outside this budget. There is no position or PnL check.
- Repeating an accepted ID with identical terms emits no new fills. Changed
  terms conflict. Rejected IDs may be reused. Restarting clears all state.
- Sorted slices make insertion and cancellation linear. Accepted IDs remain
  in memory for the session. This implementation targets short simulations.
