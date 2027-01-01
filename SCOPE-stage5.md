# Stage 5 scope

This stage turns `afp-proxy` from a lab script into a最小可用 tool that another person can put in front of a real MCP server.

Stages 1 through 4 assumed the presented `X-AFP-Peer-Key` was honest.
That assumption fails as soon as a stranger can copy a seen key.
This stage verifies Ed25519 signatures and attaches a real third-party stdio MCP server.

Paid remint is not retuned here.
Worker-pool concurrency is not added here.

## Question

Can the proxy refuse a forged identity before the child is entered, keep the honest score unchanged, and recover a real third-party stdio server after `SIGKILL`?

## Locked decisions

### 1. Identity and signature

`X-AFP-Peer-Key` is an Ed25519 public key, hex-encoded.
The matching private key signs this canonical payload:

```
method
tool_name
claimed
timestamp
nonce
```

Fields are joined by newline.
`claimed` is the same decimal string used for admission.
`timestamp` is Unix milliseconds.
`nonce` is unique per request.

Required headers:

- `X-AFP-Peer-Key`
- `X-AFP-Timestamp`
- `X-AFP-Nonce`
- `X-AFP-Signature`

Verification failure is refused with `entered_child: false`.
A reused nonce is refused.
A timestamp outside `30` seconds is refused.
Bearer tokens are not accepted while `require_peer_sig` is true.

The ledger identity `k` is the verified public key.
A copied public key without the private key cannot act as that identity.

### 2. Third-party server

The child is a real open-source stdio MCP server, not `demo-server`.
This host has no Node runtime.
The stage-5 demo uses the official filesystem server through Docker:

```
docker run --rm -i mcp/filesystem /data
```

If that image name is unavailable, the run records the image that actually started.
The allowed directory is a local demo folder mounted at `/data`.

After `SIGKILL`, the proxy starts a new child and repeats `initialize` and `notifications/initialized` before the next admitted `tools/call`.

An over-budget call is a real `tools/call` whose claimed budget is too small for that server's wall time.
The hang tool from `demo-server` is not used on this arm.

### 3. Mint receipt persistence

Mint receipts are stored in the same ledger file as accounts.
A proxy restart keeps unexpired receipts.
Spent receipts stay spent.

### 4. What stays unchanged

- `claimed` required
- single-flight serial execution
- process-group `SIGKILL`
- frozen local `Δ`
- abort drop `γ = 0.50`
- mint cost `200` ms when mint is on

## Success

1. A forged call that presents a seen honest public key, with a bad or missing signature, is refused. `entered_child` is false. The honest score does not change.
2. A replay of a valid nonce is refused.
3. Against the third-party server: initialize succeeds, a normal signed `tools/call` succeeds, an over-budget call is killed, the proxy re-handshakes, and another honest signed `tools/call` succeeds.
4. After proxy restart, an unexpired mint receipt issued before the restart is still accepted.

## Out of scope

- Paid-remint retuning
- Worker pools and pressure-gate concurrency
- Uninterruptible workers
- Remote HTTP MCP servers
- CPU, memory, or disk meters
- Edits to the frozen IJCAI text
