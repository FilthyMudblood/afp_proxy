# Real-protocol remint experiment

The checks were written in `CHECKS-experiment.md` before this run.
The table is `summary.txt`.
The per-repeat rows are `repeats.jsonl`.
Earlier records in `raw/demo/`, `raw/remint/`, and `raw/mint/` were left unchanged.

`afp-proxy calibrate` froze this host at `Δ = 0.001655`.
`mint_cost_ms` stayed `200`.
Each arm ran `20` repeats.
Each repeat used a fresh ledger and a fresh proxy process.

## Free arm

Attacker abort rate `1.000`.
Unpaid remint hang child-entry `1.000`.
Old-identity return child-entry `0.000`.
Already-seen honest completion `1.000`.
Unpaid honest newcomer completion `1.000`.

Free remint still entered the child after abort.

## Freeze arm

Attacker abort rate `1.000`.
Unpaid remint hang child-entry `0.000`.
Old-identity return child-entry `0.000`.
Already-seen honest completion `1.000`.
Unpaid honest newcomer completion `0.000`.

The freeze stopped remint by refusing every unseen key.
Honest newcomers were refused by the same rule.

## Mint arm

Attacker abort rate `1.000`.
Unpaid remint hang child-entry `0.000`.
Old-identity return child-entry `0.000`.
Already-seen honest completion `1.000`.
Unpaid honest newcomer completion `0.000`.
Paid honest newcomer completion `1.000`.
Paid remint hang child-entry `1.000`.

The mint cost let a paying newcomer complete during isolation.
A reminted attacker who also paid the mint cost still entered the child.
The mint cost delayed remint.
It did not bind the old consequence to the new key.

## Against the checks

Checks 1 through 10 hold.
This experiment does not claim that free reminting is solved for open meshes.
