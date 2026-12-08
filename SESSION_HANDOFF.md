# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 3 (topic practice plan + `topic-list` feature)

## State right now
- MVP voice conversation still works (session 2): `/api/talk`, `ConversationPage`, `speech/` service.
- Topic practice planned with the user (grill-me). Plan: `docs/plans/topic-practice.md`. Decisions:
  - IELTS Part 1-style examiner with an estimated band. The PRODUCT.md non-goal is reversed.
  - Questions scripted from `resources/topics/*.json` (10 topics written by us, no PDF model answers).
  - Short answer (<15 words or <6 s) gets one haiku follow-up.
  - Results shown only at the end.
  - Hybrid scoring: Go `internal/score` features + Claude sonnet (`CLAUDE_SCORE_MODEL`) bands FC/LR/GRA/P; Go rounds the overall band.
  - Answers up to 40 s. ASR `small.en` via `ASR_MODEL`.
  - Sessions stored in SQLite, no audio.
  - Eval gate: ordering + 3x consistency.
  - Topic practice is Phase 2. Phrase-repeat moved to Phase 3.
- Built `topic-list`:
  - `backend/internal/topic` (loader, validation, tests).
  - `GET /api/topics` and `GET /api/topics/{id}` in `backend/internal/api/topics.go`, wired in `backend/cmd/server/main.go` (fails fast on bad topics).
  - Frontend: nav in `App.tsx` (Free talk / Topics), `pages/TopicListPage.tsx`, `api/topics.ts`, `e2e/topics.spec.ts`.
  - 10 topic JSON files in `resources/topics/`.
- `feature-lists.json`: added 7 entries (`topic-list`, `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `band-eval`). All `passes: false`.
- Docs updated: `PRODUCT.md` (new Phase 2, Phase 3 rename, non-goal reversed), `ARCHITECTURE.md` API table, `BOUNDARIES.md` and `scripts/check-boundaries.sh` (new `topic` leaf rule; api may import topic), `CLAUDE.md` = `AGENTS.md`, `TEST-RESULTS.md`.
- Verification: gofmt and go vet clean, go test pass, lint and build clean, boundaries ok, Playwright 7/7 passed (57.8 s).
- Committed at end of session 3 (`feat: topic list for speaking practice`).

## In progress
- `topic-list` is waiting for the user to check the Topics page by hand. Its `[api]` steps and automated `[ui]` steps pass. It stays `passes: false` until the user confirms.

## Blockers / environment
- No blockers recorded.
- `resources/lessons/Speaking part 1.pdf` is third-party. It is deliberately NOT committed and is left untracked.
- Not done yet (each comes with its feature): `ASR_MODEL` / small.en switch, `CLAUDE_SCORE_MODEL`, `DB_PATH` config.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.

## Next session: start here
1. User checks the Topics page by hand (`./init.sh`, open http://localhost:5173). Then set `topic-list` `passes: true`.
2. Build `question-audio`: Kokoro WAV for topic questions, disk cache in `data/cache`.
3. Then `topic-answer`.

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`. Stop any manually started services first (ports 8001, 8080, 5173).
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
