# Checks written before the stage-7 implementation

This file is new.
It does not edit earlier check files.
The locked decisions are in `SCOPE-stage7.md`.

The host is macOS.
Workers run in Linux Docker containers with memory `64 MiB`, CPU `0.50`, and pids `32`.
`pool_size = 2`.
`require_peer_sig = true`.
`Δ` is frozen on this host against the containerized `demo-server`.

1. A signed `oom` call is stopped. The proxy stays healthy.
2. While `oom` is running, a signed honest `work` on the other worker completes.
3. A signed `cpu` spin is stopped by the CPU limit or the wall-clock ceiling. A concurrent honest `work` completes.
4. A signed `forkbomb` is stopped by the pids limit or the wall-clock ceiling. A concurrent honest `work` completes.
5. After the OOM stop, the same attacker identity on a new session is refused before the child.
6. Honest completion is recorded. A survival-only report is not enough.
7. Earlier raw records, including `raw/stage6/`, are not rewritten.

Falsifiers:

- If `oom` continues until the host or proxy dies, check 1 fails.
- If the neighboring honest `work` fails during `oom`, check 2 fails.
- If `cpu` or `forkbomb` takes down the neighboring honest call, check 3 or 4 fails.
- If the attacker identity re-enters the child after the OOM stop, check 5 fails.
- If no honest call completes, check 6 fails.
- If earlier raw records are rewritten, check 7 fails.
