# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 3, continued (question audio + topic-list passes)

## State right now
- MVP voice conversation still works (session 2): `/api/talk`, `ConversationPage`, `speech/` service.
- Topic practice plan: `docs/plans/topic-practice.md`. Decisions:
  - IELTS Part 1-style examiner with an estimated band. The PRODUCT.md non-goal is reversed.
  - Questions scripted from `resources/topics/*.json` (10 topics written by us, no PDF model answers).
  - Short answer (<15 words or <6 s) gets one haiku follow-up.
  - Results shown only at the end.
  - Hybrid scoring: Go `internal/score` features + Claude sonnet (`CLAUDE_SCORE_MODEL`) bands FC/LR/GRA/P; Go rounds the overall band.
  - Answers up to 40 s. ASR `small.en` via `ASR_MODEL`.
  - Sessions stored in SQLite, no audio.
  - Eval gate: ordering + 3x consistency.
- `topic-list`: passes:true (user checked the Topics page by hand). Built in `backend/internal/topic`, `backend/internal/api/topics.go`, `frontend/src/pages/TopicListPage.tsx`, `frontend/src/api/topics.ts`, `frontend/e2e/topics.spec.ts`, and 10 JSON files in `resources/topics/`.
- `question-audio` built, passes:false (waiting for the user's play-button check):
  - `GET /api/topics/{id}/questions/{qid}/audio` in `backend/internal/api/topics.go`.
  - Go owns the disk cache in `CACHE_DIR` (new env, default `../data/cache`). Key: sha256("kokoro-v1|af_heart|"+text). Bump `ttsCacheVersion` when voice or model changes.
  - Write goes to a temp file, then rename. Cache is best effort.
  - 404 for unknown topic or question; 502 on TTS error.
  - Frontend: ▶ Play button per question on the topic detail (`TopicListPage`), `questionAudioUrl` in `api/topics.ts`.
  - Tests: unit `TestQuestionAudioCaches`; e2e in `topics.spec.ts`.
- `docs/BOUNDARIES.md` planned row for `tts-synthesize` updated: Go api owns the cache; speech writes nothing.
- The "Repeat question" UI step moved to `topic-answer` (session page).
- Verification (this round): go vet and go test pass; lint and build clean; boundaries ok; Playwright 9/9 passed (50.4 s).
  - Cold question synthesis ~2 s; cached 8–12 ms.
  - One test bug fixed (it read duration before `loadedmetadata`).
- Not committed yet. Planned commit: `feat: cached question audio for topics`.

## In progress
- `question-audio` waits for the user to click the play buttons by hand. All `[api]` steps and automated `[ui]` steps pass. It stays `passes: false` until the user confirms.

## Blockers / environment
- No blockers recorded.
- `resources/lessons/Speaking part 1.pdf` is third-party. It is deliberately NOT committed and is left untracked.
- Not done yet (each comes with its feature): `ASR_MODEL` / small.en switch, `CLAUDE_SCORE_MODEL`, `DB_PATH` config.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.

## Next session: start here
1. User clicks the question play buttons (`./init.sh`, open http://localhost:5173, Topics page). If OK, set `question-audio` `passes: true`.
2. Build `topic-answer`: `POST /api/topics/{id}/answers`, 40 s recording, `ASR_MODEL=small.en`, `internal/score` features, session page (Repeat question / timer / Done).
3. Then `follow-up`, `band-score`, `session-history`, `band-eval` (per `feature-lists.json`).

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`, and `reuseExistingServer: true` means it reuses servers already running. Stop any manually started `./init.sh` first (ports 8001, 8080, 5173), or E2E tests the old Go build.
- `go run` leaves a child binary at `~/.cache/go-build/.../server` that keeps holding :8080. Kill that too.
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
