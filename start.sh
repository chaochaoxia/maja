#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

if [[ ! -f .env ]]; then
  echo "缺少 .env。请先执行：cp .env.example .env，然后填写数据库连接。"
  exit 1
fi

if [[ ! -d web/node_modules ]]; then
  npm install --prefix web
fi

export GO111MODULE=on
go run ./cmd/server &
SERVER_PID=$!

cleanup() {
  if kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "后端启动中，前端地址 http://127.0.0.1:5173/"
npm run dev --prefix web -- --host 127.0.0.1 --port 5173
