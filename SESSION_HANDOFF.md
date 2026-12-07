# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-07 — Session 2 (MVP build: voice conversation)

## State right now
- MVP works: learner speaks → faster-whisper transcript → Claude reply via Claude Code CLI (`claude -p --model haiku`, no tools/settings/MCP, temp cwd) → reply spoken by local Kokoro.
- `tts/` renamed to `speech/`. `speech/engines.py` (Kokoro + faster-whisper base.en CPU int8, lazy-loaded, background warmup), `speech/server.py` (`/health`, `/synthesize`, `/transcribe`; 400/413/415/500), `speech/test_server.py`, `speech/requirements.txt`.
- Go: `internal/speech` (client, StatusError), `internal/chat` (claude CLI, last 10 turns, `<learner>` tags), `POST /api/talk` in `internal/api/talk.go` (2MB, webm/ogg/wav, 15s, history validation; 400/413/415/422/502; reply audio as base64 WAV inline).
- Frontend: `ConversationPage`, `useRecorder` (15s auto-stop), `api/talk.ts`.
- `feature-lists.json` passes: `health`, `voice-conversation`, `speech-service`, `asr-transcribe`. All others `false`.
- Verification: Tier 1 green (gofmt, go vet, go test, 13 python tests, ruff `--target-version py39`, oxlint, tsc + vite build, boundaries). Playwright E2E 5/5 passed twice; results in `frontend/e2e/results/latest.json` and `docs/TEST-RESULTS.md`.
- Per turn ~9–12 s (ASR 0.9–2.4 s, Claude ~3.1 s, TTS 4.5–5.9 s).
- Committed at end of session 2 (`feat: voice conversation MVP`).

## In progress
Nothing half-done.

## Blockers / environment
- No blockers for MVP.
- Not verified: conda env path (`speech/environment.yml` says Python 3.9; only the uv 3.12 venv was tested). conda not installed; not needed.
- Not verified: real microphone and human speech (fake mic fixture only); manual UI checklist not yet run by the user.

## Next session: start here
1. User tries the demo with a real mic: `./init.sh`, then open http://localhost:5173.
2. Speed up turn time: TTS is the largest cost. First try one prompt line capping replies at ~25 words (`internal/chat` systemPrompt); only consider streaming if that is not enough.
3. Phase 2, starting with `lesson-list`, then `tts-synthesize` (lesson phrase audio + cache).
4. User records 30 eval clips for `eval-dataset`.

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`. Stop any manually started services first (ports 8001, 8080, 5173).
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `CLAUDE.md` and `AGENTS.md` must stay identical.
