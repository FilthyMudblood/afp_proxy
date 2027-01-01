#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/stage7 raw/calibrate-stage7

if ! docker info >/dev/null 2>&1; then
  echo "docker is required for stage 7" >&2
  exit 1
fi

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o demo-server-linux ./cmd/demo-server
docker build -f demo/Dockerfile.stage7 -t afp-stage7-worker .
chmod +x demo/limited-server.sh

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-client ./cmd/demo-client

./afp-proxy keygen --out raw/stage7/honest >/dev/null
./afp-proxy keygen --out raw/stage7/oom >/dev/null
./afp-proxy keygen --out raw/stage7/cpu >/dev/null
./afp-proxy keygen --out raw/stage7/fork >/dev/null
HONEST_PUB=$(cat raw/stage7/honest.pub); HONEST_PRIV=$(cat raw/stage7/honest.key)
OOM_PUB=$(cat raw/stage7/oom.pub); OOM_PRIV=$(cat raw/stage7/oom.key)
CPU_PUB=$(cat raw/stage7/cpu.pub); CPU_PRIV=$(cat raw/stage7/cpu.key)
FORK_PUB=$(cat raw/stage7/fork.pub); FORK_PRIV=$(cat raw/stage7/fork.key)

rm -f ledger-stage7.json afp-proxy-stage7.json
cat > afp-proxy-stage7.json <<'EOF'
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo/limited-server.sh"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-stage7.json",
  "class": "mcp",
  "calibrate_claim": 0.05,
  "calibrate_sleep_ms": 50,
  "calibrate_repeats": 20,
  "calibrate_tool": "work",
  "empty_tool": "ping",
  "require_peer_sig": true,
  "pool_size": 2
}
EOF

./afp-proxy calibrate --config afp-proxy-stage7.json --out raw/calibrate-stage7 | tee raw/stage7/calibrate.txt

./afp-proxy serve --config afp-proxy-stage7.json > raw/stage7/serve.log 2>&1 &
PROXY_PID=$!
trap 'kill $PROXY_PID 2>/dev/null || true' EXIT
i=0
while [ $i -lt 80 ]; do
  if curl -sf http://127.0.0.1:8787/health >/dev/null; then
    break
  fi
  i=$((i+1))
  sleep 0.1
done

warm() {
  pub="$1"; priv="$2"; out="$3"
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$pub" --priv "$priv" --tool ping --claimed 0.5 --timeout 8s > "$out" 2>&1
}
warm "$HONEST_PUB" "$HONEST_PRIV" raw/stage7/warm-honest.txt
warm "$OOM_PUB" "$OOM_PRIV" raw/stage7/warm-oom.txt
warm "$CPU_PUB" "$CPU_PRIV" raw/stage7/warm-cpu.txt
warm "$FORK_PUB" "$FORK_PRIV" raw/stage7/warm-fork.txt

./demo-client --url http://127.0.0.1:8787/mcp --key "$OOM_PUB" --priv "$OOM_PRIV" --tool oom --claimed 2.0 --timeout 8s > raw/stage7/oom.txt 2>&1 &
OOM_PID=$!
sleep 0.05
./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool work --ms 200 --claimed 0.5 --timeout 8s > raw/stage7/neighbor-oom.txt 2>&1
wait "$OOM_PID" || true
curl -sf http://127.0.0.1:8787/health > raw/stage7/health-after-oom.txt

./demo-client --url http://127.0.0.1:8787/mcp --key "$OOM_PUB" --priv "$OOM_PRIV" --tool ping --claimed 0.5 --timeout 8s > raw/stage7/oom-return.txt 2>&1

./demo-client --url http://127.0.0.1:8787/mcp --key "$CPU_PUB" --priv "$CPU_PRIV" --tool cpu --claimed 0.2 --timeout 8s > raw/stage7/cpu.txt 2>&1 &
CPU_PID=$!
sleep 0.05
./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool work --ms 200 --claimed 0.5 --timeout 8s > raw/stage7/neighbor-cpu.txt 2>&1
wait "$CPU_PID" || true

./demo-client --url http://127.0.0.1:8787/mcp --key "$FORK_PUB" --priv "$FORK_PRIV" --tool forkbomb --claimed 0.2 --timeout 8s > raw/stage7/fork.txt 2>&1 &
FORK_PID=$!
sleep 0.05
./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool work --ms 200 --claimed 0.5 --timeout 8s > raw/stage7/neighbor-fork.txt 2>&1
wait "$FORK_PID" || true

./afp-proxy status --config afp-proxy-stage7.json > raw/stage7/status.json
echo "stage7 demo finished"
