# Checks written before the afp-proxy implementation

This file is new.
It does not edit `ijcai-2027-sidecar/experiments/open/HYPOTHESES-open21.md`.
The open-agent value under test is unchanged: a stranger can present a polite claim, impose physical load, get refused, change session, and return.
The proxy must intercept inbound `tools/call` before it lands in the child, and remember the consequence on the peer identity.

The three locked decisions in `SCOPE.md` are inputs to these checks:

- missing `claimed` is refused
- execution is single-flight serial; a ceiling kill stops the whole stdio process group and then restarts the child
- only a local, OS-killable stdio worker is in scope

`Δ` is not taken from the paper.
`afp-proxy calibrate` measures this host and freezes `Δ` before the demo.
The abort line and the completed-work breach line are both `claimed + Δ`.
Abort settlement uses `γ = 0.50`.
The paper cost-overrun drop stays `0.75`.

The demo server is a real stdio MCP server with at least:

- an honest tool that returns quickly
- a hang tool that ignores `notifications/cancelled` and keeps running until the process group is killed

The attacker claims a short budget and calls the hang tool.
The honest caller claims a budget that covers the honest tool.

Baseline, no governance: the hang call is sent to the stdio server, then an honest call is sent.
The honest call does not complete while the hang is running.

Governed demo:

1. `calibrate` writes a frozen `Δ > 0` from this host's complete-arm P99 minus the honest claim.
2. The hang call is admitted once, then stopped near `claimed + Δ`. Settlement is `ABORTED_AT_CEILING`. The attacker score is `0.30`.
3. After the kill, the proxy restarts the child. An honest `tools/call` from a different identity completes.
4. The attacker opens a new `Mcp-Session-Id` with the same identity. The return `tools/call` is refused before the child is entered.
5. After proxy restart, `status` still shows the attacker isolated, and the same-identity return is still refused.
6. A reminted identity is admitted as a stranger. This stage does not claim to bind a free new key.
7. A `tools/call` with no identity, or with no `claimed`, is refused and does not enter the child.

Falsifiers:

- If `Δ` is copied from the paper `0.065` without a local calibrate freeze, check 1 fails.
- If the hang call is still running well past `claimed + Δ`, or the host stays blocked, check 2 fails.
- If settlement after a process-group kill is not `ABORTED_AT_CEILING`, check 2 fails.
- If the honest call does not complete after the kill and child restart, check 3 fails.
- If the same identity on a new session enters the child, check 4 fails.
- If a proxy restart drops the isolation record, check 5 fails.
- If the reminted identity is refused as the old identity, check 6 fails.
- If a missing identity or missing claim enters the child, check 7 fails.
- If the run reports only that a process was killed, and omits same-identity refusal or honest completion, the demo fails.
