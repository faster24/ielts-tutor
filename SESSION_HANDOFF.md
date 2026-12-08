# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 3, band-eval built (topic-practice plan complete; committed, waiting for user UI checks)

## State right now
- MVP voice conversation still works (session 2): `/api/talk`, `ConversationPage`, `speech/` service.
- Topic practice plan: `docs/plans/topic-practice.md`. All planned features are built. Decisions:
  - IELTS Part 1-style examiner with an estimated band. The PRODUCT.md non-goal is reversed.
  - Questions scripted from `resources/topics/*.json` (10 topics written by us, no PDF model answers).
  - Short answer (<15 words or <6 s) gets one haiku follow-up.
  - Results shown only at the end.
  - Hybrid scoring: Go `internal/score` features + Claude sonnet (`CLAUDE_SCORE_MODEL`) bands FC/LR/GRA/P; Go rounds the overall band. Criterion bands are whole numbers.
  - Answers up to 40 s. Sessions stored in SQLite, no audio.
  - Eval gate: ordering + 3x consistency.
- `topic-list`: passes:true (user checked the Topics page by hand).
- `question-audio`: built and committed (`dfc5ffc`), passes:false. Waits for the user's play-button check. `GET /api/topics/{id}/questions/{qid}/audio`, disk cache in `CACHE_DIR`.
- `topic-answer`: built and committed (`641dc38`), passes:false. Waits for the user's manual session-UI check.
  - Speech: `speech/engines.py` reads `ASR_MODEL` (default `small.en`). The server logs `asr_model` at startup.
  - Go: pure leaf `backend/internal/score`. `FromWords` gives words, spanS, wpm, longPauses (>1 s), meanPauseS, meanConfidence, lowConfidence (<0.5). `Short()` is true for <15 words or <6 s.
  - Go: `POST /api/topics/{id}/answers` in `backend/internal/api/topics.go`. Multipart `qid` + `audio`, 2 MB cap. Returns 400/404/413/415/422/502.
  - Frontend: `useRecorder(onDone, maxMs)` + `cancel()`. `pages/TopicSessionPage.tsx` (examiner flow, transcripts listed at the end).
- `follow-up`: built, passes:false. Waits for the user's UI check. Committed: `feat: examiner follow-up on short answers` (`34f180f`).
  - Go: `backend/internal/chat` has a shared `ask()` helper with the same locked-down flags (no tools, `--setting-sources ""`, `--strict-mcp-config`, no session persistence). Reply and `FollowUp(ctx, question, answer)` both use it. FollowUp: IELTS examiner prompt, `<candidate>` tags, first line only, quotes trimmed, ≤200 chars.
  - Go: `POST /api/topics/{id}/answers` returns `followUp {text, audio (base64 WAV), audioType}` for a short answer to a main question. Best effort: a Claude or TTS failure is logged as a warning and the answer still returns 200 without a follow-up. Answers sent with form `followUp=1` never get another one.
  - Frontend: `TopicSessionPage` speaks the follow-up, shows a "· follow-up" label, records the answer with followUp=1, then moves on. Repeat question replays the follow-up. The end list shows each answer with its question (main or follow-up).
  - Example follow-up: "Where did you grow up in your hometown?"
- `band-score`: built, passes:false. Waits for the user's report UI check. Committed: `feat: band score report for topic tests` (`dca8251`).
  - Go: `internal/score/band.go` `Overall(fc, lr, gra, p)` (IELTS rounding) and `ValidBand`. `internal/chat/score.go` `Score(ctx, answers)` with ScoreModel (`CLAUDE_SCORE_MODEL`, default sonnet); strict JSON via `ParseAssessment`, one retry on a bad reply.
  - Go: `POST /api/topics/{id}/score` in `backend/internal/api/score.go`. Returns Report {topicId, topicTitle, overall, criteria, answers, disclaimer}. 400/404/502.
  - Frontend: `scoreSession` in `api/topics.ts`; `pages/ReportPage.tsx`; `TopicSessionPage` shows a scoring step, then the report ("Score again" on failure).
  - Example: 3 authored B1 answers → FC 5, LR 5, GRA 5, P 6, overall 5.5, in 7–9 s with sonnet.
- `session-history`: built, passes:false. Waits for the user's check of the list and reopen flow. Committed: `feat: save topic tests and show past bands` (`1081d42`).
  - New dependency `modernc.org/sqlite`, the only Go dependency planned in CLAUDE.md.
  - Go: new leaf `backend/internal/store`. `Open(path)` (WAL, busy_timeout, one connection), table `sessions(id, topic_id, overall, created_at, report_json)`. No audio stored.
  - Go: config `DB_PATH` (default `../data/speak.db`). The score handler saves the report best effort (failure logged, report still returned with sessionId 0).
  - Go: `GET /api/sessions` (max 200, newest first, with topicTitle) and `GET /api/sessions/{id}` (saved report; 404) in `backend/internal/api/sessions.go`.
  - Frontend: `TopicListPage` shows "Last band N" per topic and a "Past tests" list (latest 10) that reopens a saved report in `ReportPage`.
  - E2E: Playwright uses `DB_PATH=../data/e2e.db`.
- `band-eval`: built, all [eval] steps pass, passes:false because `blocked_by` band-score is not passing yet. Committed: `feat: band scorer eval gate`.
  - `eval/topic-fixtures`: 8 authored answer sets (hometown and daily-routine × target bands 4/5.5/7/8.5, 5 answers each, speaking measures matching the level).
  - `backend/cmd/evalband` scores each fixture 3x through the real score handler and Claude scorer in-process (no servers, nothing saved; 4 in parallel). Gates: ordering (per topic, mean overall rises with the target) and consistency (spread ≤ 0.5). Report: `eval/reports/<date>-band.json`. `scripts/eval.sh band` wraps it and exits non-zero on failure. The gate logic is unit-tested.
  - Result (`eval/reports/2026-12-08-band.json`): ordering PASS, consistency PASS, mean |error| vs target 0.40. The scorer is slightly harsh at the ends (4 → ~3.4, 8.5 → 8.0) and close in the middle. About 1 min per run.
  - Issue: one run had a single 502 (one of 24 calls failed twice). It could not be reproduced in 8 retries. Fix: `chat.Score` now also retries a failed CLI call once (unit test), and evalband logs scorer warnings to stderr.
  - Docs: `docs/TEST.md` has "Tier 2a — band scorer eval"; `CLAUDE.md` = `AGENTS.md` list `scripts/eval.sh band` and `eval/topic-fixtures`; `docs/TEST-RESULTS.md` has the table.
- Verification (session-history): go vet and go test pass. Lint and build clean. Boundaries ok. Playwright 12/12 passed (3.9 min). E2E sessions: off-topic fake-mic test → band 3.5; authored B1 answers → 5.0.
- ASR speed problem: on this machine `small.en` takes 15–18 s for an 18.5 s answer. `base.en` takes ~8 s. Beam size and threads barely matter. Details in `docs/TEST-RESULTS.md`.

## In progress
- Nothing half-done in code.
- `question-audio`, `topic-answer`, `follow-up`, `band-score` and `session-history` stay `passes: false` until the user checks them by hand. Each waits ONLY for that manual UI check; all automated steps pass.
- `band-eval` stays `passes: false` until `band-score` passes (blocked_by).

## Blockers / environment
- ASR on CPU ≈ answer length with `small.en` (accepted by the user; shown as progress in the UI).
- `resources/lessons/Speaking part 1.pdf` is third-party. It is deliberately NOT committed and is left untracked.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.
- `scripts/eval.sh band` needs the logged-in `claude` CLI (sonnet), about 24 calls per run.

## Next session: start here
1. User does the manual UI check: `./init.sh`, open http://localhost:5173, Topics → Start test, answer everything, see the report, return to the list (last band + Past tests). Then set `passes: true` for `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, and `band-eval` (after `band-score`).
2. Test with a real microphone and real speech (only the fake mic so far).
3. Later: more topics (19 remaining from the PDF list, our own wording); human-labelled band accuracy; Phase 3 phrase practice (`lesson-list`, …); the user records 30 clips for `eval-dataset`.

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
