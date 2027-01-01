# Stage 6 scope

This stage adds an isolated stdio worker pool.
Concurrency and the pressure gate become meaningful only after each in-flight call owns its own child process group.

Stage 5 left the proxy on single-flight serial execution.
That was the safe blast radius for one shared stdio server.
Killing that one process group would also kill a neighboring honest call.
This stage does not put concurrent calls onto one stdio process.

Paid remint is not retuned here.
Uninterruptible workers, remote HTTP servers, and CPU/memory/disk meters stay out of scope.

## Question

When one worker is killed at `claimed + Δ`, can a neighboring honest `tools/call` on another worker still complete, and can the pressure gate delay or refuse once the pool is loaded?

## Locked decisions

### 1. Worker pool

`pool_size = 4`.
Each worker is a separate stdio child with its own process group.
A ceiling kill stops only that worker's process group, then restarts only that worker.
The proxy repeats `initialize` and `notifications/initialized` on the restarted worker.

A call acquires one idle worker.
It does not share that worker with another in-flight `tools/call`.

### 2. Occupancy

Local occupancy is `in_flight / pool_size`.
The proxy measures this itself.
Claimed seconds are not added to occupancy.

- occupancy `>= 0.75` delays
- occupancy `>= 0.95` refuses
- pressure delay or refuse does not rewrite `v`

With `pool_size = 4`:

- 3 in-flight calls make occupancy `0.75`, so the next call is delayed
- 4 in-flight calls make occupancy `1.00`, so the next call is refused

### 3. Demo child

The stage-6 isolation demo uses `demo-server`, because that server has `hang` and a timed `work` tool.
The pool itself is child-agnostic and can still launch the stage-5 filesystem server.

### 4. What stays unchanged

- `claimed` required
- Ed25519 signatures when `require_peer_sig` is true
- abort line `claimed + Δ`
- abort drop `γ = 0.50`
- mint receipt persistence

## Success

1. Three concurrent honest `work` calls all complete.
2. An over-budget `hang` on one worker is killed. A concurrent honest `work` on another worker completes.
3. With 3 workers busy, occupancy is `0.75` and the next call is delayed. The delayed identity's score does not fall.
4. Pressure refuse at `0.95` is recorded. With delay returning at `0.75`, a fourth in-flight call is not admitted, so occupancy `1.00` may be unreachable. That observation is part of the result.
5. Earlier raw records are not rewritten.

A run that survives by admitting nothing is not a success.
A kill that also fails the neighboring honest call is not a success.

## Out of scope

- Paid-remint retuning
- Uninterruptible workers
- Remote HTTP MCP servers
- CPU, memory, or disk meters
- Edits to the frozen IJCAI text
