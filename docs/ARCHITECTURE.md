# Architecture

> Status 2026-12-07: MVP voice conversation is **built and verified** (speech service, `/api/talk`, Claude replies,
> conversation UI). Lessons, cache, scoring and storage are *planned* (Phase 2) via `feature-lists.json`.

```
Browser (React, :5173)
   │  /api/*  (Vite proxy in dev)
   ▼
Go API (:8080) ──reads──▶ resources/lessons/*.json   (validated at startup)
   │  ├─rw──▶ data/speak.db       (SQLite: attempts)
   │  └─rw──▶ data/cache/*.wav    (TTS audio cache)
   │  exec (CLAUDE_BIN) ──▶ claude -p --model haiku   (tutor reply; no tools, no settings, cwd=tmp)
   │  HTTP (SPEECH_URL)
   ▼
Speech service (Python, 127.0.0.1:8001)
   ├─ POST /synthesize  → Kokoro      → WAV
   └─ POST /transcribe  → faster-whisper `ASR_MODEL` (default small.en, CPU, int8) → words + timings + confidence
```

## Components
- **frontend/** — React + TS + Vite. `src/api` (fetch wrappers), `src/pages`, `src/components`, `src/hooks`.
  Records with `MediaRecorder` and uploads the native `audio/webm;codecs=opus` blob as-is.
- **backend/** — Go stdlib HTTP. Owns lessons, caching, upload validation, **scoring** and storage.
  | Package | Role | Status |
  |---------|------|--------|
  | `api` | routes + handlers | health done |
  | `config` | env config | done |
  | `logging` | slog JSON + request middleware | done |
  | `lesson` | load + validate lesson JSON | planned |
  | `speech` | HTTP client for synthesize/transcribe (`StatusError` for non-200) | done (cache planned) |
  | `chat` | tutor reply via `claude -p` (JSON output, last 10 turns, learner text in `<learner>` tags) | done |
  | `score` | normalize, align, score attempts (pure, no I/O) | planned |
  | `store` | SQLite via `modernc.org/sqlite` (pure Go, no cgo) | planned |
- **speech/** — `kokoro`, `misaki[en]`, `soundfile`, `faster-whisper`. Env: `speech/.venv` (uv, Python 3.12, torch CPU;
  what is tested) or conda env `kokoro` (`environment.yml`, untested). Stdlib `http.server`; binds localhost only;
  models warm up in a background thread at start. Audio decoded with PyAV in `engines.decode_audio`
  (faster-whisper's own decoder breaks on PyAV ≥ 15). Returns raw model output, never feedback.

## Key decisions
| Decision | Choice | Why |
|----------|--------|-----|
| Deployment | local, single user | offline, no auth/DB server; fits Kokoro + conda |
| ASR | faster-whisper `small.en` (env `ASR_MODEL`; was `base.en`, too weak on accented speech for band scoring), CPU int8, in the speech service | local, one Python env, decodes webm via PyAV — no ffmpeg |
| ASR bias | **none** — target phrase is never sent as prompt/hotwords | a primed ASR "hears" the target and hides learner mistakes |
| TTS audio | on demand + disk cache, plus `prewarm` command | fast after first play; lesson edits invalidate only changed phrases |
| Storage | SQLite file `data/speak.db` | attempt history + queries, safe writes; pure-Go driver |
| Scoring | in Go (`internal/score`) | testable without models; speech service stays a model runtime |
| Tutor replies | Claude Code CLI headless, `haiku`, no tools/settings/MCP | user's choice ("Claude Code response"); no API key; fast (~3 s) |
| Reply audio | base64 WAV inline in `/api/talk` JSON | one round trip; shortcut until replies get long |

## Audio cache
Key = `sha256(text | voice | kokoro_model_version)` → `data/cache/<key>.wav`. Miss → synthesize → write atomically
(temp file + rename) → serve. `prewarm` synthesizes every phrase of every lesson. `data/` is gitignored.

## Scoring (`internal/score`)
1. **Normalize** target and transcript: lowercase, strip punctuation, expand contractions (`don't` → `do not`)
   and digits to words (`3` → `three`), collapse whitespace.
2. **Align** words with Levenshtein (word-level) → each target word: `ok` | `missed` | `wrong` (+ heard word);
   transcript words with no target: `extra`.
3. **Unclear:** an `ok` word whose ASR confidence < 0.5 is flagged `unclear` — shown as a hint, counts as ok.
4. **Score** = Σ weight(ok) / Σ weight(target words); focus words weigh 2, others 1. **Pass** at ≥ 0.80.
Thresholds are constants in `score`, tuned only against the scorer eval (`docs/TEST.md`).

## Upload validation (trust boundary, Go)
`POST /api/attempts` multipart: `lessonId`, `phraseId`, `audio`.
Reject: body > 2 MB → 413 · content type not `audio/webm` / `audio/ogg` → 415 · unknown lesson/phrase → 404 ·
duration > 15 s (reported by `/transcribe`) → 422. Only validated audio reaches the speech service.

## Lessons
`resources/lessons/<id>.json`:
```json
{ "id": "greetings-01", "title": "Everyday Greetings", "level": "A2",
  "phrases": [ { "id": "p1", "text": "Nice to meet you.", "focus": ["meet"], "note": "stress MEET" } ] }
```
`focus` and `note` optional. Go validates at startup and **refuses to start** on: duplicate lesson or phrase IDs,
empty text, a focus word not present in the text.

## Text chunking (`speech/chunking.py`)
Kokoro handles ~510 phoneme tokens per pass, so text is chunked before synthesis. Fixed, deterministic rules:
1. normalise whitespace → 2. split sentences at `. ! ?` → 3. greedily pack whole sentences up to 300 chars →
4. overlong sentence splits at word boundaries → 5. overlong word hard-splits every 300 chars.
Chunks are synthesized in order and concatenated into one WAV.

## Logging
JSON lines on stdout, one shape for both services: `time`, `level`, `msg`, `service` + fields.
Every HTTP request logs `method`, `path`, `status` (+ `duration_ms` in Go). Level via `LOG_LEVEL`.

## API
| Method | Path | Returns | Status |
|--------|------|---------|--------|
| GET | `/api/health` | `{status}` | done |
| POST | `/api/talk` | multipart `audio` (webm/ogg/wav ≤ 2 MB, ≤ 15 s) + `history` JSON → `{transcript, reply, audio, audioType, timingsMs}`; 400/413/415/422/502 | done |
| GET | `/api/topics` | `[{id, title, questionCount}]` | done |
| GET | `/api/topics/{id}` | topic with questions; 404 | done |
| GET | `/api/topics/{id}/questions/{qid}/audio` | `audio/wav`, disk cache `CACHE_DIR` keyed sha256(version\|voice\|text); 404; 502 | done |
| POST | `/api/topics/{id}/answers` | multipart `qid`, `audio` (webm/ogg/wav ≤ 2 MB, ≤ 40 s) → `{qid, transcript, durationS, features, timingsMs}`; 400/404/413/415/422/502. The browser sends these in the background | done |
| GET | `/api/followups` | scripted follow-up lines | done |
| GET | `/api/followups/{n}/audio` | `audio/wav` (cached); 404 | done |
| POST | `/api/topics/{id}/score` | JSON `{answers:[{qid, isFollowUp, question, transcript, features}]}` → `{topicId, topicTitle, overall, criteria:[{key,name,band,reason}], answers:[…, notes, better], disclaimer}`; 400/404/502. Scorer: `CLAUDE_SCORE_MODEL` (sonnet) | done |
| GET | `/api/sessions` | `[{id, topicId, topicTitle, overall, createdAt}]` newest first (max 200) | done |
| GET | `/api/sessions/{id}` | saved report (as returned by score); 404 | done |
| GET | `/api/reading/tests` | `[{id, title, module, questionCount, attempts, bestBand}]` | done |
| GET | `/api/reading/tests/{id}` | test without answers or explanations + `timeLimitSec`; 404 | done |
| GET | `/api/reading/img/{name}` | figure PNG from `resources/reading/img`; 404 | done |
| POST | `/api/reading/tests/{id}/submit` | `{answers:{n:text}, mode:exam\|practice, elapsedSec, overtime, annotations}` → graded attempt `{id, result:{score,total,band,parts,kinds,marks:[{n,given,correct,answer,explain}]}}`; saved to SQLite; 400/404/413/422 | done |
| GET | `/api/reading/attempts[?test=]`, `/api/reading/attempts/{id}` | past attempts / one attempt (review) | done |
| POST | `/api/reading/attempts/{id}/questions/{n}/explain` | "Ask more": `{explanation}` from Claude (haiku) using passage, key, the learner's answer; 404/502/503 | done |
| GET | `/api/lessons` | `[{id, title, level, phraseCount}]` | planned |
| GET | `/api/lessons/{id}` | lesson with phrases | planned |
| GET | `/api/lessons/{id}/phrases/{phraseId}/audio` | `audio/wav` (cached) | planned |
| POST | `/api/attempts` | `{score, passed, words: [{target, heard, status}], extra: []}` | planned |
| GET | `/api/progress` | per lesson: attempts, best score, phrases passed | planned |

Speech service (internal): `GET /health` (`models_loaded`) · `POST /synthesize {text, voice}` → `audio/wav` ·
`POST /transcribe` (audio body) → `{text, duration_s, words: [{word, start, end, confidence}]}` · 400 bad input, 413, 415, 500.

Measured on this machine (8 CPU, no GPU): ASR 0.9–2.4 s, Claude 3.1–3.2 s, TTS 4.5–5.9 s per reply → ~9–12 s per turn.

## Reading tests (`internal/reading`)
- Data: `scripts/convert-reading.py` rebuilds passages from the user's PDF (word positions, column by column) using hand-checked `cambridge-1.overrides.json` (pages, typos, question groups, figure crops) → `resources/reading/cambridge-1.json` + `img/`. `cmd/reading-explain` asks Claude once per question for the evidence quote + approach → `cambridge-1.explain.json`.
- `reading.Load` validates at startup (numbering, options, answers in options, images, every quote found verbatim in its paragraph) — bad data stops the server.
- Grading is Go only: normalised text (case, quotes, dashes, leading article), word limits, "choose N" groups in any order; band from separate Academic/GT tables scaled to /40. Answers and explanations never leave the server before submit.
- Browser: draft (answers, flags, highlights/notes, timer) in `localStorage reading:draft:<id>`; exam mode = wall-clock deadline + auto-submit, practice mode = pause + overtime flag. Reader settings in `reading:settings`.

## Boundaries
See [BOUNDARIES.md](BOUNDARIES.md).
