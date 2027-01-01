# Remint stage scope

This stage keeps the stage-1 proxy.
It asks the next open-agent question on the real protocol stack.

A stranger can present a polite `tools/call`, impose load, get aborted, change `Mcp-Session-Id`, and also mint a new identity.
Stage 1 already refuses the same identity on a new session.
Stage 1 still admits a reminted key as a stranger.
That remint was recorded in `raw/demo/remint.txt`.

This stage does not claim that free reminting is solved for open meshes.
It measures one local receiver rule on one hosted stdio server.

## Already standing, not redone

- Same-identity refusal across `Mcp-Session-Id`
- Physical stop at `claimed + Δ`
- `ABORTED_AT_CEILING` with `γ = 0.50`
- Honest completion after child restart, when the honest identity is already allowed
- Free remint still sheds the old consequence when no remint rule is on
- Existing stranger wait is not a first-contact quota

## Question

After an abort isolates identity `k`, can the same operator present a new key `k'` and enter the child again?

Without a continuity signal, a reminted attacker and an honest newcomer present the same first-request fields.
A local receiver cannot tell them apart by key string alone.

## Locked decisions

### 1. What remint means here

Remint is a new presented identity:
`X-AFP-Peer-Key` or Bearer token that this ledger has not seen.

A new `Mcp-Session-Id` with the same key is not remint.
That path stays the stage-1 isolation check.

### 2. Baseline arm

`unseen_freeze_on_isolation = false`.
This is the stage-1 rule.
After abort, a reminted key is admitted as a stranger.
The reminted call may hang again.
The child may be killed again.

### 3. Defense arm

`unseen_freeze_on_isolation = true`.

While any identity in class `mcp` has `v < θ = 0.40`, a previously unseen key is refused before the child.
The refusal does not create a ledger account for that unseen key.
The refusal does not rewrite any score.

Already-seen identities keep the stage-1 rule.
The isolated old key stays isolated.
An honest identity that was already seen continues.

This freeze is a local isolation-window lock on first contact.
It is not identity memory across keys.
It is not a minting cost.
It is not a cryptographic peer-key check.

### 4. Honest newcomer harm is part of the result

During the freeze, an honest unseen key is refused by the same rule.
That refusal is recorded.
A run that stops remint by admitting no newcomer is not reported as a clean remint defense.

After the isolated identity is pardoned, and no other identity remains below `θ`, an unseen honest key may enter again.

### 5. What stays unchanged

- `claimed` is still required
- missing identity is still refused
- single-flight serial execution
- process-group `SIGKILL` and child restart
- frozen local `Δ`
- abort drop `γ = 0.50`
- paper cost-overrun drop `0.75`

## Success

Baseline arm:

1. After abort, the reminted hang enters the child.

Defense arm, all of these together:

1. After abort, the reminted hang does not enter the child.
2. The old identity on a new session is still refused before the child.
3. An already-seen honest `tools/call` still completes.
4. An unseen honest newcomer during the freeze is recorded, admitted or refused.
5. After pardon, an unseen honest newcomer can complete.

A kill-only report is not a success.
A survival report with zero honest completions is not a success.

## Out of scope

- Minting cost, paid identity, or proof of work
- Cryptographic verification of peer keys
- Cross-node gossip
- First-contact quota that still admits a reminted hang
- Uninterruptible workers
- Remote HTTP MCP servers
- CPU, memory, or disk meters
- Edits to the frozen IJCAI text
