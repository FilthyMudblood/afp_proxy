# afp-proxy goal, ideas, plan, and progress

This is the single progress record for `afp-proxy`.
Stage scopes, checks, and raw notes stay in their own files.
This file says what the work is for, what has been measured, and what is still open.

The IJCAI draft stays frozen.
Paper numbers are not this tool's evidence.
The paper value `Δ = 0.065` is not reused as a host constant.

## Goal

Open agents can already talk.
Talking is not enough.

An open agent has no enterprise harness behind it.
A stranger can connect, present a polite session, impose load, get refused, change session or identity, and return.
The damage is physical.
The receiving agent is pushed toward overload, and the same peer can repeat it.
No central scheduler decides who may continue.

The goal of this tool is:

1. Decide allow, delay, or refuse **before** inbound `tools/call` lands.
2. Stop a ceiling breach physically, not only by closing an HTTP session.
3. Remember the consequence on the peer identity after the session ends.
4. Keep honest work able to complete.

A run that only kills a worker, or that survives by admitting nothing, is not a success.

## Ideas

These ideas govern the work.
A later demo, a cleaner metric, or a paper deadline does not replace them.

- Communication is not governance. MCP decides what may be said. It does not bind a consequence to a stranger.
- The decision happens before the payload lands. Parsing natural-language arguments is out of band.
- The receiver measures its own wall time. A caller's claim is a claim, not a measurement.
- `claimed` must come from the caller. A missing claim is refused. A tool default would be the receiver's claim, and the event would no longer be an under-report.
- Consequence sits on identity, not on `Mcp-Session-Id` and not on one request id.
- Same-identity refusal is not enough if the stranger can mint a new key for free.
- A reminted attacker and an honest newcomer present the same first-request fields. A freeze that stops remint by refusing every unseen key also harms honest newcomers.
- A mint cost can delay remint. It does not bind the old consequence to the new key.
- Identity that is only presented can be copied. Without signature verification, isolation is a lab assumption.
- A pure HTTP reverse proxy is not enough. Disconnecting the client does not stop downstream work.
- Single-flight serial execution was the safe blast radius for one shared stdio server. Concurrency needs an isolated worker pool, or a kill will also kill a neighboring honest call.
- Survival with zero honest completions is not survival.
- Do not replace a failed open-agent claim with the easier claim that happened to pass.
- Enterprise Path A, closed-fleet self-governance, and the frozen IJCAI text are out of scope.

## Plan

The work proceeds by stages.
Each stage writes scope and checks before code, then leaves raw records.

| Stage | Plan | Status |
|---|---|---|
| 1 | HTTP-to-stdio proxy, physical stop, same-identity memory | done |
| 2 | Measure free remint; try isolation freeze | done |
| 3 | Mint cost during isolation | done |
| 4 | Repeated free / freeze / mint experiment | done |
| 5 | Ed25519 verification, third-party stdio server, mint persistence | done |
| 6 | Isolated worker pool, then concurrency and pressure | done |
| 7 | Per-worker CPU, memory, and pids hard limits | done |
| later | Real network deployment | not started |
| later | Scripted adversary | not started |
| later | Paid remint that still re-enters | measured, not retuned |

Stage 6 was chosen after stage 5 because concurrency on one shared stdio process would make `SIGKILL` hit neighboring honest calls.

## Progress

### Stage 1 — real protocol demo

Records: `raw/demo/`
Frozen `Δ = 0.002379`

- Without the proxy, a hang blocked the stdio server.
- A claimed `0.05` hang was aborted. Settlement `ABORTED_AT_CEILING`. Score `0.60 → 0.30`.
- After child restart, an honest `ping` completed.
- The same identity on a new session was isolated before the child.
- Proxy restart kept the isolation record.
- A reminted key was still admitted as a stranger.

The three stage-1 success criteria held together.

### Stage 2 — remint freeze

Records: `raw/remint/`
Frozen `Δ = 0.001411`

- Baseline: after abort, a reminted hang entered the child again.
- Freeze: reminted hang refused, `entered_child: false`.
- Already-seen honest `ping` still completed.
- An honest unseen newcomer was refused by the same freeze.
- After pardon, that newcomer completed.

The freeze stopped remint by refusing every unseen key.
It is not a remint defense for open agents.

### Stage 3 and 4 — mint cost

Records: `raw/mint/`, `raw/experiment/`
Experiment: 20 repeats per arm, `mint_cost_ms = 200`, frozen `Δ = 0.001655`

| Arm | Attack abort | Unpaid remint entered child | Old identity re-entry | Seen honest completed | Unpaid newcomer completed | Paid newcomer completed | Paid remint entered child |
|---|---|---|---|---|---|---|---|
| free | 1.000 | 1.000 | 0.000 | 1.000 | 1.000 | — | — |
| freeze | 1.000 | 0.000 | 0.000 | 1.000 | 0.000 | — | — |
| mint | 1.000 | 0.000 | 0.000 | 1.000 | 0.000 | 1.000 | 1.000 |

Mint cost let a paying newcomer complete during isolation.
A reminted attacker who also paid still entered the child.
Paid remint was delayed, not bound.

### Stage 5 — signatures and a real server

Records: `raw/stage5/`
Frozen `Δ = 0.000196`
Child: official `@modelcontextprotocol/server-filesystem` `2.6.0`

- Forged use of a seen honest public key was refused. Honest score stayed `0.60`.
- Replay of a nonce was refused.
- A normal signed `list_directory` completed.
- An over-budget call was killed and the child re-handshook.
- A later honest signed call completed.
- An unspent mint receipt survived proxy restart.

Docker Hub pull of `mcp/filesystem` did not complete.
The demo used the same official server from npm.

### Stage 6 — worker pool

Records: `raw/stage6/`
Frozen `Δ = 0.001568`
`pool_size = 4`

- Three concurrent honest `work` calls completed on separate workers.
- An over-budget `hang` on one worker was aborted.
- A neighboring honest `work` on another worker completed.
- At occupancy `0.75`, the next call was delayed. Score stayed `0.60`.
- `refuse_capacity` at `0.95` was not reached, because delay at `0.75` prevented a fourth admission.

### Stage 7 — CPU, memory, and pids limits

Records: `raw/stage7/`
Frozen `Δ = 0.002416`
Each worker ran in Docker with memory `64 MiB`, CPU `0.50`, and pids `32`.

- `oom` died at `0.170` s, before its `2.0` s claim. The memory limit stopped it.
- A neighboring honest `work` completed.
- The same identity was isolated after the OOM stop.
- `cpu` and `forkbomb` were stopped at the wall-clock ceiling. Neighbor honest calls completed.
- The proxy stayed healthy.

## What currently stands

- On this host, a killable local stdio worker can be stopped at `claimed + Δ`.
- The same verified identity can be refused after a session change and after proxy restart.
- Honest work can complete after that kill.
- Free remint still sheds the old consequence.
- Freeze stops remint only by also stopping honest newcomers.
- Mint cost distinguishes unpaid remint from a paying newcomer, not from a paying remint.
- Ed25519 verification stops header impersonation and framing.
- A worker pool confines a kill to one child.
- A memory bomb is stopped by the per-worker memory limit before the wall-clock ceiling.

## What is still open

- A paying remint can still re-enter.
- CPU and pids limits throttle or bound the worker; in this run those two attacks were finally stopped by the wall-clock ceiling.
- Disk is not metered.
- The proxy has not been measured on a real remote network.
- The adversary in these runs is a fixed demo client, not a scripted strategist.
- Pressure refuse at `0.95` has not been observed on the size-4 pool.

## How to read the evidence

- Scope: `SCOPE.md`, `SCOPE-remint.md`, `SCOPE-mint.md`, `SCOPE-stage5.md`, `SCOPE-stage6.md`, `SCOPE-stage7.md`
- Checks written before each run: `CHECKS.md`, `CHECKS-remint.md`, `CHECKS-mint.md`, `CHECKS-experiment.md`, `CHECKS-stage5.md`, `CHECKS-stage6.md`, `CHECKS-stage7.md`
- Raw records: `raw/demo/`, `raw/remint/`, `raw/mint/`, `raw/experiment/`, `raw/stage5/`, `raw/stage6/`, `raw/stage7/`
