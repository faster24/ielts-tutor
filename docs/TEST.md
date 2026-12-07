# Testing & Verification

Three tiers. A feature in `feature-lists.json` flips to `"passes": true` only when **every** step tagged on it passes:
`[api]` automated · `[ui]` manual checklist confirmed by the user · `[eval]` scorer eval gate.

## Tier 1 — every commit (seconds, no models)
Part of `clean-state-checklist.md`.
- Backend: `cd backend && gofmt -l . && go vet ./... && go test ./...`
- Speech service: `cd tts && python3 -m unittest -q` (→ `speech/` after rename)
- Frontend: `cd frontend && npm run lint && npm run build`
- Boundaries: `./scripts/check-boundaries.sh`

Unit tests that must exist once their feature lands:
- `lesson`: valid file loads; duplicate IDs / empty text / focus word not in text → error.
- `score`: normalization (case, punctuation, contractions, digits); alignment ok/missed/wrong/extra;
  focus weighting; unclear flag at confidence < 0.5; pass boundary at exactly 0.80.
- `speech` client: cache key stable; cache hit skips HTTP; atomic write.
- `api`: upload limits → 413 / 415 / 404 / 422.

## API tests — automated, against running services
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
