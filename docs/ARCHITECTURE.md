# Architecture

> Status: target design agreed 2026-12-07. Code today still has `tts/` (Kokoro stub only); the rename to
> `speech/` and everything marked *planned* land through `feature-lists.json`.

```
Browser (React, :5173)
   │  /api/*  (Vite proxy in dev)
   ▼
Go API (:8080) ──reads──▶ resources/lessons/*.json   (validated at startup)
   │  ├─rw──▶ data/speak.db       (SQLite: attempts)
   │  └─rw──▶ data/cache/*.wav    (TTS audio cache)
   │  HTTP (SPEECH_URL)
   ▼
Speech service (Python, 127.0.0.1:8001)
   ├─ POST /synthesize  → Kokoro      → WAV
   └─ POST /transcribe  → faster-whisper base.en (CPU, int8) → words + timings + confidence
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
  | `speech` (renamed from `tts`) | HTTP client for synthesize/transcribe + audio cache | planned |
  | `score` | normalize, align, score attempts (pure, no I/O) | planned |
  | `store` | SQLite via `modernc.org/sqlite` (pure Go, no cgo) | planned |
- **speech/** (renamed from `tts/`) — Python 3.9, one conda env `kokoro`: `kokoro`, `misaki[en]`, `soundfile`,
  `faster-whisper`. Stdlib `http.server`; binds localhost only. Returns raw model output, never feedback.

## Key decisions
| Decision | Choice | Why |
|----------|--------|-----|
| Deployment | local, single user | offline, no auth/DB server; fits Kokoro + conda |
| ASR | faster-whisper `base.en`, CPU int8, in the speech service | local, one Python env, decodes webm via PyAV — no ffmpeg |
| ASR bias | **none** — target phrase is never sent as prompt/hotwords | a primed ASR "hears" the target and hides learner mistakes |
| TTS audio | on demand + disk cache, plus `prewarm` command | fast after first play; lesson edits invalidate only changed phrases |
| Storage | SQLite file `data/speak.db` | attempt history + queries, safe writes; pure-Go driver |
| Scoring | in Go (`internal/score`) | testable without models; speech service stays a model runtime |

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
| GET | `/api/lessons` | `[{id, title, level, phraseCount}]` | planned |
| GET | `/api/lessons/{id}` | lesson with phrases | planned |
| GET | `/api/lessons/{id}/phrases/{phraseId}/audio` | `audio/wav` (cached) | planned |
| POST | `/api/attempts` | `{score, passed, words: [{target, heard, status}], extra: []}` | planned |
| GET | `/api/progress` | per lesson: attempts, best score, phrases passed | planned |

Speech service (internal): `GET /health` · `POST /synthesize {text, voice}` → `audio/wav` ·
`POST /transcribe` (audio body) → `{text, duration_s, words: [{word, start, end, confidence}]}`.

## Boundaries
See [BOUNDARIES.md](BOUNDARIES.md).
