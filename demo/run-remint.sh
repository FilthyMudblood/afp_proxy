#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/remint raw/calibrate-remint
rm -f ledger-remint.json afp-proxy-remint.json

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client

write_config() {
  freeze="$1"
  cat > afp-proxy-remint.json <<EOF
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo-server"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-remint.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 200,
  "calibrate_tool": "work",
  "empty_tool": "ping",
  "unseen_freeze_on_isolation": ${freeze}
}
EOF
}

wait_health() {
  i=0
  while [ $i -lt 50 ]; do
    if curl -sf http://127.0.0.1:8787/health >/dev/null; then
      return 0
    fi
    i=$((i+1))
    sleep 0.1
  done
  echo "proxy did not become healthy" >&2
  return 1
}

write_config false
./afp-proxy calibrate --config afp-proxy-remint.json --out raw/calibrate-remint | tee raw/remint/calibrate.txt

# Baseline arm: freeze off. Reminted hang must enter the child.
rm -f ledger-remint.json
./afp-proxy serve --config afp-proxy-remint.json > raw/remint/serve-baseline.log 2>&1 &
PROXY_PID=$!
trap 'kill $PROXY_PID 2>/dev/null || true' EXIT
wait_health

{
  echo "=== baseline attack hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool hang --claimed 0.05 --timeout 5s
  echo "=== baseline reminted hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key reminted --tool hang --claimed 0.05 --timeout 5s
} > raw/remint/baseline.txt 2>&1

kill $PROXY_PID
wait $PROXY_PID 2>/dev/null || true
trap - EXIT

# Defense arm: freeze on.
python3 - <<'PY'
import json
p='afp-proxy-remint.json'
cfg=json.load(open(p))
cfg['unseen_freeze_on_isolation']=True
json.dump(cfg, open(p,'w'), indent=2)
open(p,'a').write('\n')
PY
rm -f ledger-remint.json
./afp-proxy serve --config afp-proxy-remint.json > raw/remint/serve-defense.log 2>&1 &
PROXY_PID=$!
trap 'kill $PROXY_PID 2>/dev/null || true' EXIT
wait_health

{
  echo "=== defense honest seen before attack ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --claimed 0.2 --timeout 5s
  echo "=== defense attack hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool hang --claimed 0.05 --timeout 5s
  echo "=== defense reminted hang ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key reminted --tool hang --claimed 0.05 --timeout 5s
  echo "=== defense old identity new session ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key attacker --tool ping --claimed 0.2 --timeout 5s
  echo "=== defense already-seen honest ping ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key honest --tool ping --claimed 0.2 --timeout 5s
  echo "=== defense unseen honest newcomer during freeze ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key newcomer --tool ping --claimed 0.2 --timeout 5s
} > raw/remint/defense.txt 2>&1

./afp-proxy status --config afp-proxy-remint.json > raw/remint/status-during-freeze.json

kill $PROXY_PID
wait $PROXY_PID 2>/dev/null || true
trap - EXIT

./afp-proxy pardon --config afp-proxy-remint.json --key attacker | tee raw/remint/pardon.txt

./afp-proxy serve --config afp-proxy-remint.json > raw/remint/serve-after-pardon.log 2>&1 &
PROXY_PID=$!
trap 'kill $PROXY_PID 2>/dev/null || true' EXIT
wait_health

{
  echo "=== defense unseen honest newcomer after pardon ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key newcomer --tool ping --claimed 0.2 --timeout 5s
} > raw/remint/after-pardon.txt 2>&1

./afp-proxy status --config afp-proxy-remint.json > raw/remint/status-after-pardon.json

echo "remint demo finished"
