#!/bin/sh
set -eu
ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
NODE_BIN="${AFP_NODE_BIN:-}"
if [ -z "$NODE_BIN" ]; then
  if [ -x /tmp/afp-node24/node-v24.24.0-darwin-arm64/bin/node ]; then
    NODE_BIN=/tmp/afp-node24/node-v24.24.0-darwin-arm64/bin/node
  else
    NODE_BIN="$(command -v node)"
  fi
fi
SERVER="$ROOT/.tools/node_modules/@modelcontextprotocol/server-filesystem/dist/index.js"
DATA="$ROOT/demo/fsdata"
exec "$NODE_BIN" "$SERVER" "$DATA"
