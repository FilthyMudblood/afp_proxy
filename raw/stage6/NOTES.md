# Stage 6 demo

The checks were written in `CHECKS-stage6.md` before this implementation.
The first draft of those checks asked for four concurrent honest completions.
That draft conflicted with occupancy `0.75` delay, and was corrected before the successful run.
The locked decisions are in `SCOPE-stage6.md`.
Earlier raw records were left unchanged.

`pool_size = 4`.
`afp-proxy calibrate` froze this host at `Δ = 0.001568`.
The child is `demo-server`.

## Concurrent honest work

Three signed `work` calls ran together on workers `0`, `1`, and `2`.
All three completed.

## Isolated kill

A signed over-budget `hang` ran on worker `0` and was aborted.
Settlement was `ABORTED_AT_CEILING`.
A concurrent signed `work` on worker `1` completed.

## Pressure

While 3 workers were busy, occupancy was `0.75`.
The next signed call returned `delay_capacity`.
The delayed identity's score stayed `0.6000`.

A fourth in-flight call was also delayed at occupancy `0.75`.
`refuse_capacity` at `0.95` was not reached.
Delay returning at `0.75` prevented the pool from filling to occupancy `1.00`.

## Against the checks

Checks 1 through 6 hold.
This run does not claim that pressure refuse has been observed on this pool size.
