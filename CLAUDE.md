# Speak — English speaking practice app

Learners listen to phrases spoken by a local TTS model (Kokoro), repeat them, and get feedback.
All content comes from our own prepared resources in `resources/`. No cloud TTS/ASR. Local, single user.
Target design (agreed 2026-12-07): `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, `docs/TEST.md` — `tts/` becomes `speech/` (Kokoro + faster-whisper) via feature `speech-service`.

## Layout
| Path | What |
|------|------|
| `frontend/` | React + TypeScript + Vite. `/api` proxied to `:8080` in dev |
| `backend/` | Go 1.27, stdlib `net/http`. Entry `cmd/server`, code in `internal/{api,config,logging,lesson,tts}` |
| `tts/` | Kokoro TTS service (Python 3.9, conda env `kokoro`), stdlib HTTP on `127.0.0.1:8001` |
| `resources/lessons/` | Lesson JSON we author (see `sample.json`) |
| `resources/voices/` | Our own voice packs (gitignored) |
| `data/` | runtime: `speak.db` (SQLite), `cache/` TTS audio (gitignored, planned) |
| `eval/` | scorer eval: `dataset/` (clips gitignored, `labels.json` committed), `thresholds.json`, `reports/` (planned) |
| `docs/` | `PRODUCT.md`, `ARCHITECTURE.md`, `BOUNDARIES.md`, `TEST.md` |
| `scripts/` | `check-boundaries.sh` |
| `.claude/agents/` | Haiku subagents: `handoff-writer`, `doc-scribe` (see `docs/ORCHESTRATION.md`) |

## Commands
- Run all: `./init.sh` (`--no-tts` to skip Python service)
- Backend: `cd backend && go run ./cmd/server` · test `go test ./...` · vet `go vet ./...`
- Frontend: `cd frontend && npm run dev` · build `npm run build` · lint `npm run lint`
- TTS: `conda env create -f tts/environment.yml` then `conda run -n kokoro python tts/server.py` · test `cd tts && python3 -m unittest -q`
- Boundaries: `./scripts/check-boundaries.sh`

## Rules
- Respect `docs/BOUNDARIES.md` (enforced by `scripts/check-boundaries.sh`). Frontend → `/api/*` only; only Go calls TTS.
- Logging: structured JSON only. Go: `log/slog` via `internal/logging`. Python: `tts/log.py`. No print/Println for runtime logs.
- TTS text chunking lives only in `tts/chunking.py` (`chunk_text`, max 300 chars, sentence-first).
- Go: stdlib first; no web framework. Only planned dependency: `modernc.org/sqlite`. Config via env (`PORT`, `RESOURCES_DIR`, `TTS_URL`).
- ASR never receives the target phrase (no prompt/hotwords). Scoring lives only in Go `internal/score`.
- TTS service stays dependency-light: only what `tts/environment.yml` installs.
- Keep `CLAUDE.md` and `AGENTS.md` identical — edit one, copy to the other.

## Model routing
Opus 5.5 (main session) = orchestrator and the only reasoner. Haiku subagents do light work only:
`handoff-writer` (handoff + PROGRESS entry), `doc-scribe` (write up decided plans, summaries, commit-msg drafts, doc chores).
Never delegate design, code, debugging, review or decisions. Review Haiku output before keeping it.
Non-Claude-Code agents: do these tasks yourself. Full policy: `docs/ORCHESTRATION.md`.

## Session workflow
1. Read `SESSION_HANDOFF.md` first, then `PROGRESS.md` and `feature-lists.json`.
2. Run `./init.sh`, confirm health checks (see `docs/TEST.md`).
3. Pick ONE feature with `"passes": false`, build it, verify end-to-end.
4. Set `"passes": true` only when all its steps pass: `[api]` automated, `[ui]` user-confirmed checklist, `[eval]` `scripts/eval.sh` gate (`docs/TEST.md`). Respect `blocked_by`. Never delete feature entries.
5. Delegate `handoff-writer` (Haiku) to append the `PROGRESS.md` entry and overwrite `SESSION_HANDOFF.md`; review its diff.
6. Go through `clean-state-checklist.md`. Commit.
