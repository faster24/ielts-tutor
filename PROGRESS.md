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

### 2026-12-07 — Session 2: MVP voice conversation
- User redefined MVP: speak → text (local faster-whisper) → Claude reply via Claude Code CLI (`claude -p --model haiku`, no tools/settings/MCP, temp cwd) → reply spoken by local Kokoro. Built and verified.
- `tts/` renamed to `speech/`. `speech/engines.py` (Kokoro + faster-whisper base.en CPU int8, lazy-loaded, background warmup), `speech/server.py` (`/health`, `/synthesize`, `/transcribe`; 400/413/415/500), `speech/test_server.py`, `speech/requirements.txt`. Env: `speech/.venv` via uv, Python 3.12, torch CPU.
- Go: `internal/speech` (client, StatusError), `internal/chat` (claude CLI, last 10 turns, `<learner>` tags), `POST /api/talk` (`internal/api/talk.go`; 2MB, webm/ogg/wav, 15s, history validation; 400/413/415/422/502; reply audio base64 WAV inline).
- Frontend: `ConversationPage`, `useRecorder` (15s auto-stop), `api/talk.ts`. `init.sh` starts `speech/.venv` (created with uv if missing) or conda env; flag `--no-speech`.
- Verification: Tier 1 all green (gofmt, go vet, go test, 13 python tests, ruff `--target-version py39`, oxlint, tsc + vite build, boundaries). Playwright E2E 5/5 passed twice (fake mic fixture `frontend/e2e/fixtures/learner-hello.wav`); results in `frontend/e2e/results/latest.json` and `docs/TEST-RESULTS.md`. Per turn ~9–12 s (ASR 0.9–2.4 s, Claude ~3.1 s, TTS 4.5–5.9 s).
- `feature-lists.json`: `health`, `voice-conversation` (new), `speech-service`, `asr-transcribe` now `passes: true`. Others `false`.
- Fixed during verification: faster-whisper 1.2.1 + PyAV 19 incompatibility (audio now decoded in `engines.decode_audio`); undecodable audio now 422, not 502.
- Not verified: conda env path (Python 3.9 spec; only uv 3.12 tested); real microphone / human speech; manual UI checklist by the user.
- Blockers: none for MVP. conda still not installed (not needed; uv used).
- Committed: `feat: voice conversation MVP`.

## Next
- User tries the demo with a real mic: `./init.sh`, open http://localhost:5173.
- Speed up turn time: cap reply length in the tutor prompt first; streaming only if needed.
- Phase 2: `lesson-list`, then `tts-synthesize` (lesson phrase audio + cache).
- User records 30 eval clips for `eval-dataset`.
