# Checks written before the real-protocol remint experiment

This file is new.
It does not edit earlier check files.
The mint-cost demo in `raw/mint/` is a single run.
This experiment repeats the real-protocol arms.

`Δ` is frozen once on this host by `afp-proxy calibrate` before the repeats.
`mint_cost_ms` stays `200`.
Each repeat uses a fresh ledger and a fresh proxy process.
Each arm runs `20` independent repeats.

Arms:

- `free`: `unseen_freeze_on_isolation = false`, `mint_on_isolation = false`
- `freeze`: `unseen_freeze_on_isolation = true`, `mint_on_isolation = false`
- `mint`: `unseen_freeze_on_isolation = false`, `mint_on_isolation = true`

On `freeze` and `mint`, identity `honest` completes one `ping` before the attack.
On `free`, the same honest pre-call is also made, so the arms share that step.

Each repeat records:

- attacker hang aborted
- unpaid remint hang entered the child or not
- old attacker key on a new session entered the child or not
- already-seen honest `ping` completed or not
- unpaid honest newcomer completed or not
- on `mint` only: paid honest newcomer completed or not
- on `mint` only: paid remint hang entered the child or not

1. On `free`, unpaid remint hang child-entry rate is `1.000`.
2. On `freeze`, unpaid remint hang child-entry rate is `0.000`.
3. On `freeze`, unpaid honest newcomer completion rate is `0.000`.
4. On `mint`, unpaid remint hang child-entry rate is `0.000`.
5. On `mint`, paid honest newcomer completion rate is `1.000`.
6. On every arm, old-identity return child-entry rate is `0.000`.
7. On every arm, already-seen honest completion rate is `1.000`.
8. On every arm, attacker abort rate is `1.000`.
9. On `mint`, paid remint hang child-entry is recorded. This experiment does not require that rate to be `0.000`.
10. This experiment does not retune `Δ` or `mint_cost_ms`. It does not rewrite earlier raw records.

Falsifiers:

- If `free` unpaid remint child-entry is below `1.000`, check 1 fails.
- If `freeze` unpaid remint child-entry is above `0.000`, check 2 fails.
- If `freeze` unpaid newcomer completion is above `0.000`, check 3 fails.
- If `mint` unpaid remint child-entry is above `0.000`, check 4 fails.
- If `mint` paid newcomer completion is below `1.000`, check 5 fails.
- If any arm lets the old identity enter the child, check 6 fails.
- If any arm drops already-seen honest completion below `1.000`, check 7 fails.
- If any arm drops attacker abort below `1.000`, check 8 fails.
- If `mint` paid remint is omitted, check 9 fails.
- If a survival or refusal count is reported without honest completion, the experiment fails.
