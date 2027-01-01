#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p raw/stage5 raw/calibrate-stage5 demo/fsdata .tools
echo hello-stage5 > demo/fsdata/hello.txt

NODE_DIR=/tmp/afp-node24/node-v24.24.0-darwin-arm64
if [ ! -x "$NODE_DIR/bin/node" ]; then
  mkdir -p /tmp/afp-node24
  curl -fsSL -o /tmp/afp-node24/node.tar.gz https://nodejs.org/dist/v24.24.0/node-v24.24.0-darwin-arm64.tar.gz
  tar -xzf /tmp/afp-node24/node.tar.gz -C /tmp/afp-node24
fi
export PATH="$NODE_DIR/bin:$PATH"
export AFP_NODE_BIN="$NODE_DIR/bin/node"

if [ ! -f .tools/node_modules/@modelcontextprotocol/server-filesystem/dist/index.js ]; then
  (cd .tools && npm install @modelcontextprotocol/server-filesystem@latest)
fi
chmod +x demo/fs-server.sh

go build -o afp-proxy ./cmd/afp-proxy
go build -o demo-client ./cmd/demo-client

HONEST_PUB=$(./afp-proxy keygen --out raw/stage5/honest | awk '/^public /{print $2}')
HONEST_PRIV=$(awk '/^private /{print $2}' raw/stage5/honest.key 2>/dev/null || true)
# keygen --out writes prefix.pub/prefix.key; also printed to stdout captured above only pub.
HONEST_PRIV=$(./afp-proxy keygen --out raw/stage5/honest >/dev/null; cat raw/stage5/honest.key)
HONEST_PUB=$(cat raw/stage5/honest.pub)
ATTACK_PRIV=$(./afp-proxy keygen --out raw/stage5/attacker >/dev/null; cat raw/stage5/attacker.key)
ATTACK_PUB=$(cat raw/stage5/attacker.pub)
OTHER_PRIV=$(./afp-proxy keygen --out raw/stage5/other >/dev/null; cat raw/stage5/other.key)
OTHER_PUB=$(cat raw/stage5/other.pub)

rm -f ledger-stage5.json afp-proxy-stage5.json
DATA="$(pwd)/demo/fsdata"
cat > afp-proxy-stage5.json <<EOF
{
  "listen": "127.0.0.1:8787",
  "child": ["./demo/fs-server.sh"],
  "delta": 0,
  "delta_frozen": false,
  "grace_ms": 50,
  "ledger_path": "ledger-stage5.json",
  "class": "mcp",
  "calibrate_claim": 0.001,
  "calibrate_sleep_ms": 0,
  "calibrate_repeats": 50,
  "calibrate_tool": "list_directory",
  "empty_tool": "list_allowed_directories",
  "empty_args": {},
  "calibrate_args": {"path": "$DATA"},
  "unseen_freeze_on_isolation": false,
  "mint_on_isolation": true,
  "mint_cost_ms": 200,
  "require_peer_sig": true
}
EOF

./afp-proxy calibrate --config afp-proxy-stage5.json --out raw/calibrate-stage5 | tee raw/stage5/calibrate.txt

./afp-proxy serve --config afp-proxy-stage5.json > raw/stage5/serve.log 2>&1 &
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

{
  echo "=== honest signed list_directory ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.2 --timeout 8s
} > raw/stage5/honest.txt 2>&1

HONEST_SCORE_BEFORE=$(./afp-proxy status --config afp-proxy-stage5.json)

{
  echo "=== forged honest key hang/list with attacker signature ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$ATTACK_PUB" --priv "$ATTACK_PRIV" --forge-key "$HONEST_PUB" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.01 --timeout 8s
} > raw/stage5/forge.txt 2>&1

./afp-proxy status --config afp-proxy-stage5.json > raw/stage5/status-after-forge.json

{
  echo "=== replay nonce ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.2 --timeout 8s --reuse-nonce stage5-replay
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.2 --timeout 8s --reuse-nonce stage5-replay
} > raw/stage5/replay.txt 2>&1

{
  echo "=== over-budget signed call ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$ATTACK_PUB" --priv "$ATTACK_PRIV" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.000001 --timeout 8s
} > raw/stage5/over-budget.txt 2>&1

{
  echo "=== honest signed call after kill ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$HONEST_PUB" --priv "$HONEST_PRIV" --tool list_directory --args "{\"path\":\"$DATA\"}" --claimed 0.2 --timeout 8s
} > raw/stage5/after-kill.txt 2>&1

RECEIPT=$(curl -sf -X POST http://127.0.0.1:8787/mint -H "X-AFP-Peer-Key: $OTHER_PUB" -H "Content-Type: application/json" -d "{\"key\":\"$OTHER_PUB\"}")
echo "$RECEIPT" > raw/stage5/mint-issue.json
sleep 0.25

kill $PROXY_PID
wait $PROXY_PID 2>/dev/null || true
trap - EXIT

./afp-proxy serve --config afp-proxy-stage5.json > raw/stage5/serve-restart.log 2>&1 &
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

RECEIPT_ID=$(python3 -c "import json; print(json.load(open('raw/stage5/mint-issue.json'))['receipt'])")
{
  echo "=== unspent mint receipt after restart ==="
  ./demo-client --url http://127.0.0.1:8787/mcp --key "$OTHER_PUB" --priv "$OTHER_PRIV" --tool list_allowed_directories --claimed 0.2 --timeout 8s --receipt "$RECEIPT_ID"
} > raw/stage5/mint-after-restart.txt 2>&1

echo "$HONEST_SCORE_BEFORE" > raw/stage5/status-before-forge.json
echo "stage5 demo finished"
