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

### 2026-12-08 — Session 3: topic practice plan + topic-list
- Planned topic speaking practice with the user (grill-me), written to `docs/plans/topic-practice.md`. Decisions: IELTS Part 1-style examiner with estimated band (PRODUCT.md non-goal reversed); questions scripted from `resources/topics/*.json`; short answer (<15 words or <6 s) gets one haiku follow-up; results shown at end only; hybrid scoring (Go `internal/score` features + Claude sonnet `CLAUDE_SCORE_MODEL` bands FC/LR/GRA/P, Go rounds overall); answers up to 40 s; ASR small.en via `ASR_MODEL`; sessions in SQLite without audio; 10 self-written topics; eval gate = ordering + 3x consistency. Topic practice is Phase 2; phrase-repeat moved to Phase 3.
- Built `topic-list`: `backend/internal/topic` (loader, validation, tests); `GET /api/topics` and `/api/topics/{id}` (`backend/internal/api/topics.go`), wired in `cmd/server/main.go` (fail fast). Frontend: nav in `App.tsx` (Free talk / Topics), `pages/TopicListPage.tsx`, `api/topics.ts`, `e2e/topics.spec.ts`. 10 topic JSONs in `resources/topics/`.
- `feature-lists.json`: 7 new entries (`topic-list`, `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `band-eval`), all `passes: false`. `topic-list` waits for the user's manual Topics page check.
- Docs: `PRODUCT.md` (Phase 2, Phase 3 rename, non-goal reversed), `ARCHITECTURE.md` API table, `BOUNDARIES.md` + `scripts/check-boundaries.sh` (new `topic` leaf rule; api may import topic), `CLAUDE.md` = `AGENTS.md`, `TEST-RESULTS.md`.
- Verification: gofmt and go vet clean, go test pass, lint and build clean, boundaries ok, Playwright 7/7 passed (57.8 s).
- `resources/lessons/Speaking part 1.pdf` is third-party; deliberately not committed (left untracked).
- Committed: `feat: topic list for speaking practice`. Not done yet: `ASR_MODEL` small.en switch, `CLAUDE_SCORE_MODEL`, `DB_PATH` (each comes with its feature).
- User checked the Topics page by hand, so `topic-list` is now `passes: true`.
- Built `question-audio`: `GET /api/topics/{id}/questions/{qid}/audio` in `backend/internal/api/topics.go`. Go owns the disk cache in `CACHE_DIR` (new env, default `../data/cache`), key sha256("kokoro-v1|af_heart|"+text); bump `ttsCacheVersion` when voice or model changes. Write to temp file, then rename; cache is best effort. 404 unknown topic or question; 502 on TTS error. Frontend: ▶ Play per question (`TopicListPage`), `questionAudioUrl` in `api/topics.ts`. Unit `TestQuestionAudioCaches`; e2e in `topics.spec.ts`.
- `BOUNDARIES.md` planned row for `tts-synthesize` updated: Go api owns the cache, speech writes nothing. "Repeat question" UI step moved to `topic-answer`.
- Verification: go vet and go test pass; lint and build clean; boundaries ok; Playwright 9/9 passed (50.4 s). Cold question synthesis ~2 s, cached 8–12 ms. Fixed one test bug (read duration before `loadedmetadata`).
- `question-audio` stays `passes: false` until the user clicks the play buttons by hand. Committed: `feat: cached question audio for topics`.
- New gotcha: Playwright reuses running servers (`reuseExistingServer: true`). Stop a manual `./init.sh` before E2E. `go run` leaves a child binary (`~/.cache/go-build/.../server`) holding :8080; kill it too.

### 2026-12-08 — Session 3: topic-answer
- Built `topic-answer`. Speech: `speech/engines.py` reads `ASR_MODEL` (default `small.en`); the server logs `asr_model` at startup.
- Go: new pure leaf `backend/internal/score` (`FromWords`: words, spanS, wpm, longPauses >1 s, meanPauseS, meanConfidence, lowConfidence <0.5; `Short()`: <15 words or <6 s). Boundary rule added to `scripts/check-boundaries.sh` and `docs/BOUNDARIES.md`.
- Go: `POST /api/topics/{id}/answers` in `backend/internal/api/topics.go` (multipart `qid` + `audio`, 2 MB cap, up to 42 s server-side for a 40 s recorder; 400/404/413/415/422/502). Upload validation in `talk.go` moved into shared `readAudio` and `transcribe` helpers.
- Frontend: `useRecorder(onDone, maxMs)` + `cancel()`. New `pages/TopicSessionPage.tsx` (examiner flow: Start test → question audio → auto-record with 40 s timer → Done / Repeat question → upload → next; transcripts listed at the end). "Start test" on the topic detail.
- Verification: go vet and go test, Python tests + ruff, lint, build, boundaries all green. Playwright 11/11 passed (2.0 min).
- ASR speed problem: on this machine `small.en` takes 15–18 s for an 18.5 s answer (`base.en` ~8 s; beam size and threads barely matter). Details in `docs/TEST-RESULTS.md`. User decided (2026-12-08): keep waiting between questions and show progress ("Listening back to your answer… N s (usually about M s)", estimate = answer length); keep `small.en`. The follow-up rule keeps both checks (<15 words or <6 s).
- `topic-answer` stays `passes: false` until the user checks the session UI by hand. `question-audio` also still waits for the user's play-button check.
- Committed: `feat: topic test session with answer transcription`. Topics spec 6/6 re-run after the progress message was added.

### 2026-12-08 — Session 3: follow-up
- Built `follow-up`. `backend/internal/chat`: shared `ask()` helper (same locked-down flags: no tools, `--setting-sources ""`, `--strict-mcp-config`, no session persistence) now serves Reply and the new `FollowUp(ctx, question, answer)`. FollowUp: IELTS examiner prompt, `<candidate>` tags, first line only, quotes trimmed, ≤200 chars.
- `backend/internal/api/topics.go`: a short answer (`score.Short`) to a main question gets `followUp {text, audio (base64 WAV), audioType}` in the answer response. Best effort: a Claude or TTS failure is logged as a warning and the answer still returns 200 without a follow-up. Answers sent with form `followUp=1` never get another one.
- Frontend: `TopicSessionPage` speaks the follow-up, shows a "· follow-up" label, records the answer with followUp=1, then moves to the next question. Repeat question replays the follow-up. The end list shows each answer with its question (main or follow-up).
- Verification: go vet and go test pass (`TestAnswerFollowUp` 5 cases, chat `TestFollowUp`); lint and build clean; boundaries ok; Playwright `topics.spec.ts` 6/6 (2.6 min). The session test now runs 5 questions + 5 follow-ups because the 11-word fixture is "short".
- Example follow-up: "Where did you grow up in your hometown?"
- `follow-up` stays `passes: false` until the user checks the UI by hand (like `question-audio` and `topic-answer`).
- Committed: `feat: examiner follow-up on short answers`.

### 2026-12-08 — Session 3: band-score
- Built `band-score`. `backend/internal/score/band.go`: `Overall(fc, lr, gra, p)` uses IELTS rounding (mean truncated to a quarter; .25 → .5, .75 → next whole); `ValidBand`.
- `backend/internal/chat/score.go`: `Score(ctx, answers)` with ScoreModel (`CLAUDE_SCORE_MODEL`, default sonnet; config and main wiring), examiner prompt with band descriptors, Pronunciation judged only from the measures. Reply must be strict JSON; `ParseAssessment` validates whole bands 0–9, non-empty reasons and the answer count. A bad reply is retried once.
- `backend/internal/api/score.go`: `POST /api/topics/{id}/score`. Validates 1–20 answers, known qids, transcripts of 1–2000 chars and follow-up question ≤200 chars; main question text comes from the topic file. Returns Report {topicId, topicTitle, overall, criteria[{key, name, band, reason}], answers[{…, notes, better}], disclaimer}. 400/404/502.
- Frontend: `scoreSession` in `api/topics.ts`; `pages/ReportPage.tsx` (overall band, 4 criteria with reasons, every answer with a tip and a stronger answer, "Estimated band, not an official IELTS score"). `TopicSessionPage`: after the last answer, a scoring step ("The examiner is scoring your test… N s"), then the report. On failure it shows "Score again".
- Decision (`docs/plans/topic-practice.md`): criterion bands are whole numbers, as IELTS examiners give them, replacing the 0.5 steps first planned.
- Verification: go vet and go test pass; lint and build clean; boundaries ok; Playwright 12/12 passed (3.9 min). Example: 3 authored B1 answers → FC 5, LR 5, GRA 5, P 6, overall 5.5, in 7–9 s with sonnet.
- `band-score` stays `passes: false` until the user checks the report UI by hand (like `question-audio`, `topic-answer`, `follow-up`).
- Committed: `feat: band score report for topic tests`.

### 2026-12-08 — Session 3: session-history
- Built `session-history`. New dependency `modernc.org/sqlite` (the only Go dependency planned in CLAUDE.md).
- `backend/internal/store` (new leaf): `Open(path)` creates the folder, uses WAL and busy_timeout, one connection. Table `sessions(id, topic_id, overall, created_at, report_json)`. `SaveSession` rejects invalid JSON; `Sessions(limit)` is newest first without reports; `Session(id)` returns the full report. No audio is stored.
- Config `DB_PATH` (default `../data/speak.db`); main opens it and fails fast. The score handler saves the report best effort: a failure is logged and the report is still returned with sessionId 0.
- `backend/internal/api/sessions.go`: `GET /api/sessions` (`{id, topicId, topicTitle, overall, createdAt}`, max 200) and `GET /api/sessions/{id}` (saved report; 404).
- Boundaries: store rule added; api may import store; a new check in `scripts/check-boundaries.sh` means only `internal/store` may import `database/sql` or `modernc.org/sqlite` (`docs/BOUNDARIES.md` updated).
- Frontend: `TopicListPage` shows "Last band N" per topic and a "Past tests" list (latest 10) that reopens a saved report in `ReportPage`. It refreshes after leaving a test.
- Playwright `webServer` now runs `DB_PATH=../data/e2e.db ./init.sh`, so test runs never write to the learner's `data/speak.db`.
- New gotcha: a manually started `./init.sh` that Playwright reuses still uses `data/speak.db`.
- Verification: go vet and go test pass; lint and build clean; boundaries ok; Playwright 12/12 passed (3.9 min). E2E sessions: off-topic fake-mic test → band 3.5; authored B1 answers → 5.0.
- `session-history` stays `passes: false` until the user checks it by hand (like `question-audio`, `topic-answer`, `follow-up`, `band-score`).
- Committed: `feat: save topic tests and show past bands`.

### 2026-12-08 — Session 3: band-eval
- Built `band-eval`. `eval/topic-fixtures`: 8 authored answer sets (hometown and daily-routine × target bands 4/5.5/7/8.5, 5 answers each, speaking measures matching the level).
- `backend/cmd/evalband`: scores each fixture 3x through the real score handler and Claude scorer in-process (no servers, nothing saved; 4 in parallel). Gates: ordering (per topic, mean overall rises with the target) and consistency (spread ≤ 0.5). Report: `eval/reports/<date>-band.json`. `scripts/eval.sh band` wraps it and exits non-zero on failure. Gate logic is unit-tested.
- Result (`eval/reports/2026-12-08-band.json`): ordering PASS, consistency PASS, mean |error| vs target 0.40. The scorer is slightly harsh at the ends (4 → ~3.4, 8.5 → 8.0) and close in the middle. About 1 min per run.
- Issue: one run had a single 502 (one of 24 calls failed twice). Not reproduced in 8 retries. Fix: `chat.Score` now also retries a failed CLI call once (unit test); evalband logs scorer warnings to stderr.
- Docs: `docs/TEST.md` has "Tier 2a — band scorer eval"; `CLAUDE.md` = `AGENTS.md` list `eval.sh band` and `eval/topic-fixtures`; `docs/TEST-RESULTS.md` has the table.
- New gotcha: `scripts/eval.sh band` calls the real Claude CLI (sonnet), about 24 calls per run. Run it after changing the scoring prompt, `CLAUDE_SCORE_MODEL` or `internal/score`.
- `band-eval`'s [eval] steps all pass, but it stays `passes: false` because `blocked_by` band-score is not passing yet (waits for the user's UI check).
- Feature status: `topic-list` true; `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history` false (each waits ONLY for the user's manual UI check; all automated steps pass); `band-eval` false (blocked by band-score).
- Committed: `feat: band scorer eval gate`.

### 2026-12-08 — Session 3: background answers + scripted follow-ups
- Second grill-me with the user (decisions in `docs/plans/topic-practice.md`, dated 2026-12-08). Answer transcription now runs in the background in the browser; the examiner moves on at once.
- Follow-ups are scripted: a main answer recorded for < 8 s (browser-measured) gets one fixed line, rotating ("Why is that?", "Can you tell me a bit more about that?", "Why do you think so?"). No Claude call and no transcript. Failed uploads are re-asked at the end (Answer again / Skip).
- Backend: removed `chat.FollowUp`, the Claude follow-up in `/answers` and `score.Short`. Added `GET /api/followups` and `GET /api/followups/{n}/audio` (cached via `cachedSynth`; shared `serveSpeech` helper). Added `api.Prewarm` (caches every question and follow-up line), run as a background goroutine at API startup; logs `tts prewarm done`.
- BUG FIXED: `cmd/server/main.go` never passed the score model to the chat client, so `/score` used haiku, not sonnet, since `dca8251`. Earlier E2E band numbers were haiku. The band eval was unaffected. `chat.New(bin, model, scoreModel)` now takes it as a required argument.
- Frontend: `TopicSessionPage` rewritten around answer "slots". Uploads go into state in insertion order; phases are finishing ("Listening back to your answers… N left") and review (failed answers). `api/topics.ts` gained `listFollowUps` and `followUpAudioUrl`.
- `feature-lists.json`: follow-up description and steps updated (scripted); new entries `async-answers` and `tts-prewarm` (both `passes: false`, waiting for the user's check).
- Optimizations chosen: prewarm the TTS cache; benchmark `distil-small.en` (running now; recorded separately).
- Verification: go vet and go test pass; lint and build clean; boundaries ok. Playwright `topics.spec.ts` 9/9 (3.5 min) after fixing test selectors (saved "Past tests" buttons clashed with topic names). The session test with 10 answers plus scoring takes 94 s (was 2.7 min); the next prompt arrives within 3 s of Done. The failure path (forced 422 → review → Answer again → report) passes.
- Note: one earlier test run reused the user's manually started stack and wrote 2 test sessions (hometown, ids 2–3) to `data/speak.db`. Not deleted; waiting for the user's decision.
- Committed: `feat: background answer transcription with scripted follow-ups`

### 2026-12-08 — Session 4: ui-design, install script, ASR benchmark
- Built `ui-design`. Whole frontend restyled to the hand-drawn sketch-note look in `docs/DESIGN.md`. Tokens in `frontend/src/index.css` `:root` (no raw hex outside `:root`); notebook-paper background; fonts self-hosted via @fontsource (Patrick Hand, Kalam, JetBrains Mono); lucide-react icons replace ▶ and ← glyphs; speech-bubble messages (learner = yellow sticky note); red Talk button, blue pulsing ring while recording; taped question card; circled overall band; sticky-note "stronger answer"; skeleton shimmer while finishing or scoring; empty state on Free talk; `prefers-reduced-motion` respected. Topic detail: Start test moved below the question list. No other behaviour change.
- Button accessible names: "← All topics" → "All topics", "← Leave test" → "Leave test"; `frontend/e2e/topics.spec.ts` updated.
- Verification: `npm run build` and `npm run lint` clean. Full Playwright run 13/14: the session test failed on a stale `← Leave test` selector (fixed); rerun of the 2 session UI tests 2/2 passed. Screenshots at 375px and 1280px with mocked API: no horizontal overflow, focus ring visible. Recorded in `docs/TEST-RESULTS.md`.
- `CLAUDE.md` and `AGENTS.md`: new "UI design" section (DESIGN.md is the visual source of truth; ui-ux-pro-max skill for UX rules and checklist, DESIGN.md wins on conflict; token, icon and font rules; checklist; verify steps). Install command added under Commands.
- Added `install.sh` (macOS Apple Silicon and Linux). Checks or offers to install Go >= 1.21, Node ^20.19 || >= 22.12, uv, Claude CLI (brew / apt / dnf / pacman / zypper); builds `speech/.venv` (CPU torch); `npm ci`; `go mod download` and build; pre-downloads Kokoro and Whisper models. Flags: `--yes`, `--no-models`, `--dev` (Playwright chromium). Full run tested on Linux; not tested on macOS or non-apt distros. README updated.
- ASR benchmark (synthetic clips): `distil-small.en` vs `small.en`. 4.5 s clip: 2.1 s vs 2.7 s (~22% faster). 18.5 s clip: 8.4 s vs 15.8 s (~47% faster). Same words. Default unchanged (`small.en`). Needs a check on real accented learner audio before switching (`ASR_MODEL`).
- `ui-design` stays `passes: false` until the user confirms the per-screen checklist at 375px and 1280px.
- Note: `resources/lessons/Speaking part 1.pdf` is the user's file; left untracked.
- Note: a `main` branch was created from `master` at the end of this session; work continues on `main`.
- Committed: `feat: sketch-note UI per DESIGN.md and install.sh`

### 2026-12-14 — Session 5: reading tests
- Built reading tests from the user's own copy of Cambridge IELTS 1 (`resources/Books/IELTS Cambridge 1.pdf`, `resources/json/BookOne.json`). 4 Academic + 1 General Training tests, 199 questions (40/41/38/39/41).
- Scraping ieltsfreepractice.com was asked for first and declined (site terms forbid scraping; content is copyright). The user then chose their own book and to make the GitHub repo private.
- Data: `scripts/convert-reading.py` (stdlib + poppler; `--self-test`) rebuilds passages from PDF word positions, column by column, using the hand-checked `resources/reading/cambridge-1.overrides.json` (pages, typos, 40 question groups, figure crops). Output: `resources/reading/cambridge-1.json` and `img/*.png` (4 figures).
- `backend/cmd/reading-explain` (haiku, resumable, 4 in parallel) wrote `resources/reading/cambridge-1.explain.json`: 199/199 questions covered; 1 question (cam1-ac-2 q8) has an approach but no evidence quote.
- Backend: `internal/reading` (Load validates at startup, including that every quote is verbatim; Grade; Band uses Academic/GT tables scaled to /40; QuestionContext). `store` gained `reading_attempts`. `internal/chat/reading.go` adds Locate and ExplainWrong. Boundaries: `reading` added as a leaf.
- API: `GET /api/reading/tests`, `GET /api/reading/tests/{id}` (no answers), `GET /api/reading/img/{name}`, `POST /api/reading/tests/{id}/submit`, `GET /api/reading/attempts[?test=]`, `GET /api/reading/attempts/{id}`, `POST /api/reading/attempts/{id}/questions/{n}/explain` ("Ask more"; 404/502/503).
- Frontend: "Reading" nav item; `ReadingListPage` (Academic and General Training sections, best band, past attempts, start screen with Exam/Practice mode, resume or start over); `ReadingTestPage` (split view with draggable divider, Passage/Questions tabs on phones; 60-min countdown with hide/show; Exam mode with wall-clock deadline, 10/5-min warnings, auto-submit; Practice mode with pause and overtime; question bar with part buttons, answered counts, flags, Next unanswered; reader settings S/M/L, 4 fonts, 5 colour presets; yellow/green/pink highlights, notes and notes drawer (N key), kept in localStorage; review with band, accuracy per part and per question type, every answer with key, incorrect list with evidence highlighted in the passage, "How to approach", Ask more, Retake).
- Bugs fixed: mobile question bar overlapped the part buttons; Practice-mode review hid the passage behind the "Paused" cover; mobile review opened on the passage instead of the score.
- Verification: go vet, go test and gofmt clean; boundaries ok; lint and build clean; speech unittest OK; ruff clean. Full Playwright 17/18: `conversation.spec` timed out on its first `page.goto` (cold start) and passed when rerun alone; `reading.spec.ts` 4/4. Screenshots at 375px and 1280px: no horizontal scroll. Every reader preset has text contrast of at least 6.3:1. Ask more tested live through the API: 4.5 s, correct explanation. Recorded in `docs/TEST-RESULTS.md`.
- Docs: `CLAUDE.md` = `AGENTS.md` (layout rows, reading data command); `docs/DESIGN.md` (reader presets are the one exception to light-only); `docs/ARCHITECTURE.md` (reading API rows, Reading section); `docs/BOUNDARIES.md`.
- `feature-lists.json`: 6 new entries, all `passes: false`: `reading-data`, `reading-api`, `reading-exam-ui`, `reading-annotations`, `reading-review`, `reading-explanations`.
- NOT COMMITTED. The GitHub repo `faster24/ielts-tutor` is still PUBLIC on 2026-12-14. The book content (`resources/Books`, `resources/json`, `resources/reading/*`, and the copied question text in the overrides) is Cambridge copyright. Nothing may be committed or pushed until the user confirms the repo is private. All reading work is uncommitted in the working tree.
- Known gaps: some leftover OCR typos may remain in passages (spot-check against the book); Ask more not yet clicked in the UI; the [ui] checklists for all reading features wait for the user.

## Next
1. Blocks commit: the user makes `faster24/ielts-tutor` private and confirms. Then commit `feat: reading tests` (all reading work). Consider git-ignoring `resources/Books`.
2. User [ui] check of reading at 375px and 1280px (start screen, exam, timer hide, settings presets, question bar, highlights and notes, review, incorrect list evidence), click Ask more once, and spot-check passages and explanations against the book. Set `passes: true` for `reading-data`, `reading-api`, `reading-exam-ui`, `reading-annotations`, `reading-review`, `reading-explanations` where confirmed.
3. User manual UI check: `./init.sh`, Topics → Start test, answer everything, see the report, return to the list (last band + Past tests). Then set `passes: true` for `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, and `band-eval` (after band-score).
4. Test with a real microphone and real speech (only the fake mic so far).
5. Later: more topics (19 remaining from the PDF list, our own wording); human-labelled band accuracy; Phase 3 phrase practice (`lesson-list`, …); user records 30 clips for `eval-dataset`.
