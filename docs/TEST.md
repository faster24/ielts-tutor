# Testing & Verification

A feature in `feature-lists.json` flips to `"passes": true` only when **every** step tagged on it passes:
`[api]` automated · `[ui]` Playwright where covered, else manual checklist confirmed by the user · `[eval]` scorer eval gate.
Latest recorded results: [`TEST-RESULTS.md`](TEST-RESULTS.md).

## Tier 1 — every commit (seconds, no models)
Part of `clean-state-checklist.md`.
- Backend: `cd backend && gofmt -l . && go vet ./... && go test ./...`
- Speech service: `cd speech && python3 -m unittest -q` (fake engines; no models needed)
- Python lint: `uvx ruff check --target-version py39 speech --exclude speech/.venv`
- Frontend: `cd frontend && npm run lint && npm run build` (build runs `tsc`)
- Boundaries: `./scripts/check-boundaries.sh`

Unit tests that must exist once their feature lands:
- `lesson`: valid file loads; duplicate IDs / empty text / focus word not in text → error.
- `score`: normalization (case, punctuation, contractions, digits); alignment ok/missed/wrong/extra;
  focus weighting; unclear flag at confidence < 0.5; pass boundary at exactly 0.80.
- `speech` client: cache key stable; cache hit skips HTTP; atomic write.
- `api`: upload limits → 413 / 415 / 404 / 422.

## E2E — Playwright against the real stack (MVP gate)
`cd frontend && npx playwright test` — starts `../init.sh` itself (or reuses a running stack), Chromium with a fake mic
playing `e2e/fixtures/learner-hello.wav`. Needs speech models, the `claude` CLI logged in, ~1 min.
- `e2e/api.spec.ts`: health via proxy; talk wav → transcript + Claude reply + WAV; 415, 413; undecodable → 422 and still healthy.
- `e2e/conversation.spec.ts`: two spoken turns in the UI; transcript, reply, reply audio duration > 1 s, replay buttons.
Results: `e2e/results/latest.json` (committed; includes timings and the conversation) and `e2e/results/html/` (local).
After a run, update `docs/TEST-RESULTS.md`.

## API tests — Phase 2, against running services
Go tests behind the `e2e` build tag: `cd backend && go test -tags e2e ./...` with `./init.sh` running.
Cover every `[api]` step: health, lessons, audio, attempts (with fixture clips in `eval/fixtures/`), progress.
**Latency check:** synthesize every phrase of `sample.json` after clearing the cache → p95 < 1.5 s;
fetch again → p95 < 100 ms. Fails the run if over.

## Manual UI checklist — user confirms
Run `./init.sh`, open http://localhost:5173, then:
1. Lesson list shows; opening a lesson shows its phrases (focus words highlighted).
2. Play button plays the phrase audio.
3. Record asks for mic permission, records, and plays the recording back.
4. Submitting shows per-word feedback (ok / missed / wrong / unclear) and pass or retry.
5. After an attempt, progress on the home page updates.
The agent marks `[ui]` steps done only after the user confirms these in the session.

## Tier 2a — band scorer eval (`band-eval`)
`./scripts/eval.sh band` (needs a logged-in `claude` CLI; no servers; ~1 min). Runs `backend/cmd/evalband`.
- **Fixtures:** `eval/topic-fixtures/*.json` — authored answer sets `{topicId, targetBand, answers}` at bands 4 / 5.5 / 7 / 8.5
  for two topics, with speaking measures that match the level.
- **Gates:** ordering (per topic, mean overall over 3 runs rises with the target band) and consistency (each fixture's 3 overall
  bands spread ≤ 0.5). Mean |error| against the target is reported for information only: the targets are our own estimates.
- **Report:** `eval/reports/<date>-band.json`. Run it after any change to the scoring prompt, `CLAUDE_SCORE_MODEL` or `internal/score`.

## Tier 2 — scorer eval (before any speech feature reaches `passes: true`)
`./scripts/eval.sh` (needs the speech service and models).
- **Dataset:** `eval/dataset/` — 30 real clips recorded by the user + 1–2 helpers over the sample lessons:
  10 correct, 10 accented-but-correct, 10 with deliberate mistakes (dropped / swapped words).
  Labels per word in `eval/dataset/labels.json`: `{clip, lessonId, phraseId, words: [{target, status}], passed}`.
  Clip audio is gitignored (real voices); labels are committed.
- **Gates** (`eval/thresholds.json`):
  | Metric | Gate |
  |--------|------|
  | false pass (wrong attempt scored pass) | ≤ 5 % |
  | false fail (correct or accented attempt scored fail) | ≤ 10 % |
  | per-word status accuracy vs labels | ≥ 90 % |
- **Report:** `eval/reports/<date>.json`. A metric worse than the previous report blocks, even if within the gate.
- `pronunciation-feedback` cannot pass until the dataset exists.

## Not measured
TTS audio quality (Kokoro is trusted). Browser behaviour is not automated (manual checklist; Playwright later).
