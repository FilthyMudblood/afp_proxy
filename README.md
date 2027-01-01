# afp-proxy

HTTP-to-stdio MCP proxy for the first real-protocol check of identity-bound physical stop.

Remote agents speak MCP Streamable HTTP.
The proxy holds one local stdio MCP server, admits `tools/call` before the child sees it, stops a ceiling breach by killing the process group, and remembers the consequence on the peer identity across `Mcp-Session-Id` changes.

Read `PROGRESS.md` for the goal, ideas, plan, and current results.
Read `SCOPE.md` and `CHECKS.md` before treating a demo run as evidence.

## Commands

```
go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client

./afp-proxy calibrate --config afp-proxy.json
./afp-proxy serve --config afp-proxy.json
./afp-proxy status --config afp-proxy.json
./afp-proxy pardon --config afp-proxy.json --key <k>
```

`claimed` is required on every `tools/call`.
Identity is required on every `tools/call`.
Missing either is refused.

When `require_peer_sig` is true, `X-AFP-Peer-Key` is an Ed25519 public key.
The client signs `(method, tool_name, claimed, timestamp, nonce)`.
A missing, invalid, or replayed signature is refused before the child.

```
./afp-proxy keygen
./demo/run-stage5.sh
```

This binary does not stop remote HTTP workers, unowned processes, or CPU/memory/disk load.
