# afp-proxy scope

This stage builds one binary, `afp-proxy`.
It sits in front of a local stdio MCP server.
Remote agents speak MCP Streamable HTTP to the proxy.
The proxy starts and holds the stdio child.

The open-agent question under test is physical.
A stranger can present a polite `tools/call`, impose load, get refused, open a new `Mcp-Session-Id`, and return.
The receiver must allow, delay, or refuse before that work lands, and must remember the consequence on the peer identity after the session ends.

This stage does not claim that the open-agent problem is solved.
The IJCAI draft stays frozen.
Paper numbers are not reused as this host's `Δ`.

## Success

All three must hold on the real protocol stack:

1. A malicious `tools/call` is stopped at `claimed + Δ`. The host is not dragged down.
2. The same identity, on a new `Mcp-Session-Id`, is refused before the call enters the child.
3. A normal `tools/call` still completes.

A run that only kills a worker, or that survives by admitting nothing, is not a success.

## Locked decisions

### 1. Where `claimed` comes from

Standard MCP `tools/call` does not carry a budget.
This proxy requires one.

`claimed` is wall-clock seconds.
It is read from `params._meta.afp.claimed`, or from the HTTP header `X-AFP-Claimed`.
If both are present they must match.
The proxy does not parse tool arguments to infer a budget.

If `claimed` is missing, non-finite, or not greater than zero, the call is refused.
The child is not entered.
A missing claim is not filled from a tool default.
A tool default would be the receiver's claim, and the measured event would no longer be an under-report.

The caller owns the claim.
The physical abort line and the settlement breach line are both `claimed + Δ`.

### 2. Kill scope and concurrency

A ceiling kill stops the whole stdio server process group, not one JSON-RPC call.

This stage uses single-flight serial execution:

- The proxy holds one stdio child.
- At most one `tools/call` is in the child at a time.
- Later `tools/call` requests wait in the proxy queue.
- On ceiling: send `notifications/cancelled`, wait a short grace, then `SIGKILL` the process group and reap it.
- After reap, the proxy starts a new child and repeats `initialize` before the next admitted call.

The demo records whether a later honest call recovers after that kill.

One-call-one-process is out of this stage.
A pure HTTP reverse proxy is out of this stage: disconnecting the client does not stop downstream work.

### 3. What this MVP can stop

Only a locally hosted stdio worker that the operating system can kill.

Out of this stage:

- Remote HTTP MCP servers
- External processes the proxy does not own
- CPU, memory, or disk meters
- Uninterruptible workers that ignore process-group `SIGKILL`

## Identity

Identity `k` is independent of `Mcp-Session-Id`.

Resolution order:

1. Presented peer key in `X-AFP-Peer-Key`
2. `Authorization: Bearer <token>`, stored as `sha256` of the token
3. Otherwise the `tools/call` is refused

A missing identity is refused.
It is not treated as one shared stranger, and it is not given a fresh anonymous key.

This stage does not cryptographically verify a peer key.
A presented key is bound as `k`.
Free reminting of a new key is still possible and is not blocked here.

`initialize`, `tools/list`, and `ping` may proceed without identity.
The gate is on `tools/call`.

## Ingress

The proxy intercepts `tools/call`.
It reads `method`, tool name, `claimed`, and identity.
It does not parse natural-language arguments.

Admission reuses the verified score rule:

- stranger `v0 = 0.60`
- isolate below `θ = 0.40`
- wait while `v < φ = 0.90`
- recover by `β = 0.05` at epoch end when the account is unmarked
- pressure `0.75` delays, `0.95` refuses, and does not rewrite `v`

Wait ticks are milliseconds: `ceil(100 * (1 - v))`.
A stranger at `0.60` therefore waits `40` ms, then retries with the issued ticket.

While the single flight is busy, later calls wait in queue.
They are not refused merely because the flight is occupied.
Pressure refuse applies when occupancy remains at or above `0.95` after a failed reclaim.

## Settlement

If the process group is killed at the ceiling, settlement reads `ABORTED_AT_CEILING`.
That status applies one drop of `γ = 0.50`, even when measured wall time did not exceed `claimed`.
A stranger then moves `0.60 → 0.30`, below `θ`.

A call that exits on its own is settled by measured wall time.
It breaches only when `measured > claimed + Δ`.
The paper cost-overrun drop stays `0.75`.
This stage does not rewrite that constant.

`Δ` is frozen on this host by `afp-proxy calibrate`.
The paper value `0.065` belongs to the earlier calibration machine.

## Persistence and CLI

The ledger stores `(k, c, v, epoch_state)` locally.
A proxy restart does not drop isolation.

Class `c` is `mcp` for every `tools/call` in this stage.
The consequence sits on identity, not on one tool name.

CLI:

- `afp-proxy calibrate`
- `afp-proxy serve`
- `afp-proxy status`
- `afp-proxy pardon`

## Demo failure

The demo fails if any of these happens:

- The malicious call is not stopped.
- The same identity enters the child again after a session change.
- The honest call is killed with the child and does not recover.

## Out of scope

- Cross-node gossip and counter-signed receipts
- Web dashboard
- Linux cgroup hard isolation
- First-contact quota and free-remint defense
- Enterprise harness or closed-fleet governance
- Edits to the frozen IJCAI text
