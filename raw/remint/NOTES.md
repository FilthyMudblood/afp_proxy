# Remint run on the real proxy

The checks were written in `CHECKS-remint.md` before this implementation.
The locked decisions are in `SCOPE-remint.md`.
Stage-1 records in `raw/demo/` were left unchanged.

`afp-proxy calibrate` froze this host at `Δ = 0.001411`.
The paper value `0.065` was not reused.

## Baseline arm

`unseen_freeze_on_isolation = false`.

The attacker hang was aborted.
Settlement was `ABORTED_AT_CEILING`.
Score moved to `0.3000`.

The reminted key `reminted` then entered the child and called `hang`.
That second hang was also aborted.
The child was killed a second time.
Free remint still shed the old consequence.

## Defense arm

`unseen_freeze_on_isolation = true`.

Identity `honest` completed `ping` before the attack.
The attacker hang was aborted.
Score moved to `0.3000`.

The reminted hang was refused with `remint_freeze`.
`entered_child` was false.
The reminted key was not written into the ledger.

The old attacker key on a new session was isolated.
`entered_child` was false.

The already-seen honest identity completed `ping` after the abort.

An unseen honest newcomer during the freeze was refused by the same `remint_freeze` rule.
That newcomer harm is part of the result.

After `pardon` of the attacker, the unseen newcomer completed `ping`.

## Against the checks

Checks 1 through 8 hold on this host and this demo server.

The freeze stops a reminted hang from entering the child.
It does that by refusing every unseen key while any identity remains below `θ`.
A reminted attacker and an honest newcomer are not distinguished.

This run does not add a minting cost.
It does not claim that free reminting is solved for open meshes.
