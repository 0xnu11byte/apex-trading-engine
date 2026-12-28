# Apex | Paper trading terminal

Run a single APX/USD simulation on your computer. Prices are cents per lot.
No real market feed or broker is connected.

## Windows quick start

Install Go 1.22+ and Node.js 22.12+ with npm. From the repository root in PowerShell run

    npm.cmd --prefix web ci
    npm.cmd --prefix web run build
    go run ./cmd/server

Open http://127.0.0.1:8080 and keep the server running. Stop with Ctrl+C.
Rebuild after changing React files. On Linux or macOS use npm instead of npm.cmd.
The CLI demonstration still runs independently with go run ./cmd/apex.

## Try a session

1. Buy two lots at $100.20. The order rests on the bid. Edit it or cancel it.
2. With a fresh book, buy two at market. The best offer is $100.25.
   Sell one at market for $100.20. Net position is one lot and total P&L is −$0.10.
3. Try a fill-or-kill buy below the ask. Rejection leaves liquidity untouched.
4. Halt cancels all open user orders and blocks new submissions. Simulated quotes
   remain. Resume allows entry again. Reset restores the original session.

The depth chart groups quantities by price level from the inside out.
Click a price row to fill the ticket. The trades tab includes six seed executions.
There is no background price generator. Polling every two seconds reflects actions
in other tabs. All tabs share one session. Restart or reset clears its history.

## API and engine

GET /api/session returns depth, statuses, the newest 60 fills, limits and P&L.
POST to the same path with Content-Type application/json. Example body

    {"Action":"submit","Policy":"GTC","Order":{"ID":"usr-1","Side":"BUY","Price":10020,"Qty":2}}

- GTC rests. IOC cancels unfilled lots. FOK requires the full size at eligible
  prices. MARKET requires Price 0, rejects empty opposite books and cancels
  residual size. Market admission uses the highest reachable price times size.
- Cancel with {"Action":"cancel","Target":"usr-1"}. For replace, use Action
  "replace", Target, GTC and a fresh same-side Order. Qty is the new open size.
  Priority resets. A failed validation leaves the original order unchanged.
- Other actions are halt, resume and reset. Only submit retries with identical
  accepted terms and IDs are deduplicated within a running session.
- One mutex serializes commands and snapshots. Sorted slices favor clarity over
  throughput. Open exposure includes both sides and simulated quotes. Admission
  checks the full incoming value even for immediate matches. Limits are $2,500
  per order and $50,000 gross open. The session holds at most 2,000 user IDs.
- P&L equals signed cash flow plus position marked at the last execution.
  Short positions and self-matching are possible. No fees, position limits,
  durable journal, authentication or separate accounts. Keep the server local.

## Checks

    go test ./...
    go vet ./...
    go test -race ./...
    go test -bench BenchmarkCross -benchmem ./internal/engine

The race detector needs a supported C toolchain. BenchmarkCross includes creating
an engine and crossing two orders. It does not measure network latency.
