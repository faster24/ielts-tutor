# Architecture Boundaries

Enforced by `scripts/check-boundaries.sh` (run before every commit; part of `clean-state-checklist.md`).
Changing a rule = change this file **and** the script in the same commit.

## Service boundaries
```
frontend ──/api/*──▶ backend ──HTTP──▶ tts
                        │
                        └──reads──▶ resources/ (data)
```
| From | May talk to | Must NOT |
|------|-------------|----------|
| `frontend/` | Go API via relative `/api/*` | hardcode hosts/ports (`localhost`, `127.0.0.1`, `:8080`, `:8001`), call TTS |
| `backend/` | TTS via `TTS_URL`, files in `RESOURCES_DIR` | serve TTS models itself, import frontend code |
| `tts/` | nothing (serves HTTP only, binds `127.0.0.1`) | import non-allowlisted packages, read lessons |
| `resources/` | — | contain code (`.go .py .ts .tsx .js .sh`) |

## Go package rules (`backend/internal/`)
| Package | May import (internal) | Role |
|---------|-----------------------|------|
| `api` | `tts`, `lesson`, `config`, `logging` | HTTP handlers, routing |
| `tts` | — | HTTP client to TTS service |
| `lesson` | — | load lesson JSON |
| `config` | — | env config |
| `logging` | — | slog JSON logger + middleware |
| `cmd/server` | anything | wiring only |

Leaf packages (`tts`, `lesson`, `config`, `logging`) get dependencies passed in, never import siblings.
A new `internal/` package fails the check until it has a rule here and in the script.

## TTS (Python) allowlist
Python stdlib + `kokoro`, `misaki`, `soundfile`, `numpy`, `torch` + modules inside `tts/`.
No web frameworks: stdlib `http.server` only.

## Planned changes (apply with the feature that lands them, doc + script together)
| Feature | Boundary change |
|---------|-----------------|
| `speech-service` | `tts/` → `speech/` everywhere; allowlist adds `faster_whisper`, `ctranslate2`, `av`; `TTS_URL` → `SPEECH_URL` |
| `lesson-list` | add `lesson` rule (leaf) |
| `tts-synthesize` | Go `tts` → `speech` (leaf; may write `data/cache/` only) |
| `pronunciation-feedback` | add `score` — leaf, **pure**: no I/O, no `net/http`, no `os` |
| `progress-tracking` | add `store` — leaf; only package allowed to import `database/sql` / `modernc.org/sqlite` |
| all | `api` may import `lesson`, `speech`, `score`, `store`, `config`, `logging` |
| all | speech service returns model output only; it never computes scores or reads lessons |

## Cross-cutting rules
- **Logging:** both services log JSON lines to stdout with `time`, `level`, `msg`, `service` (`api` | `tts`) + fields. No `fmt.Println` / `print` for runtime logs.
- **Chunking:** text is split only in `tts/chunking.py` (`chunk_text`). Backend sends full phrase text; it does not chunk.
