# Speak — English speaking practice app

MVP (built): learner speaks → local ASR (faster-whisper) → Claude (Claude Code CLI, haiku) replies as a tutor → reply spoken by local Kokoro TTS.
Phase 2: topic speaking practice (IELTS Part 1 style examiner + estimated band, `docs/plans/topic-practice.md`). Phase 3: phrase practice with word-level feedback. Reading: timed IELTS reading tests from the user's own Cambridge book (exam/practice mode, highlights/notes, graded review with band + explanations). Local, single user; no cloud TTS/ASR.
Design: `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, `docs/DESIGN.md` (UI look), `docs/TEST.md`; latest results `docs/TEST-RESULTS.md`.

## Layout
| Path | What |
|------|------|
| `frontend/` | React + TypeScript + Vite. `/api` proxied to `:8080` in dev |
| `backend/` | Go 1.27, stdlib `net/http`. Entry `cmd/server`, code in `internal/{api,chat,config,logging,lesson,reading,score,speech,store,topic}`; `cmd/reading-explain` writes reading explanations |
| `speech/` | Speech service: Kokoro TTS + faster-whisper ASR, stdlib HTTP on `127.0.0.1:8001`; env `speech/.venv` (uv) or conda `kokoro` |
| `resources/lessons/` | Lesson JSON we author (see `sample.json`) |
| `resources/topics/` | Speaking-test topics we author (`{id,title,questions}`), loaded by `internal/topic` |
| `resources/reading/` | Reading tests converted from the user's book (`cambridge-1.json`, `img/` figures, `*.explain.json`), loaded by `internal/reading`. Copyright: only in a private repo |
| `resources/voices/` | Our own voice packs (gitignored) |
| `data/` | runtime (gitignored): `speak.db` (SQLite, saved tests), `e2e.db` (Playwright runs), `cache/` TTS audio |
| `eval/` | `topic-fixtures/` + `reports/<date>-band.json` (band scorer eval); word scorer eval `dataset/`, `thresholds.json` (planned) |
| `docs/` | `PRODUCT.md`, `ARCHITECTURE.md`, `DESIGN.md`, `BOUNDARIES.md`, `TEST.md`, `TEST-RESULTS.md`, `ORCHESTRATION.md` |
| `frontend/e2e/` | Playwright specs, fake-mic fixture, `results/latest.json` |
| `scripts/` | `check-boundaries.sh`, `eval.sh` (`band`), `convert-reading.py` (book PDF → reading JSON) |
| `.claude/agents/` | Haiku subagents: `handoff-writer`, `doc-scribe` (see `docs/ORCHESTRATION.md`) |

## Commands
- Install (macOS/Linux, one-time): `./install.sh` (`--yes`, `--no-models`, `--dev` for Playwright browser)
- Run all: `./init.sh` (`--no-speech` to skip Python service; first run builds `speech/.venv` with uv)
- Backend: `cd backend && go run ./cmd/server` · test `go test ./...` · vet `go vet ./...`
- Frontend: `cd frontend && npm run dev` · build `npm run build` · lint `npm run lint`
- Speech: `speech/.venv/bin/python speech/server.py` · test `cd speech && python3 -m unittest -q` · lint `uvx ruff check --target-version py39 speech --exclude speech/.venv`
- E2E: `cd frontend && npx playwright test` (starts `init.sh`; needs models + logged-in `claude` CLI) → update `docs/TEST-RESULTS.md`
- Boundaries: `./scripts/check-boundaries.sh`
- Band scorer eval: `./scripts/eval.sh band` (Claude CLI, ~1 min; gates ordering + consistency, see `docs/TEST.md`)
- Reading data: `python3 -I scripts/convert-reading.py resources/reading/cambridge-1.overrides.json` (poppler; `--self-test`) then `cd backend && go run ./cmd/reading-explain` (Claude, resumable)

## Rules
- Respect `docs/BOUNDARIES.md` (enforced by `scripts/check-boundaries.sh`). Frontend → `/api/*` only; only Go calls speech and Claude.
- Logging: structured JSON only. Go: `log/slog` via `internal/logging`. Python: `speech/log.py`. No print/Println for runtime logs.
- TTS text chunking lives only in `speech/chunking.py` (`chunk_text`, max 300 chars, sentence-first).
- Go: stdlib first; no web framework. Only dependency: `modernc.org/sqlite` (used by `internal/store` only). Config via env (`PORT`, `RESOURCES_DIR`, `SPEECH_URL`, `CLAUDE_BIN`, `CLAUDE_MODEL`, `CLAUDE_SCORE_MODEL`, `CACHE_DIR`, `DB_PATH`); speech: `ASR_MODEL` (default `small.en`).
- ASR never receives the target phrase (no prompt/hotwords). Scoring lives only in Go `internal/score`.
- Speech service stays dependency-light: only what `speech/requirements.txt` / `environment.yml` install.
- Tutor replies: `claude -p` with `--tools "" --setting-sources "" --strict-mcp-config`, cwd = temp dir. Never give it tools.
- Keep `CLAUDE.md` and `AGENTS.md` identical — edit one, copy to the other.

## UI design
1. `docs/DESIGN.md` is the visual source of truth (hand-drawn sketch-note, light only). Read it before any UI change.
2. Claude Code: load the `ui-ux-pro-max` skill for UX/accessibility rules and run its pre-delivery checklist. DESIGN.md wins on conflict (ignore its suggested style/palette); don't persist a `design-system/` folder. Other agents: DESIGN.md + the checklist below.
3. All styles in `frontend/src/index.css`: use its `:root` tokens, no raw hex outside `:root`. Icons: `lucide-react` with `aria-hidden` (no emoji or ▶/← glyphs). Fonts: `@fontsource` (Patrick Hand, Kalam, JetBrains Mono), no CDN.
4. Checklist: contrast ≥ 4.5:1, visible `:focus-visible`, targets ≥ 44px, `prefers-reduced-motion`, no horizontal scroll at 375px, keep every `data-testid`/aria-label the e2e specs use.
5. Verify: `npm run build && npm run lint`, `npx playwright test`, screenshots at 375px and 1280px; the user confirms the `[ui]` checklist.

## Model routing
Opus 5.5 (main session) = orchestrator and the only reasoner. Haiku subagents do light work only:
`handoff-writer` (handoff + PROGRESS entry), `doc-scribe` (write up decided plans, summaries, commit-msg drafts, doc chores).
Never delegate design, code, debugging, review or decisions. Review Haiku output before keeping it.
Non-Claude-Code agents: do these tasks yourself. Full policy: `docs/ORCHESTRATION.md`.

## Session workflow
1. Read `SESSION_HANDOFF.md` first, then `PROGRESS.md` and `feature-lists.json`.
2. Run `./init.sh` (or `npx playwright test`), confirm health checks (see `docs/TEST.md`).
3. Pick ONE feature with `"passes": false`, build it, verify end-to-end.
4. Set `"passes": true` only when all its steps pass: `[api]` automated, `[ui]` user-confirmed checklist, `[eval]` `scripts/eval.sh` gate (`docs/TEST.md`). Respect `blocked_by`. Never delete feature entries.
5. Delegate `handoff-writer` (Haiku) to append the `PROGRESS.md` entry and overwrite `SESSION_HANDOFF.md`; review its diff.
6. Go through `clean-state-checklist.md`. Commit.
