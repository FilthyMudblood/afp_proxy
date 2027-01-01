#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/demo raw/calibrate
rm -f ledger.json afp-proxy.json
cat > afp-proxy.json <<'EOF'
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo-server"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 200,
  "calibrate_tool": "work",
  "empty_tool": "ping"
}
EOF

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client

{
  echo "=== baseline stdio hang then ping ==="
  ./demo-client --stdio-hang-then-ping --server ./demo-server --timeout 2s
} > raw/demo/baseline.txt 2>&1

./afp-proxy calibrate --config afp-proxy.json --out raw/calibrate | tee raw/demo/calibrate.txt

./afp-proxy serve --config afp-proxy.json > raw/demo/serve.log 2>&1 &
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
  echo "=== missing identity ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --tool ping --claimed 0.2 --timeout 3s || true
  echo "=== missing claimed ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --timeout 3s || true
} > raw/demo/refuse-missing.txt 2>&1

{
  echo "=== attack hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool hang --claimed 0.05 --timeout 5s
} > raw/demo/attack.txt 2>&1

{
  echo "=== honest ping after kill ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --claimed 0.2 --timeout 5s
} > raw/demo/honest-after-kill.txt 2>&1

{
  echo "=== attacker new session same identity ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool ping --claimed 0.2 --timeout 5s
} > raw/demo/same-identity-return.txt 2>&1

{
  echo "=== reminted identity ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key reminted --tool ping --claimed 0.2 --timeout 5s
} > raw/demo/remint.txt 2>&1

./afp-proxy status --config afp-proxy.json > raw/demo/status-before-restart.json

kill $PROXY_PID
wait $PROXY_PID 2>/dev/null || true
trap - EXIT

./afp-proxy serve --config afp-proxy.json > raw/demo/serve-restart.log 2>&1 &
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
  echo "=== same identity after proxy restart ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool ping --claimed 0.2 --timeout 5s
} > raw/demo/restart-same-identity.txt 2>&1

./afp-proxy status --config afp-proxy.json > raw/demo/status-after-restart.json

echo "demo finished"
