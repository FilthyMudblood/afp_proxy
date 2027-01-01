# Mint-cost stage scope

This stage keeps the stage-1 proxy and the remint freeze result.
It finishes the remint line far enough to experiment.

The remint freeze stopped a reminted hang.
It also refused an honest unseen newcomer.
That freeze is not a remint defense for open agents.
A reminted attacker and an honest newcomer still present the same first-request fields.

This stage adds one continuity signal: a local mint receipt with a wall-clock cost.
The cost is paid by waiting.
It is not a payment network and not a cryptographic peer-key check.

This stage does not claim that free reminting is solved for open meshes.
A party that waits out the mint cost can still present a new key.

## Question

During an isolation window, can an honest newcomer who pays the mint cost complete `tools/call`, while an unpaid reminted hang is refused before the child?

## Locked decisions

### 1. When mint is required

Mint is required only while any identity in class `mcp` has `v < θ = 0.40`.
Outside that window, stage-1 rules stay in force.
Already-seen identities do not mint again.

### 2. Mint cost

`mint_cost_ms = 200`.
This value is locked before the demo and before the later experiment.
It is not retuned after a run.

A client requests a receipt with `POST /mint` and the intended peer key.
The receipt matures after `200` ms.
A receipt is bound to that key and is single-use.

### 3. Admission during isolation

While isolation is active:

- an unseen key with no matured receipt is refused before the child
- an unseen key with a matured receipt for that same key may enter the stage-1 gate
- the isolated old key stays isolated
- an already-seen honest identity continues

The freeze arm remains available as a comparison.
It is not the mint-cost rule.

### 4. What this can and cannot show

Unpaid remint during isolation is refused.
A newcomer who waits `200` ms can enter.
A reminted attacker who also waits `200` ms can enter.
That paid remint is recorded.
If paid remint enters the child, the mint cost delayed remint.
It did not bind the old consequence to the new key.

### 5. What stays unchanged

- `claimed` required
- missing identity refused
- single-flight serial execution
- process-group kill and child restart
- frozen local `Δ`
- abort drop `γ = 0.50`
- paper cost-overrun drop `0.75`

## Success

All of these together on the mint arm:

1. After abort, an unpaid reminted hang does not enter the child.
2. The old identity on a new session is still refused before the child.
3. An already-seen honest `tools/call` still completes.
4. An honest newcomer who pays the mint cost completes `ping` during the isolation window.
5. A reminted hang that pays the mint cost is recorded, admitted or refused.

A run that admits the paid newcomer and omits the paid remint record is incomplete.
A run that refuses every newcomer is the freeze result, not this stage.

## Out of scope

- Cryptographic peer-key verification
- Cross-node gossip
- Uninterruptible workers
- Remote HTTP MCP servers
- CPU, memory, or disk meters
- Edits to the frozen IJCAI text
