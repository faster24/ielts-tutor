#!/usr/bin/env bash
# Start the whole app for local dev: Kokoro TTS (:8001), Go API (:8080), Vite (:5173).
# Usage: ./init.sh [--no-tts]
set -euo pipefail
cd "$(dirname "$0")"

RUN_TTS=1
[[ "${1:-}" == "--no-tts" ]] && RUN_TTS=0

need() { command -v "$1" >/dev/null || { echo "missing: $1" >&2; exit 1; }; }
need go
need npm

if [[ $RUN_TTS == 1 ]]; then
  if ! command -v conda >/dev/null; then
    echo "warn: conda not found, skipping TTS service (install Miniconda or use --no-tts)" >&2
    RUN_TTS=0
  elif ! conda env list | grep -qE '^kokoro\s'; then
    echo "creating conda env 'kokoro'..."
    conda env create -f tts/environment.yml
  fi
fi

[[ -d frontend/node_modules ]] || (cd frontend && npm install)
(cd backend && go mod download)

pids=()
cleanup() { kill "${pids[@]}" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

if [[ $RUN_TTS == 1 ]]; then
  conda run --no-capture-output -n kokoro python tts/server.py & pids+=($!)
fi
(cd backend && go run ./cmd/server) & pids+=($!)
(cd frontend && npm run dev) & pids+=($!)

echo "frontend: http://localhost:5173  api: http://localhost:8080/api/health"
wait
