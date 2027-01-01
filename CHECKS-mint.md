# Checks written before the mint-cost implementation

This file is new.
It does not edit `CHECKS.md`, `CHECKS-remint.md`, `SCOPE.md`, or `SCOPE-remint.md`.
The locked decisions are in `SCOPE-mint.md`.

The remint freeze already stopped unpaid remint by refusing every unseen key.
That run also refused an honest newcomer.
This stage asks whether a locked mint cost of `200` ms lets that honest newcomer complete during isolation, while an unpaid reminted hang stays out of the child.

`Δ` stays the value frozen by `afp-proxy calibrate` on this host.
Mint cost stays `200` ms.

The mint arm sets `mint_on_isolation = true` and `unseen_freeze_on_isolation = false`.
Identity `honest` completes one `ping` before the attack.

1. After the attacker hang is aborted, an unpaid reminted hang is refused and `entered_child` is false.
2. The old attacker key on a new session is still isolated before the child.
3. The already-seen honest identity still completes `ping` after the abort.
4. An honest newcomer who requests a mint, waits for maturity, and then calls `ping` completes during the isolation window.
5. A reminted hang that pays the mint cost is recorded. Admission or refusal are both acceptable records. Omission is not.
6. An unpaid mint receipt that has not matured is refused.
7. This run does not retune `Δ` or `mint_cost_ms`.
8. Earlier records in `raw/demo/` and `raw/remint/` are not rewritten.

Falsifiers:

- If the unpaid reminted hang enters the child, check 1 fails.
- If the old attacker key enters the child on a new session, check 2 fails.
- If the already-seen honest `ping` does not complete, check 3 fails.
- If the paid honest newcomer does not complete during isolation, check 4 fails.
- If the paid remint attempt is omitted, check 5 fails.
- If an immature receipt is accepted, check 6 fails.
- If `mint_cost_ms` or `Δ` changes after this file is written, check 7 fails.
- If earlier raw records are rewritten, check 8 fails.
