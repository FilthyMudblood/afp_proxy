# Mint-cost demo

The checks were written in `CHECKS-mint.md` before this implementation.
The locked decisions are in `SCOPE-mint.md`.
Earlier records in `raw/demo/` and `raw/remint/` were left unchanged.

`afp-proxy calibrate` froze this host at `Δ = 0.001435`.
`mint_cost_ms` stayed `200`.

Identity `honest` completed `ping` before the attack.
The attacker hang was aborted.
Score moved to `0.3000`.

An unpaid reminted hang was refused with `mint_required`.
`entered_child` was false.

An immature mint receipt was refused.
The old attacker key on a new session was isolated.
The already-seen honest identity completed `ping`.

An honest newcomer who waited out the mint cost completed `ping` during isolation.

A reminted hang that also waited out the mint cost entered the child.
That hang was aborted.
The mint cost delayed remint.
It did not bind the old consequence to the new key.

Checks 1 through 8 hold on this demo run.
This run does not claim that free reminting is solved for open meshes.
