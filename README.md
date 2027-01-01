# afp-proxy

Put this in front of a local MCP server before you let strangers call it.

MCP already lets agents talk.
Talking is not the hard part.
A caller can look polite, start a heavy `tools/call`, hang the server, get refused, open a new session, and come back.
Closing the HTTP connection does not stop the work already running behind it.

`afp-proxy` is a small local gate for that problem.
Remote clients speak MCP Streamable HTTP.
The proxy holds a pool of stdio MCP workers.
It decides allow, delay, or refuse **before** the call enters a worker.
If the call runs past its declared budget, or the worker hits a memory limit, the proxy kills **that worker only**.
The consequence stays on the caller's identity after the session ends.

## What problem it solves

If you expose a local MCP server, these failures are ordinary:

- One `tools/call` hangs, and every later caller waits behind it.
- The client disconnects, but the stdio server keeps running.
- You refuse a caller, they reconnect with a new `Mcp-Session-Id`, and the server has already forgotten them.
- Someone copies another caller's key and spends that identity's reputation.
- A tool stays inside a time budget and still blows memory.

`afp-proxy` is for operators who want a physical stop and a memory of who caused it, without turning the MCP server into a policy engine.

## What you get

- A Streamable HTTP front for a local stdio MCP server.
- Signed caller identity. A copied public key is not enough.
- A required time claim on every `tools/call`.
- A hard stop at `claimed + Δ`, measured on the receiver, not taken from the caller.
- Isolation that survives session change and proxy restart.
- A worker pool, so one kill does not take down a neighboring honest call.
- Optional Docker limits for memory, CPU, and process count.

Honest work is part of the success condition.
A gate that survives by admitting nothing is not doing the job.

## Who it is for

Use it if you run a local stdio MCP server and need to expose it to agents you do not fully trust.

It is not an enterprise planner sidecar, and it is not a hosted multi-tenant control plane.
It does not gossip isolation to other nodes.
It does not stop a remote HTTP MCP server that it does not own.

## How a call is decided

```mermaid
flowchart TD
    Req(["Incoming tools/call<br/>signed identity, nonce, claimed budget"]) --> Claim{"Is claimed present and > 0?"}
    Claim -->|no| Reject["Refuse<br/>worker not entered"]
    Claim -->|yes| Auth{"Ed25519 signature and nonce ok?"}
    Auth -->|no| Reject
    Auth -->|yes| Ledger{"Is this identity isolated?"}
    Ledger -->|yes| Reject
    Ledger -->|no| Pressure{"Are worker slots busy?"}
    Pressure -->|refuse or delay| Hold["Delay or refuse<br/>score unchanged"]
    Pressure -->|capacity available| Pool["Assign one idle worker<br/>deadline = claimed + Δ"]
    Pool --> Exec{"Did the worker finish in time?"}
    Exec -->|yes| Done["Return the tool result"]
    Exec -->|no, or worker died| Kill["Kill and restart that worker only"]
    Done --> Settle["Record the outcome on the identity"]
    Kill --> Settle
```

A first-seen identity waits briefly before its first admitted call.
During an isolation window, an unseen identity may also need a mint receipt, depending on config.
Details of those branches are in `PROGRESS.md`.

## Quick start

```bash
go build -o afp-proxy ./cmd/afp-proxy
./afp-proxy keygen
./afp-proxy calibrate --config afp-proxy.json
./afp-proxy serve --config afp-proxy.json
./afp-proxy status --config afp-proxy.json
```

Point `child` in the config at your stdio MCP server.
`calibrate` measures this host and freezes `Δ`.
Do not reuse a `Δ` from another machine.

Every `tools/call` needs:

- a signed `X-AFP-Peer-Key`
- a `claimed` time budget in seconds

Missing either one is refused.
The worker is not entered.

## What it does not claim

This is a local receiver gate.
It does not solve free identity reminting.
A caller who can mint a new key can still arrive as a stranger.
It does not meter disk.
It has not yet been measured on a real remote network with a live LLM client.

Stage evidence and the longer research record are in `PROGRESS.md`.
