# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 3, background answers + scripted follow-ups (committed as `feat: background answer transcription with scripted follow-ups`; user checks pending)

## State right now
- MVP voice conversation still works (session 2): `/api/talk`, `ConversationPage`, `speech/` service.
- Topic practice plan: `docs/plans/topic-practice.md`. All planned features are built. Decisions:
  - IELTS Part 1-style examiner with an estimated band. The PRODUCT.md non-goal is reversed.
  - Questions scripted from `resources/topics/*.json` (10 topics written by us, no PDF model answers).
  - Follow-up is scripted (2026-12-08): a main answer recorded for < 8 s gets one fixed line, rotating. No Claude call, no transcript.
  - Answer transcription runs in the background in the browser; the examiner moves on at once. Failed uploads are re-asked at the end (Answer again / Skip).
  - Results shown only at the end.
  - Hybrid scoring: Go `internal/score` features + Claude sonnet (`CLAUDE_SCORE_MODEL`) bands FC/LR/GRA/P; Go rounds the overall band. Criterion bands are whole numbers.
  - Answers up to 40 s. Sessions stored in SQLite, no audio.
  - Eval gate: ordering + 3x consistency.
- Bug fixed this session: `cmd/server/main.go` did not pass the score model, so `/score` used haiku since `dca8251`. Now `chat.New(bin, model, scoreModel)` takes it as a required argument. Earlier E2E band numbers were haiku; the band eval was unaffected.
- Backend (this session): `chat.FollowUp`, the Claude follow-up in `/answers` and `score.Short` are removed. Added `GET /api/followups` and `GET /api/followups/{n}/audio` (cached via `cachedSynth`, shared `serveSpeech` helper). `api.Prewarm` caches every question and follow-up line in a background goroutine at API startup and logs `tts prewarm done`.
- Frontend (this session): `TopicSessionPage` rewritten around answer "slots" (uploads kept in insertion order; phases: finishing "Listening back to your answers… N left", then review of failed answers). `api/topics.ts` gained `listFollowUps` and `followUpAudioUrl`.
- Feature status: `topic-list` passes:true. `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `async-answers`, `tts-prewarm` are passes:false, waiting for the user's manual check. `band-eval` is passes:false (blocked by band-score).
- Verification (this session): go vet and go test pass; lint and build clean; boundaries ok. Playwright `topics.spec.ts` 9/9 (3.5 min). Session test with 10 answers plus scoring: 94 s (was 2.7 min); next prompt within 3 s of Done. Failure path (forced 422 → review → Answer again → report) passes.
- ASR speed problem: on this machine `small.en` takes 15–18 s for an 18.5 s answer. Details in `docs/TEST-RESULTS.md`.

## In progress
- Benchmark of `distil-small.en` is running. Its result will be recorded in a separate commit.
- Nothing else half-done in code.
- All feature entries listed above stay `passes: false` until the user checks them by hand.

## Blockers / environment
- ASR on CPU ≈ answer length with `small.en` (accepted by the user; shown as progress in the UI).
- `data/speak.db` has 2 test sessions (hometown, ids 2–3) written by an earlier E2E run that reused a manually started stack. Not deleted; waiting for the user's decision.
- `resources/lessons/Speaking part 1.pdf` is third-party. It is deliberately NOT committed and is left untracked.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.
- `scripts/eval.sh band` needs the logged-in `claude` CLI (sonnet), about 24 calls per run.

## Next session: start here
1. Read the `distil-small.en` benchmark result (separate commit) and decide on `ASR_MODEL`.
2. User manual UI check of all topic features with a real microphone: `./init.sh`, open http://localhost:5173, Topics → Start test. Check question audio, answer recording and timer, scripted follow-ups (< 8 s answers), background finishing, Answer again / Skip, the report, and Past tests. Then set `passes: true` for each feature the user confirms (`question-audio`, `topic-answer`, `follow-up`, `async-answers`, `tts-prewarm`, `band-score`, `session-history`, and `band-eval` after `band-score`).
3. User decides about the 2 test sessions in `data/speak.db` (ids 2–3).
4. Later: more topics (19 remaining from the PDF list, our own wording); human-labelled band accuracy; Phase 3 phrase practice (`lesson-list`, …); the user records 30 clips for `eval-dataset`.

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`, and `reuseExistingServer: true` means it reuses servers already running. Stop any manually started `./init.sh` first (ports 8001, 8080, 5173), or E2E tests the old Go build.
- A manually started `./init.sh` that Playwright reuses still uses `data/speak.db`, not `data/e2e.db`. Stop it before E2E.
- `go run` leaves a child binary at `~/.cache/go-build/.../server` that keeps holding :8080. Kill that too.
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `scripts/eval.sh band` calls the real Claude CLI (sonnet), about 24 calls per run. Run it after changing the scoring prompt, `CLAUDE_SCORE_MODEL` or `internal/score`.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
