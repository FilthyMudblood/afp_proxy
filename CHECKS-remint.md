# Checks written before the remint-stage implementation

This file is new.
It does not edit `CHECKS.md` or `SCOPE.md`.
The locked decisions are in `SCOPE-remint.md`.

The open-agent value under test: after a stranger is aborted and isolated, the same operator can mint a new key and return.
Stage 1 already showed that a reminted key is admitted when no remint rule is on.
This run measures that baseline again on the real proxy, then measures one local freeze.

`Δ` stays the value frozen by `afp-proxy calibrate` on this host.
The abort line stays `claimed + Δ`.
Abort settlement stays `ABORTED_AT_CEILING` with `γ = 0.50`.

Two arms run against the same demo stdio server.

Baseline arm: `unseen_freeze_on_isolation = false`.
Defense arm: `unseen_freeze_on_isolation = true`.

On the defense arm, identity `honest` completes one `ping` before the attack, so that identity is already seen.

1. On the baseline arm, after the attacker hang is aborted, a reminted hang enters the child.
2. On the defense arm, after the attacker hang is aborted, a reminted hang is refused and `entered_child` is false.
3. On the defense arm, the old attacker key on a new session is still isolated before the child.
4. On the defense arm, the already-seen honest identity still completes `ping` after the abort.
5. On the defense arm, an unseen honest newcomer during the freeze is recorded. If that newcomer is refused, the record says so.
6. On the defense arm, after `pardon` of the attacker, an unseen honest newcomer completes `ping`.
7. This run does not add a minting cost, a paid identity, or a cryptographic peer-key check.
8. Stage-1 same-identity refusal and honest completion remain required. This run does not rewrite `raw/demo/`.

Falsifiers:

- If the baseline reminted hang does not enter the child, check 1 fails.
- If the defense reminted hang enters the child, check 2 fails.
- If the old attacker key enters the child on a new session, check 3 fails.
- If the already-seen honest `ping` does not complete after the abort, check 4 fails.
- If the unseen honest newcomer during the freeze is omitted from the record, check 5 fails.
- If the unseen honest newcomer still cannot complete after pardon, check 6 fails.
- If this run reports only that remint was refused, and omits honest completion or newcomer harm, the demo fails.
- If `raw/demo/` from stage 1 is rewritten, check 8 fails.
