#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/stage6 raw/calibrate-stage6

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-server ./cmd/demo-server
go build -o demo-client ./cmd/demo-client

keygen() {
  name="$1"
  ./afp-proxy keygen --out "raw/stage6/$name" >/dev/null
}

for n in h1 h2 h3 h4 h5 attack delay refuse; do
  keygen "$n"
done

rm -f ledger-stage6.json afp-proxy-stage6.json
cat > afp-proxy-stage6.json <<'EOF'
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo-server"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-stage6.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 50,
  "calibrate_tool": "work",
  "empty_tool": "ping",
  "mint_on_isolation": false,
  "require_peer_sig": true,
  "pool_size": 4
}
EOF

./afp-proxy calibrate --config afp-proxy-stage6.json --out raw/calibrate-stage6 | tee raw/stage6/calibrate.txt

./afp-proxy serve --config afp-proxy-stage6.json > raw/stage6/serve.log 2>&1 &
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

warm() {
  name="$1"
  pub=$(cat "raw/stage6/$name.pub")
  priv=$(cat "raw/stage6/$name.key")
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool ping --claimed 0.2 --timeout 5s > "raw/stage6/warm-$name.txt" 2>&1
}

for n in h1 h2 h3 h4 h5 attack delay refuse; do
  warm "$n"
done

# Check 1: three concurrent honest work calls
rm -f raw/stage6/concurrent-*.txt
pids=""
for n in h1 h2 h3; do
  pub=$(cat "raw/stage6/$n.pub")
  priv=$(cat "raw/stage6/$n.key")
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool work --ms 250 --claimed 0.5 --timeout 5s > "raw/stage6/concurrent-$n.txt" 2>&1 &
  pids="$pids $!"
done
for pid in $pids; do
  wait "$pid"
done

# Check 2: hang abort + neighboring honest work
pub=$(cat raw/stage6/attack.pub); priv=$(cat raw/stage6/attack.key)
./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool hang --claimed 0.05 --timeout 5s > raw/stage6/hang.txt 2>&1 &
HANG_PID=$!
sleep 0.02
pub=$(cat raw/stage6/h5.pub); priv=$(cat raw/stage6/h5.key)
./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool work --ms 250 --claimed 0.5 --timeout 5s > raw/stage6/neighbor.txt 2>&1
wait "$HANG_PID" || true

# Check 3: three busy workers, fourth delayed
pids=""
for n in h1 h2 h3; do
  pub=$(cat "raw/stage6/$n.pub")
  priv=$(cat "raw/stage6/$n.key")
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool work --ms 600 --claimed 1.0 --timeout 5s > "raw/stage6/busy3-$n.txt" 2>&1 &
  pids="$pids $!"
done
sleep 0.15
./afp-proxy status --config afp-proxy-stage6.json > raw/stage6/status-before-delay.json
pub=$(cat raw/stage6/delay.pub); priv=$(cat raw/stage6/delay.key)
./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool ping --claimed 0.2 --timeout 5s > raw/stage6/delay.txt 2>&1
./afp-proxy status --config afp-proxy-stage6.json > raw/stage6/status-after-delay.json
for pid in $pids; do
  wait "$pid"
done

# Check 4: try to fill the pool; delay at 0.75 may prevent refuse at 0.95
pids=""
for n in h1 h2 h3 h4; do
  pub=$(cat "raw/stage6/$n.pub")
  priv=$(cat "raw/stage6/$n.key")
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool work --ms 600 --claimed 1.0 --timeout 5s > "raw/stage6/busy4-$n.txt" 2>&1 &
  pids="$pids $!"
done
sleep 0.15
./afp-proxy status --config afp-proxy-stage6.json > raw/stage6/status-before-refuse.json
pub=$(cat raw/stage6/refuse.pub); priv=$(cat raw/stage6/refuse.key)
./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool ping --claimed 0.2 --timeout 5s > raw/stage6/refuse.txt 2>&1
./afp-proxy status --config afp-proxy-stage6.json > raw/stage6/status-after-refuse.json
for pid in $pids; do
  wait "$pid"
done

echo "stage6 demo finished"
