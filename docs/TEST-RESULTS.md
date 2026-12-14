# Test Results

Latest verification of the MVP (voice conversation). Raw Playwright report: `frontend/e2e/results/latest.json`.

## 2026-12-14 — Reading tests (`reading-data`, `reading-api`, `reading-exam-ui`, `reading-annotations`, `reading-review`, `reading-explanations`)
| Check | Result |
|-------|--------|
| `scripts/convert-reading.py --self-test`; conversion | ok; 5 tests, 199 questions (40/41/38/39/41), 4 figure crops |
| `cmd/reading-explain` (haiku) | 199/199 explained; 198 quotes found verbatim, 1 kept the approach without a quote (`cam1-ac-2` q8) |
| `go vet`, `go test ./...` | pass (new: reading load/validate/grade/band/context, store attempts, api reading incl. Ask more 404/502/503, chat Locate/ParseLocated) |
| boundaries | ok (`reading` leaf package) |
| `npm run lint`, `npm run build` | clean / pass |
| `npx playwright test` | full run 17/18: `conversation.spec` timed out on the first `page.goto` (cold start); rerun alone **passed**. `reading.spec.ts` **4/4** (api, ui with highlight+note reload, review with evidence, exam auto-submit) |
| Screenshots 375px + 1280px | list, start, exam, highlight popover, part 3 table, settings, yellow-on-black preset, confirm, review; no horizontal scroll at either width. Reader preset contrast all ≥ 6.3:1 (result green 4.55:1) |

- **Bugs found and fixed:** the mobile question bar overlapped the part buttons (now part buttons + a scrolling row of numbers); a Practice-mode review hid the passage behind the "Paused" cover; mobile review opened on the passage instead of the score.
- "Ask more" live (haiku, API on a temp server): 4.5 s, correct YES/NO/NOT GIVEN explanation. Not clicked in the UI. Not checked: OCR typos left in passages need a spot-check against the book.
- `[ui]` user checklist: pending.

## 2026-12-08 — `ui-design` sketch-note restyle (Session 4)
| Check | Result |
|-------|--------|
| `npm run lint`, `npm run build` | clean / pass |
| `npx playwright test` | full run 13/14: the session test failed on a stale `'← Leave test'` selector (button name is now "Leave test", icon is `aria-hidden`), fixed. Rerun of `topics.spec.ts -g "session ui"` **2/2 passed** (3.3 min) |
| Screenshots (mocked API, 375px + 1280px) | every screen rendered; no horizontal overflow; focus ring visible. Fixed: fixed Talk button broken by the page's transform animation (page now fades only), button label wrapping, report grid gap |

- `[ui]` user checklist: pending.

## 2026-12-08 — `async-answers`, scripted `follow-up`, `tts-prewarm` (Session 3)
| Check | Result |
|-------|--------|
| `go vet`, `go test ./...` | pass (new: follow-up lines + audio, `Prewarm`; removed: Claude follow-up, `score.Short`) |
| `npm run lint`, `npm run build` | clean / pass |
| boundaries | ok |
| `npx playwright test` | full run: everything except the 4 topics UI tests passed (those failed on a selector clash with saved "Past tests", fixed). Then `topics.spec.ts` **9/9 passed** (3.5 min) |

- Session test (5 questions + 5 scripted follow-ups + scoring): **94 s** (was 2.7 min). The next prompt always arrives within 3 s of Done.
- Failure path: one upload forced to 422 → "We couldn't hear 1 answer" → Answer again → report with 5 answers.
- **Bug found and fixed:** `cmd/server/main.go` built the chat client without the score model (a text replacement missed a gofmt-aligned line in `band-score`). The app's `/score` therefore ran on **haiku**, not sonnet, since `dca8251`. The earlier E2E band numbers (5.5, 5.0, 3.5) were haiku. `scripts/eval.sh band` was not affected (`evalband` set sonnet itself). `chat.New(bin, model, scoreModel)` now takes the score model as an argument, so a missing wiring fails to compile.
- One earlier run reused a manually started stack and wrote 2 test sessions (hometown, ids 2–3) to `data/speak.db`.

## 2026-12-08 — `band-eval` (Session 3)
`./scripts/eval.sh band` (sonnet, 8 fixtures × 3 runs, 4 in parallel, about 1 min). Report: `eval/reports/2026-12-08-band.json`.

| Fixture | Target | Runs | Mean |
|---------|--------|------|------|
| daily-routine | 4.0 | 3, 3.5, 3.5 | 3.33 |
| daily-routine | 5.5 | 5, 5, 5.5 | 5.17 |
| daily-routine | 7.0 | 7, 7, 7.5 | 7.17 |
| daily-routine | 8.5 | 8, 8, 8 | 8.00 |
| hometown | 4.0 | 3.5 ×3 | 3.50 |
| hometown | 5.5 | 5 ×3 | 5.00 |
| hometown | 7.0 | 7 ×3 | 7.00 |
| hometown | 8.5 | 8 ×3 | 8.00 |

**Ordering PASS, consistency PASS** (max spread 0.5). The mean |error| against our target bands is 0.40. The scorer is a little harsh at both ends (4 → about 3.4, 8.5 → 8.0) and close in the middle.
The second run (before the fix) failed consistency: one of 24 scoring calls returned 502 after two attempts. It did not happen again in 8 more runs of that fixture. `chat.Score` now also retries a failed CLI call once (unit-tested), and the eval logs scorer warnings to stderr. The final run above was made after the fix.
`go vet`, `go test ./...` pass (new: evalband gate logic; Score retries a flaky CLI call).

## 2026-12-08 — `session-history` (Session 3)
| Check | Result |
|-------|--------|
| `go vet`, `go test ./...` | pass (new: `store` survives reopen; sessions API save/list/get/404; report still returned when saving fails) |
| `npm run lint`, `npm run build` | clean / pass |
| boundaries | ok (new `store` leaf; only `store` may import `database/sql` / `modernc.org/sqlite`) |
| `npx playwright test` | **12/12 passed** (3.9 min) |

E2E now writes to `data/e2e.db` (2 sessions this run: session UI with the off-topic fake-mic answers → 3.5; authored B1 answers → 5.0). `data/speak.db` was not touched.

## 2026-12-08 — `band-score` (Session 3)
| Check | Result |
|-------|--------|
| `go vet`, `go test ./...` | pass (new: `score.Overall` table, `chat.ParseAssessment` + Score retry, score API happy path + 9 rejections + 502) |
| `npm run lint`, `npm run build` | clean / pass |
| boundaries | ok |
| `npx playwright test` | **12/12 passed** (3.9 min), full suite |

Score API (sonnet, 3 authored answers from a B1 speaker with some errors): bands FC 5, LR 5, GRA 5, P 6 → overall 5.5, in 6.8–8.7 s.
The session test (10 answers) now ends with scoring and the report page: 2.7 min in total.

## 2026-12-08 — `follow-up` (Session 3)
| Check | Result |
|-------|--------|
| `go vet`, `go test ./...` | pass (new: `chat.FollowUp`, `TestAnswerFollowUp` 5 cases incl. Claude/TTS failure → answer still 200) |
| `npm run lint`, `npm run build` | clean / pass |
| `npx playwright test e2e/topics.spec.ts` | **6/6 passed** (2.6 min); the session test answers 5 questions + 5 follow-ups (2.3 min) |

Example follow-up (haiku) to "Where is your hometown?" → fixture answer "Hello, how are you today? I like to play football.": *"Where did you grow up in your hometown?"*
Per short answer: ASR + follow-up (haiku + TTS) adds about 3–5 s of waiting.

## 2026-12-08 — `topic-answer` (Session 3)
| Check | Result |
|-------|--------|
| `go vet`, `go test ./...` | pass (new: `score` FromWords/Short, answer happy path + 10 rejections, 40 s allowed) |
| Python unittest, ruff | pass / clean |
| `npm run lint`, `npm run build` | clean / pass |
| boundaries | ok (new `score` pure leaf) |
| `npx playwright test` | **11/11 passed** (2.0 min); session UI test answers all 5 questions with one Repeat question (1.1 min) |

ASR speed on this machine (8 CPU, int8; 18.5 s WAV of the repeated fixture, measured directly in Python):
| Model | beam 5 | beam 1 |
|-------|--------|--------|
| small.en | 17.4 s | 14.7 s |
| base.en | 8.3 s | 7.7 s |
`cpu_threads=8` made no difference. The 4.5 s fixture through the API took 2.7 s (small.en). A 30 s answer therefore keeps the answer screen waiting for about 25–30 s. The user chose to keep this wait, now shown as "Listening back to your answer… N s (usually about M s)", and to keep small.en. After that change, `topics.spec.ts` re-ran 6/6.

## 2026-12-08 — `question-audio` (Session 3)
| Check | Result |
|-------|--------|
| `gofmt`, `go vet ./...`, `go test ./...` | clean / pass (new: `TestQuestionAudioCaches`) |
| `npm run lint`, `npm run build` | clean / pass |
| `npx playwright test` | **9/9 passed** (50.4 s) |

Cold synthesis of a question: about 2 s, measured as total test time (the first run's test 8 took 2.0 s). Cached: 8–12 ms. The cold timing shown in `latest.json` is a cache hit, because the earlier run had already filled the cache.
The first run failed once on a test bug: it read `duration` before the metadata loaded. Fixed by waiting for `loadedmetadata`.
Not verified: the user has not yet clicked the play buttons by hand.

## 2026-12-08 — `topic-list` (Session 3)
| Check | Result |
|-------|--------|
| `gofmt -l`, `go vet ./...` | clean |
| `go test ./...` | pass (new: `internal/topic` load + validation, `api` TestTopics) |
| `npm run lint`, `npm run build` | clean / pass |
| `./scripts/check-boundaries.sh` | ok (new `topic` leaf rule) |
| `npx playwright test` | **7/7 passed** (57.8 s): the 5 MVP tests + `topics.spec.ts` api + ui |

Not verified: the user has not yet checked the Topics page by hand.

## 2026-12-07 — MVP verification (Session 2)
Machine: Arch Linux, 8 CPU, 7 GB RAM, no GPU. Go 1.27.1, Node 26.10, Python 3.12 (uv venv), Playwright 1.65.2 / Chromium 159,
Claude Code 2.1.337 (`haiku` → claude-haiku-5-5).

| Check | Command | Result |
|-------|---------|--------|
| Go format | `gofmt -l backend` | clean |
| Go vet | `go vet ./...` | clean |
| Go unit tests | `go test ./...` | pass — api, chat, logging, speech |
| Python unit tests | `cd speech && python3 -m unittest -q` | pass — 13 tests (chunking + server with fake engines) |
| Python lint | `uvx ruff check --target-version py39 speech --exclude speech/.venv` | clean |
| Frontend lint | `npm run lint` (oxlint) | clean |
| Frontend build | `npm run build` (tsc + vite) | pass |
| Boundaries | `./scripts/check-boundaries.sh` | ok |
| E2E | `cd frontend && npx playwright test` | **5/5 passed** (43.5 s), 2 consecutive runs, 0 flaky |

### E2E detail (run 2)
| Test | Result | Time |
|------|--------|------|
| health is ok through the proxy | pass | 0.06 s |
| talk: wav in → transcript, Claude reply, wav out | pass | 11.5 s (asr 2.4 s, chat 3.1 s, tts 5.9 s) |
| talk rejects wrong content type (415) and oversize upload (413) | pass | 0.04 s |
| talk rejects undecodable audio with 422 and keeps serving | pass | 0.02 s |
| speak → transcript → Claude reply → reply audio, twice (history kept) | pass | 30.0 s |

Recorded conversation (fake mic plays the same fixture sentence both turns):
```
You:   Hello, how are you today? I like to play football.
Tutor: I'm doing well, thank you for asking! Football is a great sport, and it's fun to play with friends.
       Do you play on a team or with friends for fun?
You:   Hello, how are you today? I like to play football.
Tutor: I'm doing well, thank you for asking! Football is a fun sport to play. Do you play with a team or with friends?
```

### Issues found and fixed during verification
- faster-whisper 1.2.1 + PyAV 19: `av.open(metadata_errors=…)` TypeError → decode audio ourselves (`engines.decode_audio`).
- Undecodable audio returned 502 (blamed server) → speech 400 now maps to 422 via `speech.StatusError`.

### Not verified
- Conda env path (`speech/environment.yml`, Python 3.9) — only the uv venv was tested.
- Real microphone / human speech (fake mic only); manual UI checklist not yet run by the user.
- Phase 2 features (lessons, cache, scoring, storage, eval).
