# Checks written before the stage-5 implementation

This file is new.
It does not edit earlier check files.
The locked decisions are in `SCOPE-stage5.md`.

`require_peer_sig = true`.
`Δ` is frozen on this host by `afp-proxy calibrate` against the third-party child.
The hang tool from `demo-server` is not the stage-5 over-budget injection.

1. A call that presents a seen honest public key and a missing or invalid signature is refused. `entered_child` is false. The honest score stays at its pre-attack value.
2. A replay of a previously accepted nonce is refused. `entered_child` is false.
3. The third-party server completes initialize and one normal signed `tools/call`.
4. An over-budget signed `tools/call` is killed at the ceiling. Settlement is `ABORTED_AT_CEILING`.
5. After that kill, the proxy restarts the child and repeats `initialize` plus `notifications/initialized`. A later signed honest `tools/call` completes.
6. A mint receipt issued before proxy restart, still unexpired and unspent, is accepted after restart.
7. This run does not retune mint cost, and it does not add a worker pool.
8. Earlier raw records in `raw/demo/`, `raw/remint/`, `raw/mint/`, and `raw/experiment/` are not rewritten.

Falsifiers:

- If a forged honest-key hang enters the child, check 1 fails.
- If the honest score changes after the forged call, check 1 fails.
- If a reused nonce enters the child, check 2 fails.
- If the third-party normal `tools/call` fails before the kill, check 3 fails.
- If the over-budget call is not aborted, check 4 fails.
- If the post-kill honest `tools/call` fails, check 5 fails.
- If a restart drops an unexpired mint receipt, check 6 fails.
- If earlier raw records are rewritten, check 8 fails.
