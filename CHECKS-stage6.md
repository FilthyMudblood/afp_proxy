# Checks written before the stage-6 implementation

This file is new.
It does not edit earlier check files.
The locked decisions are in `SCOPE-stage6.md`.

`pool_size = 4`.
Occupancy is `in_flight / 4`.
`Δ` is frozen on this host by `afp-proxy calibrate` against `demo-server`.
`require_peer_sig = true`.

The first draft of this file asked for four concurrent honest completions and a later refuse at occupancy `1.00`.
That draft conflicted with the locked occupancy rule: the fourth call arrives at occupancy `0.75` and is delayed.
This file now matches that rule.

1. Three concurrent signed honest `work` calls all complete.
2. A signed over-budget `hang` is aborted on one worker. A concurrent signed honest `work` on another worker completes.
3. While 3 workers are busy, the next signed call returns delay. That identity's score does not fall.
4. The run records whether refuse_capacity at occupancy `>= 0.95` is observed. If delay at `0.75` prevents a fourth admission, refuse is recorded as not reached.
5. This run does not put two in-flight `tools/call` onto one stdio child.
6. Earlier raw records in `raw/demo/`, `raw/remint/`, `raw/mint/`, `raw/experiment/`, and `raw/stage5/` are not rewritten.

Falsifiers:

- If any of the three concurrent honest `work` calls fails, check 1 fails.
- If the neighboring honest `work` fails when the hang worker is killed, check 2 fails.
- If the hang is not aborted, check 2 fails.
- If the fourth concurrent call is admitted while occupancy is `0.75`, check 3 fails.
- If delay rewrites the caller's score, check 3 fails.
- If earlier raw records are rewritten, check 6 fails.
