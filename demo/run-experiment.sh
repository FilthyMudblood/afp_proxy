#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/experiment raw/calibrate-experiment

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client
go build -o experiment ./cmd/experiment

cat > afp-proxy-experiment.json <<'EOF'
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo-server"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-experiment.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 200,
  "calibrate_tool": "work",
  "empty_tool": "ping",
  "unseen_freeze_on_isolation": false,
  "mint_on_isolation": false,
  "mint_cost_ms": 200
}
EOF

./afp-proxy calibrate --config afp-proxy-experiment.json --out raw/calibrate-experiment | tee raw/experiment/calibrate.txt
./experiment --config afp-proxy-experiment.json --out raw/experiment --repeats 20 | tee raw/experiment/run.txt
echo "experiment finished"
