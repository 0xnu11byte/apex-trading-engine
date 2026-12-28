import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

const fmt = (n) => (n == null ? "—" : n.toLocaleString("en-US"));
const px = (n) => (n == null ? "—" : (n / 100).toFixed(2));
const money = (n) => (n < 0 ? "−" : "") + "$" + px(Math.abs(n));
const tone = (n) => (n < 0 ? "red" : n > 0 ? "green" : "");
const total = (levels) => levels.reduce((a, b) => a + b.Qty, 0);

function Chart({ bids, asks }) {
  const peak = Math.max(1, total(bids), total(asks));
  function series(levels, sign, color) {
    let qty = 0;
    const path = ["M300 200"];
    levels.forEach(({ Qty }, i) => {
      qty += Qty;
      path.push(
        "H" + (300 + (sign * (i + 0.5) * 290) / levels.length),
        "V" + (200 - (qty * 180) / peak),
      );
    });
    path.push("H" + (300 + sign * 300));
    return (
      <g>
        <linearGradient id={color} x2="0" y2="1">
          <stop stopColor={color} stopOpacity=".42" />
          <stop offset="1" stopColor={color} stopOpacity=".04" />
        </linearGradient>
        <path d={path.join(" ") + " V200 Z"} fill={"url(#" + color + ")"} />
        <path d={path.join(" ")} fill="none" stroke={color} strokeWidth="2" />
      </g>
    );
  }
  return (
    <section>
      <h2>
        Market depth <small>Cumulative lots · by level</small>
      </h2>
      <div className="legend">
        <span className="green">● Bids　{fmt(total(bids))}</span>
        <span className="red">● Asks　{fmt(total(asks))}</span>
      </div>
      <svg
        viewBox="0 0 600 210"
        preserveAspectRatio="none"
        role="img"
        aria-label="Cumulative bid and ask lots from the best quotes outward"
      >
        {[20, 65, 110, 155, 200].map((y) => (
          <path key={y} d={"M0 " + y + "H600"} stroke="#293344" />
        ))}
        <path d="M300 0V200" stroke="#59647a" strokeDasharray="4 5" />
        {series(bids, -1, "#30dcad")}
        {series(asks, 1, "#ff7586")}
      </svg>
      <div className="legend">
        <span>{px(bids.at(-1)?.Price)}</span>
        <span>Best quotes</span>
        <span>{px(asks.at(-1)?.Price)}</span>
      </div>
    </section>
  );
}

const demo = import.meta.env.MODE === "vercel";
const storageKey = "apex-demo-v1";
function App() {
  const [data, set] = useState(null),
    [busy, lock] = useState(false),
    [offline, disconnect] = useState(false);
  const [side, choose] = useState("BUY"),
    [policy, kind] = useState("GTC"),
    [price, quote] = useState("100.20"),
    [qty, size] = useState("2");
  const [target, edit] = useState(""),
    [notice, tell] = useState(""),
    [tab, select] = useState("Orders");
  const sequence = useRef(0),
    pending = useRef(false);
  async function request(cmd) {
    if (pending.current) return;
    const seq = ++sequence.current;
    if (cmd) {
      pending.current = true;
      lock(true);
      tell("");
    }
    try {
      let payload = cmd;
      if (demo) {
        const history = JSON.parse(sessionStorage.getItem(storageKey) || "[]");
        payload =
          cmd?.Action === "reset" ? [] : cmd ? [...history, cmd] : history;
      }
      const r = await fetch(
        "/api/session",
        payload
          ? {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify(payload),
            }
          : {},
      );
      if (!r.ok) throw Error((await r.text()).trim());
      const next = await r.json();
      if (seq !== sequence.current) return;
      if (demo && cmd)
        sessionStorage.setItem(storageKey, JSON.stringify(payload));
      set(next);
      disconnect(false);
      if (cmd) {
        edit("");
        const st = next.Orders.find((o) => o.ID === cmd.Order?.ID);
        tell(
          st
            ? st.State + " · " + st.Executed + " of " + st.Qty + " lots filled"
            : "Session updated",
        );
        if (st) select("Orders");
      }
    } catch (e) {
      if (seq === sequence.current) {
        if (cmd) tell(e.message + " · Check orders before retrying.");
        else disconnect(true);
      }
    } finally {
      if (cmd) {
        pending.current = false;
        lock(false);
      }
    }
  }
  useEffect(() => {
    request();
    if (demo) return;
    const timer = setInterval(() => request(), 2000);
    return () => clearInterval(timer);
  }, []);
  if (!data)
    return (
      <main>
        {offline
          ? "Session unavailable. Check the API and reload."
          : "Connecting to Apex…"}
      </main>
    );
  const {
    Depth: { Bids: b, Asks: a },
    Halted,
    Limits,
    Reserved,
    Last,
    Position,
    PnL,
    Orders,
    Trades,
  } = data;
  const market = policy === "MARKET",
    ticks = Math.round(Number(price) * 100),
    disabled = busy || offline;
  const peak = Math.max(1, ...[...b, ...a].map((l) => l.Qty));
  function rows(levels, color) {
    return levels.map((l) => (
      <button
        key={l.Price}
        className={"level " + color}
        onClick={() => {
          quote(px(l.Price));
          if (market) kind("GTC");
        }}
        style={{ "--depth": (100 * l.Qty) / peak + "%" }}
      >
        <span>{px(l.Price)}</span>
        <span>{l.Qty}</span>
      </button>
    ));
  }
  function submit(e) {
    e.preventDefault();
    request({
      Action: target ? "replace" : "submit",
      Target: target,
      Policy: policy,
      Order: {
        ID: "usr-" + crypto.randomUUID(),
        Side: side,
        Price: market ? 0 : ticks,
        Qty: Number(qty),
      },
    });
  }
  const spread = a.length && b.length ? a[0].Price - b[0].Price : null;
  return (
    <main>
      <header>
        <strong>
          <i /> APEX
        </strong>
        <small className="badge">PAPER TRADING</small>
        <div className="spacer" />
        <small className={offline || Halted ? "red" : "green"}>
          ● {offline ? "Offline" : Halted ? "Halted" : "Connected"}
        </small>
        <button
          disabled={disabled}
          onClick={() =>
            confirm("Clear the session and restore simulated liquidity?") &&
            request({ Action: "reset" })
          }
        >
          Reset
        </button>
        <button
          className={Halted ? "green" : "red"}
          disabled={disabled}
          onClick={() => request({ Action: Halted ? "resume" : "halt" })}
        >
          {Halted ? "Resume" : "■ Halt trading"}
        </button>
      </header>
      <div className="metrics">
        {[
          ["APX / USD", money(Last)],
          ["Best bid", px(b[0]?.Price), "green"],
          ["Best ask", px(a[0]?.Price), "red"],
          ["Net position", fmt(Position) + " lots"],
          ["Total P&L", money(PnL), tone(PnL)],
        ].map(([label, value, c]) => (
          <div key={label}>
            <small>{label}</small>
            <b className={c}>{value}</b>
          </div>
        ))}
      </div>
      <div className="grid">
        <div className="stack">
          <Chart bids={b} asks={a} />
          <section className="history">
            <nav>
              {["Orders", "Trades"].map((t) => (
                <button
                  key={t}
                  className={t === tab ? "active" : ""}
                  onClick={() => select(t)}
                >
                  {t} {t === "Orders" ? Orders.length : ""}
                </button>
              ))}
            </nav>
            {tab === "Orders" && !Orders.length ? (
              <p>Your submitted orders will appear here.</p>
            ) : (
              <div className="scroll">
                <table>
                  <thead>
                    <tr>
                      {(tab === "Trades"
                        ? ["Maker", "Taker", "Price", "Lots"]
                        : ["Side", "Price", "Filled", "Status", "Actions"]
                      ).map((t) => (
                        <th key={t}>{t}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {tab === "Trades"
                      ? Trades.map((f, i) => (
                          <tr key={i}>
                            <td title={f.Maker}>{f.Maker.slice(0, 11)}</td>
                            <td title={f.Taker}>{f.Taker.slice(0, 11)}</td>
                            <td>{px(f.Price)}</td>
                            <td>{f.Qty}</td>
                          </tr>
                        ))
                      : Orders.map((o) => (
                          <tr key={o.ID}>
                            <td
                              title={o.ID}
                              className={o.Side === "BUY" ? "green" : "red"}
                            >
                              {o.Side}
                            </td>
                            <td>{o.Price ? px(o.Price) : "MKT"}</td>
                            <td>
                              {o.Executed}/{o.Qty}
                            </td>
                            <td>{o.State}</td>
                            <td>
                              {o.Remaining > 0 && (
                                <>
                                  <button
                                    disabled={disabled}
                                    onClick={() => {
                                      edit(o.ID);
                                      choose(o.Side);
                                      quote(px(o.Price));
                                      size(String(o.Remaining));
                                      kind("GTC");
                                      document
                                        .querySelector("form")
                                        .scrollIntoView({ block: "nearest" });
                                    }}
                                  >
                                    Edit
                                  </button>{" "}
                                  <button
                                    disabled={disabled}
                                    onClick={() =>
                                      request({
                                        Action: "cancel",
                                        Target: o.ID,
                                      })
                                    }
                                  >
                                    Cancel
                                  </button>
                                </>
                              )}
                            </td>
                          </tr>
                        ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </div>
        <section className="book">
          <h2>Order book</h2>
          <div className="legend">
            <small>Price (USD)</small>
            <small>Lots</small>
          </div>
          {rows([...a].reverse(), "red")}
          <div className="spread">Spread　{moneyOrDash(spread)}</div>
          {rows(b, "green")}
        </section>
        <section className="ticket">
          <h2>
            {target ? "Replace order" : "New order"}
            <small>APX</small>
          </h2>
          <form onSubmit={submit}>
            <div className="switch">
              {["BUY", "SELL"].map((s) => (
                <button
                  type="button"
                  disabled={!!target}
                  className={side === s ? s : ""}
                  key={s}
                  onClick={() => choose(s)}
                >
                  {s}
                </button>
              ))}
            </div>
            <label>
              Order type
              <select
                disabled={!!target}
                value={policy}
                onChange={(e) => kind(e.target.value)}
              >
                <option value="GTC">Limit · Good till cancelled</option>
                <option value="MARKET">Market</option>
                <option value="IOC">Limit · Immediate or cancel</option>
                <option value="FOK">Limit · Fill or kill</option>
              </select>
            </label>
            {!market && (
              <label>
                Limit price (USD)
                <input
                  required
                  type="number"
                  step="0.01"
                  min="0.01"
                  max="2500"
                  value={price}
                  onChange={(e) => quote(e.target.value)}
                />
              </label>
            )}
            <label>
              Quantity (lots)
              <input
                required
                type="number"
                min="1"
                max="250000"
                value={qty}
                onChange={(e) => size(e.target.value)}
              />
            </label>
            <div className="legend">
              Order value{" "}
              <b>{market ? "At execution" : money(ticks * Number(qty))}</b>
            </div>
            <button className={"submit " + side} disabled={disabled || Halted}>
              {Halted
                ? "Trading halted"
                : target
                  ? "Replace order"
                  : side === "BUY"
                    ? "Buy APX"
                    : "Sell APX"}
            </button>
            {target && (
              <button type="button" onClick={() => edit("")}>
                Discard edit
              </button>
            )}
            <output role="status">{notice}</output>
          </form>
          <div className="risk">
            <h2>Risk limits</h2>
            <div className="legend">
              Open exposure{" "}
              <span>{Math.round((100 * Reserved) / Limits.MaxOpen)}%</span>
            </div>
            <progress value={Reserved} max={Limits.MaxOpen} />
            <small>
              {money(Reserved)} / {money(Limits.MaxOpen)} incl. simulated quotes
            </small>
            <p>Per order　{money(Limits.MaxOrder)}</p>
          </div>
        </section>
      </div>
      <footer>
        SIMULATED MARKET　 /　{" "}
        {demo
          ? "Tab session · 250 commands · Last-trade P&L"
          : "Shared session · Last-trade P&L · Updates every 2s"}
      </footer>
    </main>
  );
}
function moneyOrDash(n) {
  return n === null ? "—" : money(n);
}
createRoot(document.getElementById("root")).render(<App />);
