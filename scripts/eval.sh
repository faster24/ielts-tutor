#!/usr/bin/env bash
# Eval gates (docs/TEST.md). Exit non-zero when a gate fails.
#   scripts/eval.sh band [evalband flags]   band scorer on eval/topic-fixtures: ordering + consistency
#                                            (calls Claude CLI, CLAUDE_SCORE_MODEL, ~1-3 min)
set -euo pipefail
cd "$(dirname "$0")/../backend"

case "${1:-}" in
  band) shift; exec go run ./cmd/evalband "$@" ;;
  *) echo "usage: scripts/eval.sh band [-runs N] [-max-spread B] [-parallel N]" >&2; exit 2 ;;
esac
