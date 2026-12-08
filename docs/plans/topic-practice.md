# Plan: Topic speaking practice with IELTS Part 1 band estimate

## Context
The MVP (free voice chat) works. The user wants a test-style mode next. The learner picks a topic. A Kokoro "examiner" reads only its own lines: scripted questions plus a short follow-up when an answer is too short. It gives no feedback during the session. At the end the learner gets an **estimated IELTS band** (FC, LR, GRA, P and overall) with reasons.
Source of topics: `resources/lessons/Speaking part 1.pdf` (IELTS Part 1: 29 topics). We write our own questions and do **not** copy its model answers.

## Decisions (grill-me, 2026-12-08)
| Topic | Decision |
|---|---|
| Scope | Full IELTS band estimate. This **reverses the PRODUCT.md non-goal** "exam grading". Label it "Estimated band, not an official IELTS score" |
| Questions | Scripted, from `resources/topics/<id>.json`, 4–5 per topic. One session = one topic |
| Follow-up | **Changed 2026-12-08:** scripted lines ("Why is that?" …), asked when a main answer was recorded for < 8 s, decided in the browser with no transcript, audio pre-cached. This replaces the Claude (haiku) line and the <15 words / <6 s rule, so that transcription can run in the background |
| Feedback timing | None during the session. One report at the end |
| Scoring | Hybrid. Go `internal/score` computes features; Claude **sonnet** (`CLAUDE_SCORE_MODEL`) returns the 4 criterion bands with reasons. Go rounds the overall band. Criterion bands are whole numbers 0–9, as IELTS examiners give them (built 2026-12-08; this replaces the 0.5 steps first planned) |
| Answer cap | 40 s with a timer and a "Done" button. Conversation mode keeps 15 s |
| Wait after answer | **Changed 2026-12-08 (second grill-me):** uploads and transcription run in the background in the browser, and the examiner moves on at once. Failed answers are re-asked at the end. The TTS cache is pre-warmed at startup |
| ASR | `small.en` everywhere through the `ASR_MODEL` env setting (default changes from base.en) |
| State | The browser holds the per-answer results and posts them all once at the end. No server session |
| Persist | SQLite `data/speak.db` (modernc.org/sqlite) stores the report, transcripts and features. No audio |
| Content | 10 topics we write ourselves (the PDF's top 10). No PDF model answers. The report includes a Claude-written improved version of each learner answer |
| Eval gate | Ordering: authored answer sets written at about bands 4, 5.5, 7 and 8.5 must score in that order. Consistency: scoring the same session 3 times must vary by ≤ 0.5 band |
| Priority | Topic practice becomes the new Phase 2 and is built next. Phrase-repeat moves to Phase 3 (entries kept) |

## Flow
1. `GET /api/topics` → list. Pick one.
2. For each question: `GET /api/topics/{id}/questions/{qid}/audio` (Kokoro WAV, disk cache in `data/cache/`, key sha256(text|voice)). It plays, then recording starts automatically (40 s cap). A "Repeat question" button replays the audio.
3. `POST /api/topics/{id}/answers` (multipart: audio and qid) → ASR → `{transcript, words, features, followUp?: {text, audio_b64}}`. If `followUp` is present, play it and record the answer under the same qid with `followUp:true`.
4. After the last question: `POST /api/topics/{id}/score` with all answers → sonnet → report. Save to SQLite and return `{bands:{fc,lr,gra,p,overall}, reasons, perAnswer:[{qid, notes, betterAnswer}]}`.
5. Report page. Home shows the last band per topic (`GET /api/sessions`).

## Backend (Go)
- `internal/topic`: load and validate `resources/topics/*.json` `{id,title,questions:[{id,text}]}` at startup and fail fast (same shape idea as the planned lesson loader).
- `internal/score`: `Features(words, durationS)` returns words/min, pauses > 1 s (count and mean, from word timing gaps), answer word count, mean word confidence, and words with confidence < 0.5. `Short(f)` is the follow-up trigger. `Overall(fc,lr,gra,p)` applies IELTS rounding (mean, rounded to the nearest 0.5; .25 → up). Table tests.
- `internal/chat`: add `FollowUp(ctx, question, answer)` (haiku, one line) and `Score(ctx, model, answers)`. Score asks for strict JSON with a band-descriptor summary in the system prompt, wraps answers in `<learner>` tags and says transcripts may contain ASR errors. Reuse the existing `Run`/args pattern (no tools, `--setting-sources ""`, `--strict-mcp-config`, temp cwd). Validate the JSON: bands 0–9 in 0.5 steps. On a parse failure retry once, then return 502.
- `internal/store`: SQLite `sessions(id, topic_id, created_at, report_json)`, plus open and migrate.
- `internal/api`: new routes in `NewRouter`. Reuse the upload validation from `talk.go`, with limits as parameters (`MaxDurationS` 40, about 5 MB for topics). `Chat` interface gains the two methods.
- `internal/config`: add `CLAUDE_SCORE_MODEL` (default `sonnet`) and `DB_PATH` (default `../data/speak.db`).

## Speech (Python)
- `speech/engines.py`: `ASR_MODEL = os.environ.get("ASR_MODEL", "small.en")`. Nothing else changes (still no prompt or hotwords). `init.sh` passes it through.

## Frontend
- `useRecorder(maxMs)`: parameter; default stays 15 000.
- `pages/TopicListPage`, `pages/TopicSessionPage` (examiner state machine: play → record → upload → next / follow-up → score), `pages/ReportPage`. `api/topics.ts`. Simple nav from `App` (no router lib unless one exists already).

## Content and docs
- `resources/topics/*.json`: 10 topics (work/study, hometown, accommodation, routine, hobbies, TV/music, reading/tech, weather, food, shopping), 4–5 questions each, in our own wording.
- `docs/PRODUCT.md`: new Phase 2 section and the non-goal change. `docs/ARCHITECTURE.md`: routes and packages. `feature-lists.json`: add `topic-list`, `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `band-eval` (each with [api]/[ui]/[eval] steps). Existing entries stay as they are. `CLAUDE.md` = `AGENTS.md`: add the `CLAUDE_SCORE_MODEL`, `ASR_MODEL` and `DB_PATH` env settings, `resources/topics/` and the sqlite dependency now in use.
- `eval/topic-fixtures/*.json`: authored transcripts and features at 4 levels × 2 topics. `scripts/eval.sh band` checks ordering and 3× consistency and writes `eval/reports/<date>.json`.

## Verification
- `go test ./...` (score features, overall rounding, short trigger, topic validation, chat Score JSON parsing with fake Runner, API 400/413/415/422/502, store round-trip), `go vet`, Python unittest + ruff, `npm run lint && npm run build`, `./scripts/check-boundaries.sh`.
- Playwright `e2e/topic.spec.ts`: fake mic answers 1 topic end-to-end. Includes 1 short answer → follow-up played → report shows 4 bands → reload home shows the session.
- `scripts/eval.sh band` gate passes.
- User manual checklist with a real mic. Update `docs/TEST-RESULTS.md`.

Not covered: human-labelled band accuracy (later feature). The real-mic latency of small.en with sonnet is not measured yet.
