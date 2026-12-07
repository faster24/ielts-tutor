# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-07 — Session 1 (scaffold + design review)

## State right now
- Monorepo skeleton done: `frontend/` (Vite React TS), `backend/` (Go), `tts/` (Kokoro stub), `resources/`, `docs/`.
- Working: `GET :8080/api/health`, `GET :5173/api/health` (proxy), `GET :8001/health`, `go test ./...`, `npm run build`.
- Stubs: `POST :8001/synthesize` returns 501; `backend/internal/tts` and `internal/lesson` empty.
- Added: structured JSON logging (Go `internal/logging`, Python `tts/log.py`), fixed chunking `tts/chunking.py` (+7 tests), `docs/BOUNDARIES.md` + `scripts/check-boundaries.sh`, `clean-state-checklist.md`.
- Added model routing: Haiku subagents `.claude/agents/handoff-writer.md` and `.claude/agents/doc-scribe.md`, `docs/ORCHESTRATION.md`, and a "Model routing" section in `CLAUDE.md` and `AGENTS.md`.
- Design review (grill) done. Decisions written into `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, `docs/TEST.md`, `docs/BOUNDARIES.md` (planned-changes table), `feature-lists.json`, `CLAUDE.md`/`AGENTS.md`.
- Key decisions: local single-user; `tts/` to be renamed `speech/` (Kokoro + faster-whisper base.en, no target-phrase bias); TTS audio on demand with disk cache in `data/cache`; SQLite `data/speak.db` via modernc.org/sqlite; scoring in Go `internal/score` (word alignment, focus words x2, pass >= 0.80); uploads webm/opus max 2MB / 15s; TTS quality not measured; latency p95 < 1.5s cold, < 100ms cached.
- Verification tiers: Tier 1 unit + boundaries every commit; `[api]` automated API tests; `[ui]` manual 5-item checklist the user confirms; `[eval]` `scripts/eval.sh` scorer gate (false pass <= 5%, false fail <= 10%, per-word accuracy >= 90%) on 30 real clips.
- `feature-lists.json` has 11 features, all `"passes": false`. New: `speech-service`, `asr-transcribe`, `eval-dataset`, `eval-harness`. `pronunciation-feedback` is blocked_by `eval-dataset` and `eval-harness`.
- `.gitignore` ignores `data/` and `eval/dataset/*` except `labels.json`.
- Git initialised, nothing committed.

## In progress
Nothing half-done.

## Blockers / environment
- conda not installed on dev machine → Kokoro env `kokoro` never created; `init.sh` skips TTS with a warning.
- `pronunciation-feedback` cannot pass until the user records and labels 30 eval clips (`eval-dataset`).

## Next session: start here
1. Install Miniconda, run `./init.sh` (creates `kokoro` env), verify feature `health` → set `passes: true`.
2. Build `speech-service`: rename `tts/` → `speech/`, add faster-whisper to the env, `TTS_URL` → `SPEECH_URL`, update `init.sh`, docs and boundary script.
3. End session with `clean-state-checklist.md`.

## Gotchas
- `check-boundaries.sh` uses system `python3` (needs 3.10+ for `sys.stdlib_module_names`), not the conda 3.9 env.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
- TTS service binds `127.0.0.1` only; frontend must go through `/api`.
- Haiku subagents (`.claude/agents/`) only exist in Claude Code; give them full context in the prompt, since they do not see the conversation.
- Until `speech-service` lands, docs and code still say `tts/` and `TTS_URL`; the planned rename is recorded in `docs/BOUNDARIES.md`.
