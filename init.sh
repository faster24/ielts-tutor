#!/usr/bin/env bash
# Start the whole app for local dev: speech service (:8001), Go API (:8080), Vite (:5173).
# Usage: ./init.sh [--no-speech]
# Speech env: speech/.venv (uv, preferred) or conda env "kokoro". Created with uv on first run if neither exists.
set -euo pipefail
cd "$(dirname "$0")"

RUN_SPEECH=1
[[ "${1:-}" == "--no-speech" ]] && RUN_SPEECH=0

need() { command -v "$1" >/dev/null || { echo "missing: $1" >&2; exit 1; }; }
need go
need npm
command -v claude >/dev/null || echo "warn: claude CLI not found; tutor replies will fail (set CLAUDE_BIN)" >&2

SPEECH_CMD=()
if [[ $RUN_SPEECH == 1 ]]; then
  if [[ ! -x speech/.venv/bin/python ]] && command -v conda >/dev/null && conda env list | grep -qE '^kokoro\s'; then
    SPEECH_CMD=(conda run --no-capture-output -n kokoro python speech/server.py)
  else
    if [[ ! -x speech/.venv/bin/python ]]; then
      need uv
      echo "creating speech/.venv (first run downloads torch CPU + models, several minutes)..."
      uv venv -q --python 3.12 speech/.venv
      uv pip install -q --python speech/.venv/bin/python torch --index-url https://download.pytorch.org/whl/cpu
      uv pip install -q --python speech/.venv/bin/python -r speech/requirements.txt
    fi
    SPEECH_CMD=(speech/.venv/bin/python speech/server.py)
  fi
fi

[[ -d frontend/node_modules ]] || (cd frontend && npm install)
(cd backend && go mod download)

pids=()
cleanup() { kill "${pids[@]}" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

if [[ $RUN_SPEECH == 1 ]]; then
  "${SPEECH_CMD[@]}" & pids+=($!)
fi
(cd backend && go run ./cmd/server) & pids+=($!)
(cd frontend && npm run dev) & pids+=($!)

echo "frontend: http://localhost:5173  api: http://localhost:8080/api/health  speech: http://127.0.0.1:8001/health"
wait
