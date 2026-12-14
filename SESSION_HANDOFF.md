# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-14 — Session 5: reading tests (built, NOT committed; repo still public)

## State right now
- Last commit: `feat: sketch-note UI per DESIGN.md and install.sh` (session 4), on `main`.
- Reading tests (session 5) are built and uncommitted in the working tree. Source: the user's own Cambridge IELTS 1 (`resources/Books/IELTS Cambridge 1.pdf`, `resources/json/BookOne.json`). 4 Academic + 1 General Training tests, 199 questions (40/41/38/39/41).
  - Data: `scripts/convert-reading.py` (`--self-test`) builds `resources/reading/cambridge-1.json` + `img/*.png` from `cambridge-1.overrides.json` (hand-checked). `backend/cmd/reading-explain` wrote `resources/reading/cambridge-1.explain.json` (199/199 questions; cam1-ac-2 q8 has an approach but no evidence quote).
  - Backend: `internal/reading` (Load validates at startup, quotes verbatim; Grade; Band; QuestionContext), `store` table `reading_attempts`, `internal/chat/reading.go` (Locate, ExplainWrong). Reading is a boundaries leaf.
  - API: `GET /api/reading/tests`, `GET /api/reading/tests/{id}`, `GET /api/reading/img/{name}`, `POST /api/reading/tests/{id}/submit`, `GET /api/reading/attempts[?test=]`, `GET /api/reading/attempts/{id}`, `POST /api/reading/attempts/{id}/questions/{n}/explain`.
  - Frontend: "Reading" nav; `ReadingListPage`; `ReadingTestPage` (split view, 60-min timer with Exam/Practice modes, question bar, reader settings, highlights/notes in localStorage, review with Ask more and Retake).
- Feature status: the 6 new entries `reading-data`, `reading-api`, `reading-exam-ui`, `reading-annotations`, `reading-review`, `reading-explanations` are all `passes: false` (waiting for the user's [ui] checks and spot-checks). Earlier entries unchanged: `ui-design`, `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `async-answers`, `tts-prewarm` `passes: false`; `band-eval` `passes: false` (blocked by band-score).
- Verification (session 5): go vet, go test, gofmt clean; boundaries ok; lint and build clean; speech unittest OK; ruff clean. Full Playwright 17/18: `conversation.spec` timed out on its first `page.goto` (cold start), passed when rerun alone; `reading.spec.ts` 4/4. Screenshots at 375px and 1280px: no horizontal scroll; reader presets at least 6.3:1 text contrast. Recorded in `docs/TEST-RESULTS.md`.
- Docs updated: `CLAUDE.md` = `AGENTS.md`, `docs/DESIGN.md` (reader presets are the one exception to light-only), `docs/ARCHITECTURE.md`, `docs/BOUNDARIES.md`.

## In progress
- Nothing half-done in code.
- Reading work is ready to commit, but commit is on hold (see Blockers).

## Blockers / environment
- COPYRIGHT HOLD: GitHub repo `faster24/ielts-tutor` is still PUBLIC (2026-12-14). The book content (`resources/Books`, `resources/json`, `resources/reading/*`, and the copied question text in the overrides) is Cambridge copyright. Nothing may be committed or pushed until the user confirms the repo is private.
- Scraping ieltsfreepractice.com was declined (site terms forbid it; copyright). Reading data comes only from the user's own book.
- Known gaps: some leftover OCR typos may remain in passages (spot-check against the book); Ask more not yet clicked in the UI.
- `resources/lessons/Speaking part 1.pdf` is the user's third-party file. Deliberately NOT committed and left untracked.
- `data/speak.db` has 2 test sessions (hometown, ids 2–3) from an earlier E2E run that reused a manually started stack. Not deleted; waiting for the user's decision.
- ASR on CPU is about the answer length with `small.en` (accepted by the user; shown as progress in the UI).
- `install.sh` is tested on Linux only.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.
- `scripts/eval.sh band` needs the logged-in `claude` CLI (sonnet), about 24 calls per run.

## Next session: start here
1. Blocks commit: the user makes `faster24/ielts-tutor` private and confirms. Then commit `feat: reading tests` (all reading work, uncommitted). Consider git-ignoring `resources/Books`. Do not push before the confirmation.
2. User [ui] check of reading at 375px and 1280px (start screen, exam, timer hide, settings presets, question bar, highlights and notes, review, incorrect list evidence); click Ask more once; spot-check passages and explanations against the book. Set `passes: true` for the six `reading-*` entries where confirmed.
3. User checks `ui-design` on each screen at 375px and 1280px: nav, Free talk (empty, recording, messages), topic list and past tests, topic detail, session question and timer, finishing and scoring skeleton, report; keyboard focus visible. Set `passes: true` only if confirmed.
4. User manual UI check of the topic features with a real microphone (`question-audio`, `topic-answer`, `follow-up`, `async-answers`, `tts-prewarm`, `band-score`, `session-history`; then `band-eval` after `band-score`).
5. Decide on `distil-small.en` after testing real learner recordings (`ASR_MODEL` env). No default change until then.
6. User decides about the 2 test sessions in `data/speak.db` (ids 2–3).
7. Later: more topics; human-labelled band accuracy; Phase 3 phrase practice (`lesson-list`, …); user records 30 clips for `eval-dataset`.

## Gotchas
- Do not commit or push resources/Books, resources/json, resources/reading or the reading overrides while the repo is public (copyright).
- `conversation.spec` can time out on its first `page.goto` after a cold start; rerun it alone.
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`, and `reuseExistingServer: true` means it reuses servers already running. Stop any manually started `./init.sh` first (ports 8001, 8080, 5173), or E2E tests the old Go build.
- A manually started `./init.sh` that Playwright reuses still uses `data/speak.db`, not `data/e2e.db`. Stop it before E2E.
- `go run` leaves a child binary at `~/.cache/go-build/.../server` that keeps holding :8080. Kill that too.
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail (includes Ask more and reading-explain).
- `scripts/eval.sh band` calls the real Claude CLI (sonnet), about 24 calls per run. Run it after changing the scoring prompt, `CLAUDE_SCORE_MODEL` or `internal/score`.
- No raw hex colours outside `:root` in `frontend/src/index.css`. Use tokens and lucide icons (see `docs/DESIGN.md`). Reader presets are the one documented exception to light-only.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
