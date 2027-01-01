#!/usr/bin/env bash
# Single-machine smoke test: Queen + local drone + dispatch auth path.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export BORGCLAW_HOME="$ROOT"
export QUEEN_PORT=19090
export DRONE_PORT=19091

QUEEN_LOG="/tmp/borgclaw-ci-queen.log"
DRONE_LOG="/tmp/borgclaw-ci-drone.log"

cleanup() {
  [[ -n "${QUEEN_PID:-}" ]] && kill "$QUEEN_PID" 2>/dev/null || true
  [[ -n "${DRONE_PID:-}" ]] && kill "$DRONE_PID" 2>/dev/null || true
}
trap cleanup EXIT

cd "$ROOT/services/queen"
npm ci --silent
BORGCLAW_HOME="$ROOT" QUEEN_PORT="$QUEEN_PORT" node server.js >"$QUEEN_LOG" 2>&1 &
QUEEN_PID=$!

for _ in $(seq 1 30); do
  curl -sf "http://127.0.0.1:${QUEEN_PORT}/" >/dev/null 2>&1 && break
  sleep 0.5
done

SECRET=$(python3 -c "import json; print(json.load(open('$ROOT/data/hive-identity.json'))['secret'])")
cd "$ROOT/node"
go build -o drone .
HIVE_SECRET="$SECRET" ./drone --queen "http://127.0.0.1:${QUEEN_PORT}" \
  --secret "$SECRET" --listen "127.0.0.1:${DRONE_PORT}" >"$DRONE_LOG" 2>&1 &
DRONE_PID=$!

for _ in $(seq 1 20); do
  NODES=$(curl -s -H "Authorization: Bearer $SECRET" "http://127.0.0.1:${QUEEN_PORT}/api/nodes")
  echo "$NODES" | grep -q '127.0.0.1:' && break
  sleep 0.5
done

# Remote metrics without auth should fail
CODE=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${DRONE_PORT}/metrics/prom" || true)
if [[ "$CODE" != "401" ]]; then
  echo "expected 401 on unauthenticated /metrics/prom, got $CODE"
  exit 1
fi

# Dispatch should route to drone (not queen); may fail task if Ollama absent but not 503 no_addr
DISPATCH=$(curl -s -H "Authorization: Bearer $SECRET" -H "Content-Type: application/json" \
  -d '{"task_id":"ci-1","type":"inference","model":"phi4-mini","payload":{"prompt":"hi"}}' \
  "http://127.0.0.1:${QUEEN_PORT}/api/tasks/dispatch")
echo "$DISPATCH" | grep -q '"routed_to"' || { echo "dispatch failed: $DISPATCH"; exit 1; }
echo "$DISPATCH" | grep -q '503' && { echo "unexpected 503: $DISPATCH"; exit 1; }

echo "CI integration smoke passed"