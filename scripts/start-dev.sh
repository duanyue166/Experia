#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "Starting Experia backend on :8080"
( cd "$ROOT_DIR" && go run ./cmd/api ) &
BACKEND_PID=$!

echo "Starting FlowForge frontend on :5173"
( cd "$ROOT_DIR/frontend" && pnpm dev ) &
FRONTEND_PID=$!

echo "FlowForge backend PID: ${BACKEND_PID}"
echo "FlowForge frontend PID: ${FRONTEND_PID}"
trap 'kill ${BACKEND_PID} ${FRONTEND_PID} 2>/dev/null || true' EXIT
wait
