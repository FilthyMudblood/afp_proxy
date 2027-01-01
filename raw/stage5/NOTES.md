# Stage 5 demo

The checks were written in `CHECKS-stage5.md` before this implementation.
The locked decisions are in `SCOPE-stage5.md`.
Earlier records in `raw/demo/`, `raw/remint/`, `raw/mint/`, and `raw/experiment/` were left unchanged.

The third-party child is the official npm package `@modelcontextprotocol/server-filesystem` version `2.6.0`, server name `secure-filesystem-server`.
This host had no system Node runtime.
Docker Hub pull of `mcp/filesystem` did not complete, so the demo installed the same official server with Node `24.24.0`.

`afp-proxy calibrate` against that child froze `Δ = 0.000196`.
`require_peer_sig = true`.

## Signature and replay

A signed honest `list_directory` completed and returned `hello.txt`.
The honest score stayed `0.6000`.

A forged call presented the honest public key and an attacker signature.
It was refused with `bad_signature`.
`entered_child` was false.
The honest score remained `0.6000`.

A reused nonce was refused with `replayed nonce`.
`entered_child` was false.

## Third-party recovery

An over-budget signed `list_directory` claimed `0.000001`.
The child was killed.
Settlement was `ABORTED_AT_CEILING`.
Measured wall time was `0.057463`.

The serve log shows the filesystem server starting again after the kill.
A later signed honest `list_directory` completed and again returned `hello.txt`.

## Mint persistence

A mint receipt was issued, the proxy was restarted, and the same unspent receipt was accepted.
The newcomer `list_allowed_directories` completed.

## Against the checks

Checks 1 through 8 hold on this host and this official filesystem server.
This run does not add a worker pool and does not retune mint cost.
