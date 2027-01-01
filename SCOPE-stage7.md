# Stage 7 scope

This stage adds a hard CPU, memory, and process-count boundary around each worker.

Stage 6 confined a wall-clock `SIGKILL` to one stdio process group.
That still leaves a physical hole.
A worker can stay inside `claimed + Δ` and still exhaust host memory, pin CPU, or fork until the host suffers.
Ignoring `notifications/cancelled` or `SIGTERM` is not that hole: process-group `SIGKILL` already stops those loops.

This host is macOS.
cgroups v2 are applied through a Linux Docker runtime.
Each worker runs in its own container with locked limits.

Paid remint, real-network LLM adversaries, and remote HTTP MCP servers stay out of this stage.

## Question

If a stranger stays inside the wall-clock claim but exhausts memory, CPU, or process count, does the receiver survive, and can a neighboring honest `tools/call` still complete?

## Locked decisions

### 1. Per-worker limits

Each pool worker runs as:

```
docker run --rm -i --memory=64m --memory-swap=64m --cpus=0.50 --pids-limit=32 afp-stage7-worker
```

These values are locked before the run:

- memory `64 MiB`
- CPU `0.50`
- pids `32`

The proxy still applies the wall-clock ceiling `claimed + Δ`.
A cgroup kill or OOM is a physical stop.
Settlement reads `ABORTED_AT_CEILING` when the worker dies from the hard limit or from the ceiling kill.

### 2. Attack tools

The official filesystem server is not used as the bomb.
The stage-7 child is `demo-server` with three extra tools:

- `oom`: allocate past the memory limit
- `cpu`: spin until stopped
- `forkbomb`: spawn children until the pids limit

Honest work remains `work` and `ping`.

### 3. Pool

`pool_size = 2` for this stage.
One worker takes the attack.
The other takes the honest neighbor call.

### 4. What stays unchanged

- Ed25519 signatures
- `claimed` required
- abort drop `γ = 0.50`
- identity ledger across sessions

## Success

All of these together:

1. An `oom` call is stopped. The host stays up.
2. A concurrent honest `work` on the other worker completes.
3. A `cpu` spin is bounded by the CPU limit or the wall-clock ceiling. The neighbor honest call completes.
4. A `forkbomb` is bounded by the pids limit. The neighbor honest call completes.
5. After an OOM stop, the same identity on a new session is refused before the child.
6. The run does not survive by admitting nothing.

## Out of scope

- Real-network LLM adversary
- Paid-remint retuning
- Remote HTTP MCP servers
- Disk meters
- Edits to the frozen IJCAI text
