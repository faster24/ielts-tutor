# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 3, continued (topic-answer built, not committed)

## State right now
- MVP voice conversation still works (session 2): `/api/talk`, `ConversationPage`, `speech/` service.
- Topic practice plan: `docs/plans/topic-practice.md`. Decisions:
  - IELTS Part 1-style examiner with an estimated band. The PRODUCT.md non-goal is reversed.
  - Questions scripted from `resources/topics/*.json` (10 topics written by us, no PDF model answers).
  - Short answer (<15 words or <6 s) gets one haiku follow-up.
  - Results shown only at the end.
  - Hybrid scoring: Go `internal/score` features + Claude sonnet (`CLAUDE_SCORE_MODEL`) bands FC/LR/GRA/P; Go rounds the overall band.
  - Answers up to 40 s. Sessions stored in SQLite, no audio.
  - Eval gate: ordering + 3x consistency.
- `topic-list`: passes:true (user checked the Topics page by hand).
- `question-audio`: built and committed (`dfc5ffc`), passes:false. Waits for the user's play-button check. `GET /api/topics/{id}/questions/{qid}/audio`, disk cache in `CACHE_DIR`.
- `topic-answer` built, passes:false (waits for the user's manual session-UI check). Committed (`feat: topic test session with answer transcription`).
  - Speech: `speech/engines.py` reads `ASR_MODEL` (default `small.en`). The server logs `asr_model` at startup.
  - Go: new pure leaf `backend/internal/score`. `FromWords` gives words, spanS, wpm, longPauses (>1 s), meanPauseS, meanConfidence, lowConfidence (<0.5). `Short()` is true for <15 words or <6 s. Boundary rule added to `scripts/check-boundaries.sh` and `docs/BOUNDARIES.md`.
  - Go: `POST /api/topics/{id}/answers` in `backend/internal/api/topics.go`. Multipart `qid` + `audio`, 2 MB cap, up to 42 s server-side for a 40 s recorder. Returns 400/404/413/415/422/502.
  - `talk.go` upload validation moved into shared `readAudio` and `transcribe` helpers.
  - Frontend: `useRecorder(onDone, maxMs)` + `cancel()`. New `pages/TopicSessionPage.tsx` (examiner flow: Start test → question audio → auto-record with 40 s timer → Done / Repeat question → upload → next; transcripts listed at the end). "Start test" button on the topic detail.
- Verification (this round): go vet and go test, Python tests and ruff, lint, build, boundaries all green. Playwright 11/11 passed (2.0 min).
- ASR speed problem: on this machine `small.en` takes 15–18 s for an 18.5 s answer. `base.en` takes ~8 s. Beam size and threads barely matter. Details in `docs/TEST-RESULTS.md`.

## In progress
- Nothing half-done. User decided: keep waiting after each answer with a progress message (no background upload), keep `small.en`. The follow-up rule keeps both checks.
- `topic-answer` and `question-audio` each stay `passes: false` until the user checks them by hand.

## Blockers / environment
- ASR on CPU ≈ answer length with `small.en` (accepted by the user; shown as progress in the UI).
- `resources/lessons/Speaking part 1.pdf` is third-party. It is deliberately NOT committed and is left untracked.
- Not done yet (each comes with its feature): `CLAUDE_SCORE_MODEL`, `DB_PATH` config.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.

## Next session: start here
1. User checks by hand: `./init.sh`, open http://localhost:5173. Topics page play buttons (`question-audio`), then "Start test" session flow (`topic-answer`). Set `passes: true` only after the user confirms.
2. Record progress and commit after each feature.
3. Then `follow-up`, `band-score`, `session-history`, `band-eval` (per `feature-lists.json` and `docs/plans/topic-practice.md`).

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`, and `reuseExistingServer: true` means it reuses servers already running. Stop any manually started `./init.sh` first (ports 8001, 8080, 5173), or E2E tests the old Go build.
- `go run` leaves a child binary at `~/.cache/go-build/.../server` that keeps holding :8080. Kill that too.
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
