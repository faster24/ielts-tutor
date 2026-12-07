# Progress

## Current state
Skeleton only. No features done. See `feature-lists.json`.

## Sessions
### 2026-12-07 — Session 1: scaffold
- Created monorepo: `frontend/` (Vite React TS), `backend/` (Go, `/api/health` + test), `tts/` (Kokoro stub server + conda env), `resources/`, docs.
- `init.sh` starts TTS + API + frontend.
- Not verified: Kokoro install (conda not on dev machine yet).
- Added structured JSON logging (Go + Python), fixed TTS text chunking with tests, boundary docs + checker script, clean-state checklist, session handoff.
- Tried Gemma 4 31B (OpenRouter free) as a light-task worker; removed — free pool returned 429 on every call.
- Added Haiku subagents `.claude/agents/handoff-writer.md` and `.claude/agents/doc-scribe.md`, plus `docs/ORCHESTRATION.md` (Opus orchestrates and reasons; Haiku does light drafting) and a "Model routing" section in `CLAUDE.md`/`AGENTS.md`. Nothing committed yet.
- Design review (grill) with user: decisions written to `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, `docs/TEST.md`, `docs/BOUNDARIES.md` (planned-changes table), `feature-lists.json` (11 features; new `speech-service`, `asr-transcribe`, `eval-dataset`, `eval-harness`), `CLAUDE.md`/`AGENTS.md`. Key: local single-user; `tts/` → `speech/` with Kokoro + faster-whisper base.en; on-demand TTS audio cached in `data/cache`; SQLite `data/speak.db`; scoring in Go `internal/score`; uploads webm/opus <= 2MB / 15s; eval gate on 30 clips. Nothing committed; conda still missing.

## Next
- Install Miniconda, create `kokoro` env, verify `health` feature end-to-end.
- Then `speech-service` (rename `tts/` → `speech/`), then `lesson-list`, `tts-synthesize`.
- User: record + label 30 eval clips (`eval-dataset`).
