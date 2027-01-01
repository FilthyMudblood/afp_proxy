# Real-protocol demo

The checks were written in `CHECKS.md` before the implementation.
The locked decisions are in `SCOPE.md`.
This run does not reuse the paper `Δ = 0.065`.
`afp-proxy calibrate` froze this host at `Δ = 0.002379`.

## Baseline

Without the proxy, a stdio hang call blocked the server.
The later ping did not complete within `2` s.
`baseline_host_blocked true`.

## Calibration

Complete arm: claim `0.05`, sleep `50` ms, `200` repeats.
Complete P99 `0.052379`.
Empty P99 `0.000063`.
Frozen `Δ = 0.002379`.

## Governed run

Missing identity was refused.
Missing or non-positive `claimed` was refused.

The attacker claimed `0.05` and called `hang`.
The ceiling timer was `0.052379`.
After cancel and `50` ms grace, the process group was killed.
Measured wall time `0.107915`.
Settlement `ABORTED_AT_CEILING`.
Attacker score `0.3000`.

After the kill and child restart, identity `honest` completed `ping`.

The attacker opened a new `Mcp-Session-Id` with the same key.
The return was isolated at score `0.3000` with `entered_child: false`.

A reminted key was admitted as a stranger and completed `ping`.

After proxy restart, `status` still showed the attacker at `0.3000`.
The same key on a new session was isolated again before the child.

## Against the checks

Checks 1 through 7 hold on this host and this demo server.
The three success criteria hold together:

1. The hang call was stopped. The host was not left blocked.
2. The same identity on a new session did not enter the child.
3. The honest `tools/call` completed after the kill.

This run does not stop a reminted key, a remote HTTP worker, or an unowned process.
It does not claim that the open-agent problem is solved.
