#!/bin/sh
set -eu
exec docker run --rm -i \
  --label afp.stage7.worker=1 \
  --memory=64m \
  --memory-swap=64m \
  --cpus=0.50 \
  --pids-limit=32 \
  afp-stage7-worker
