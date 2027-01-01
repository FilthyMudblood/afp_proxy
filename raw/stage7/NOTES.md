# Stage 7 demo

The checks were written in `CHECKS-stage7.md` before this implementation.
The locked decisions are in `SCOPE-stage7.md`.
Earlier raw records were left unchanged.

The host is macOS.
Each worker ran in a Linux Docker container with memory `64 MiB`, CPU `0.50`, and pids `32`.
`pool_size = 2`.
`afp-proxy calibrate` froze this host at `Δ = 0.002416`.

## Memory

A signed `oom` call claimed `2.0`.
The worker died at measured `0.169991`, well before the wall-clock ceiling `2.002416`.
Settlement was `ABORTED_AT_CEILING`.
The proxy health check stayed `ok`.
A concurrent honest `work` on the other worker completed.

The same attacker identity on a new session was isolated.
`entered_child` was false.
Score stayed `0.3000`.

## CPU and fork

A signed `cpu` spin claimed `0.2` and was stopped at measured `0.255286`.
A signed `forkbomb` claimed `0.2` and was stopped at measured `0.255593`.
Both stops are the wall-clock ceiling after the container limits kept the host up.
In both cases the neighboring honest `work` completed.

## Against the checks

Checks 1 through 7 hold.
This run does not claim that the CPU or pids limits alone killed those workers before the wall-clock ceiling.
The memory limit did stop `oom` before that ceiling.
