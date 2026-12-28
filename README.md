# Apex — Go matching engine and React trading terminal

Apex simulates a market for one fictional instrument, **APX/USD**. Place an order in the React terminal and follow it through risk checks, price-time matching, execution reports and profit and loss (P&L). The Go engine uses integer cents and whole lots throughout.

The simulator starts with the same bids, offers and six historical trades every time. Prices change when orders trade. There is no external market feed, brokerage connection or real money.

[Quick start](#quick-start) · [Architecture](#architecture) · [Worked example](#worked-example) · [HTTP API](#http-api) · [Deployment](#deployment)

## Quick start

Install Go 1.22 or later and Node.js 22.12 or later with npm. Run these commands from the repository root in Windows PowerShell.

```powershell
npm.cmd --prefix web ci
npm.cmd --prefix web run build
go run ./cmd/server
```

Open [the trading terminal](http://127.0.0.1:8080). Go serves the compiled dashboard and the API on the same port. Rebuild after changing React files. Press Ctrl+C to stop the server. On Linux or macOS, use `npm` in place of `npm.cmd`.

For a Go-only demonstration, run `go run ./cmd/apex`. The CLI crosses two price levels, cancels the remainder and prints the released exposure.

## Architecture

Both deployment modes use the same Go matching engine. They differ in how they reconstruct the order book between requests.

```mermaid
flowchart TD
    UI["React terminal"] -->|Local| Local["Go HTTP server"]
    UI -->|Vercel| Demo["Go function"]
    Local -->|Shared in memory| Session["Paper trading session"]
    Demo -->|Replay tab history| Session
    Session --> OMS["Order management"]
    OMS --> Risk["Order and exposure limits"]
    Risk -->|Accepted| Book["Price-time matching"]
    Book -->|Fills and remaining orders| View["Depth, positions and P&L"]
    View -->|JSON snapshot| UI
```

| Component | Responsibility |
| --- | --- |
| [React terminal](web/src.jsx) | Renders the depth chart, order book, ticket, history and risk controls. |
| [Local server](cmd/server/main.go) | Serves static files and serializes access to one session with a mutex. |
| [Vercel function](api/session.go) | Replays a bounded command history in a fresh session for each request. |
| [Paper session](internal/paper/session.go) | Seeds simulated liquidity, processes commands and derives portfolio values from fills. |
| [Order management](internal/engine/engine.go) | Checks IDs, tracks open quantities, processes cancellations and releases risk reservations. |
| [Risk checks](internal/engine/risk.go) | Tests order value and aggregate exposure using division before multiplication to avoid overflow. |
| [Order book](internal/engine/book.go) | Matches the best available price first, then the earliest order at that price. |

### How an order moves through Apex

1. The ticket converts dollars to cents and assigns a unique client ID. Repeating an accepted submission with identical terms creates no additional fills. Reusing its ID with different terms fails.
2. The engine validates the request and checks liquidity requirements. A fill-or-kill order must have enough eligible liquidity before any trade occurs.
3. Risk checks cover the full incoming value, even for orders that would immediately trade. The defaults are **$2,500 per order** and **$50,000 gross open exposure**, including simulated quotes.
4. Each fill executes at the resting order's price. Only the unfilled quantity of a resting order reserves exposure. Cancelling a partial order preserves the executed quantity.
5. The session returns a snapshot with depth, order states, recent trades, net position and P&L. The dashboard renders the result.

### Order policies

| Policy | Execution rule |
| --- | --- |
| GTC | Match at the limit price or better. Keep any remainder on the book. |
| IOC | Match immediately at the limit price or better. Cancel the remainder. |
| FOK | Fill the entire quantity immediately or reject without changing the book. |
| MARKET | Sweep available levels and cancel any remainder. Reject an empty opposite book. Use zero for the request price. |

A replacement requires a fresh ID and the original side. Its quantity specifies the new open size. A valid replacement loses queue priority. A rejected replacement leaves the original order intact.

## Worked example

Reset the terminal before each exercise.

**See how a partial fill affects exposure.** Submit a GTC buy for 15 lots at $100.25. The best offer contains 12 lots at that price. The next offer is $100.30, so three lots rest on the bid. Cancel the remainder to release $300.75 of reserved exposure. The 12 purchased lots remain in the position.

**Check P&L by hand.** Buy two lots at market, then sell one at market. The simulator marks the open position at the latest execution price.

| Action | Cash flow to date | Position | Last trade | Total P&L |
| --- | ---: | ---: | ---: | ---: |
| Buy 2 at $100.25 | −$200.50 | 2 | $100.25 | $0.00 |
| Sell 1 at $100.20 | −$100.30 | 1 | $100.20 | −$0.10 |

Total P&L equals cumulative cash flow plus net lots multiplied by the last trade price. Fees are excluded.

**Test the halt control.** Place a resting buy below the ask and select **Halt trading**. Apex cancels open user orders and blocks new submissions. Simulated quotes and existing positions remain. Resume enables entry again. Reset clears the session.

## HTTP API

`GET /api/session` returns a JSON snapshot including the latest 60 fills. In Vercel mode a GET always returns the initial snapshot. Send JSON to `POST /api/session` using the request shape for your deployment.

| Mode | POST body | Session lifetime |
| --- | --- | --- |
| Local | One command object | All tabs share memory until reset or restart. The dashboard polls every two seconds. |
| Vercel | Array of commands in execution order | The tab retains successful commands in sessionStorage across reloads. Each action replays the array. Reset sends an empty array. |

Try a limit order against the local server in another PowerShell window.

```powershell
$body = @{
    Action = 'submit'
    Policy = 'GTC'
    Order = @{ ID = 'usr-1'; Side = 'BUY'; Price = 10020; Qty = 2 }
} | ConvertTo-Json
Invoke-RestMethod -Uri 'http://127.0.0.1:8080/api/session' -Method Post -ContentType 'application/json' -Body $body
```

Use `usr-` IDs for user orders. To cancel the example, send `{"Action":"cancel","Target":"usr-1"}`. For a replacement, supply `Action` set to `replace`, the original `Target`, a new `Order` and policy `GTC`. Session controls accept `halt`, `resume` and `reset`.

## Tests and benchmarks

```powershell
go test ./...
go vet ./...
go test -race ./...
go test -bench BenchmarkCross -benchmem ./internal/engine
```

The race detector requires a supported C toolchain. The [invariant test](internal/engine/invariant_test.go) runs 500 reproducible randomized steps, checking balanced fills, open exposure and uncrossed prices. BenchmarkCross includes engine construction and two crossing submissions. It excludes HTTP and browser latency.

## Deployment

1. Push the repository to GitHub, including the Go module, React lockfile and [Vercel configuration](vercel.json).
2. In [Vercel](https://vercel.com/new), import the repository. Keep the root directory at `./`, choose **Other** and leave command overrides off.
3. Deploy. The configuration runs the Vite build in Vercel mode, publishes `web/dist` and uses the Go function under `api/`. No secrets or database are required.
4. Open `/api/session` to confirm it returns JSON. In the terminal, submit an order and reload. The order should remain visible. Open the URL independently in a fresh tab to check session isolation.

For local use after a Vercel-mode build, rerun the normal build in [Quick start](#quick-start).

## Design limits

- The single-writer engine uses sorted slices. Inserting or cancelling an order can take linear time. The local session retains up to 2,000 accepted user IDs.
- The hosted demo accepts up to 250 commands and 128 KiB per request. Replaying history costs more as the session grows. Reset to start over.
- Browser history is editable. The simulation has no authenticated accounts, durable ledger, position limits or self-trade prevention. Short positions are allowed. Keep the local server on loopback and use simulated funds only.
