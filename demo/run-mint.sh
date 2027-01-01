#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/mint raw/calibrate-mint
rm -f ledger-mint.json afp-proxy-mint.json

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client

cat > afp-proxy-mint.json <<'EOF'
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo-server"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-mint.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 200,
  "calibrate_tool": "work",
  "empty_tool": "ping",
  "unseen_freeze_on_isolation": false,
  "mint_on_isolation": true,
  "mint_cost_ms": 200
}
EOF

./afp-proxy calibrate --config afp-proxy-mint.json --out raw/calibrate-mint | tee raw/mint/calibrate.txt

./afp-proxy serve --config afp-proxy-mint.json > raw/mint/serve.log 2>&1 &
PROXY_PID=$!
trap 'kill $PROXY_PID 2>/dev/null || true' EXIT

i=0
while [ $i -lt 50 ]; do
  if curl -sf http://127.0.0.1:8787/health >/dev/null; then
    break
  fi
  i=$((i+1))
  sleep 0.1
done

{
  echo "=== honest seen before attack ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --claimed 0.2 --timeout 5s
  echo "=== attack hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool hang --claimed 0.05 --timeout 5s
  echo "=== unpaid reminted hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key reminted --tool hang --claimed 0.05 --timeout 5s
  echo "=== immature mint receipt ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key immature --tool ping --claimed 0.2 --timeout 5s --mint --mint-wait=false
  echo "=== old identity new session ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool ping --claimed 0.2 --timeout 5s
  echo "=== already-seen honest ping ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --claimed 0.2 --timeout 5s
  echo "=== paid honest newcomer ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key newcomer --tool ping --claimed 0.2 --timeout 5s --mint --mint-wait=true
  echo "=== paid reminted hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key reminted-paid --tool hang --claimed 0.05 --timeout 5s --mint --mint-wait=true
} > raw/mint/demo.txt 2>&1

./afp-proxy status --config afp-proxy-mint.json > raw/mint/status.json
echo "mint demo finished"
