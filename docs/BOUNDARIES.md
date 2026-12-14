# Architecture Boundaries

Enforced by `scripts/check-boundaries.sh` (run before every commit; part of `clean-state-checklist.md`).
Changing a rule = change this file **and** the script in the same commit.

## Service boundaries
```
frontend ──/api/*──▶ backend ──HTTP──▶ speech (Kokoro TTS + faster-whisper ASR)
                        │  └──exec──▶ claude CLI (tutor replies)
                        └──reads──▶ resources/ (data)
```
| From | May talk to | Must NOT |
|------|-------------|----------|
| `frontend/` | Go API via relative `/api/*` | hardcode hosts/ports (`localhost`, `127.0.0.1`, `:8080`, `:8001`), call speech or Claude |
| `backend/` | speech via `SPEECH_URL`, Claude via `CLAUDE_BIN`, files in `RESOURCES_DIR` | run models itself, import frontend code |
| `speech/` | nothing (serves HTTP only, binds `127.0.0.1`) | import non-allowlisted packages, read lessons, compute scores or replies |
| `resources/` | — | contain code (`.go .py .ts .tsx .js .sh`) |

## Go package rules (`backend/internal/`)
| Package | May import (internal) | Role |
|---------|-----------------------|------|
| `api` | `speech`, `chat`, `lesson`, `topic`, `reading`, `score`, `store`, `config`, `logging` | HTTP handlers, routing, upload validation |
| `speech` | — | HTTP client to speech service (TTS + ASR) |
| `chat` | — | tutor reply via Claude Code CLI; only package allowed to `os/exec` |
| `lesson` | — | load lesson JSON |
| `topic` | — | load and validate speaking-test topic JSON |
| `reading` | — | load and validate reading tests (`resources/reading`), hide answers, grade, band (pure apart from `Load`) |
| `score` | — | **pure** speaking measures from word timings (no I/O, no `net/http`, no `os`) |
| `store` | — | SQLite (`DB_PATH`); the only package allowed to import `database/sql` / `modernc.org/sqlite` (checked by the script) |
| `config` | — | env config |
| `logging` | — | slog JSON logger + middleware |
| `cmd/server` | anything | wiring only |

Leaf packages (`speech`, `chat`, `lesson`, `topic`, `reading`, `score`, `store`, `config`, `logging`) get dependencies passed in, never import siblings.
A new `internal/` package fails the check until it has a rule here and in the script.

## Speech service (Python) allowlist
Python stdlib + `kokoro`, `misaki`, `soundfile`, `numpy`, `torch`, `faster_whisper`, `av` + modules inside `speech/`.
No web frameworks: stdlib `http.server` only.

## Planned changes (apply with the feature that lands them, doc + script together)
| Feature | Boundary change |
|---------|-----------------|
| `lesson-list` | add `lesson` rule (leaf) |
| `tts-synthesize` | done differently by `question-audio`: Go `api` owns the TTS cache in `CACHE_DIR` (`data/cache/`); `speech` writes nothing |
| `pronunciation-feedback` | `score` exists since `topic-answer`; add word alignment there, still pure |
| `progress-tracking` | `store` exists since `session-history`; add the attempts table there |
| all | speech service returns model output only; it never computes scores or reads lessons |

## Cross-cutting rules
- **Logging:** both services log JSON lines to stdout with `time`, `level`, `msg`, `service` (`api` | `speech`) + fields. No `fmt.Println` / `print` for runtime logs.
- **Chunking:** text is split only in `speech/chunking.py` (`chunk_text`). Backend sends full phrase text; it does not chunk.
