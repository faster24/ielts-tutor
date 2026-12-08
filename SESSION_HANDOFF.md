# Session Handoff

> Overwrite this file at the end of every session. It is a snapshot for the next agent, not a log
> (history goes in `PROGRESS.md`). Keep it short.

**Last updated:** 2026-12-08 — Session 4: `ui-design` restyle, `install.sh`, ASR benchmark (committed; user UI check pending)

## State right now
- Last commit: `feat: sketch-note UI per DESIGN.md and install.sh` (session 4), on `main` (created from `master`).
- `ui-design` (session 4): whole frontend restyled to the hand-drawn sketch-note look in `docs/DESIGN.md`.
  - Tokens in `frontend/src/index.css` `:root` (no raw hex outside `:root`); notebook-paper background.
  - Fonts self-hosted via @fontsource: Patrick Hand (body), Kalam (headings), JetBrains Mono (numbers).
  - lucide-react icons replace the ▶ and ← glyphs.
  - Speech-bubble messages; learner messages are yellow sticky notes.
  - Red Talk button; blue button with pulsing ring while recording.
  - Taped question card; circled overall band; sticky-note "stronger answer".
  - Skeleton shimmer while finishing or scoring; empty state on Free talk; `prefers-reduced-motion` respected.
  - Topic detail: Start test moved below the question list.
  - No other behaviour change.
- Button accessible names changed: "← All topics" → "All topics", "← Leave test" → "Leave test". `frontend/e2e/topics.spec.ts` updated.
- `CLAUDE.md` and `AGENTS.md`: new "UI design" section (DESIGN.md is the visual source of truth; ui-ux-pro-max skill for UX rules and checklist; DESIGN.md wins on conflict). Install command added under Commands.
- `install.sh` (new): macOS Apple Silicon and Linux. Checks or offers to install Go >= 1.21, Node ^20.19 || >= 22.12, uv, Claude CLI (brew / apt / dnf / pacman / zypper). Builds `speech/.venv` (CPU torch), runs `npm ci`, `go mod download` and build, pre-downloads Kokoro and Whisper models. Flags: `--yes`, `--no-models`, `--dev` (Playwright chromium). README updated.
- ASR benchmark (`distil-small.en` vs `small.en`, synthetic clips): distil is faster with the same words.
  - 4.5 s clip: 2.1 s vs 2.7 s (~22% faster).
  - 18.5 s clip: 8.4 s vs 15.8 s (~47% faster).
  - Default stays `small.en`.
- Feature status: `ui-design` passes:false (user checklist not confirmed). All other entries unchanged from session 3: `question-audio`, `topic-answer`, `follow-up`, `band-score`, `session-history`, `async-answers`, `tts-prewarm` passes:false (waiting for the user's manual check); `band-eval` passes:false (blocked by band-score).
- Verification (session 4): `npm run build` and `npm run lint` clean. Full Playwright run 13/14. The one failure was a stale `← Leave test` selector in the session test, now fixed; rerun of the 2 session UI tests passed 2/2. Screenshots at 375px and 1280px with mocked API: no horizontal overflow; focus ring visible. Recorded in `docs/TEST-RESULTS.md`.
- Branch: a `main` branch was created from `master` at the end of this session. Work continues on `main`.

## In progress
- Nothing half-done in code.
- `ui-design` waits for the user's per-screen check at 375px and 1280px.

## Blockers / environment
- `resources/lessons/Speaking part 1.pdf` is the user's third-party file. It is deliberately NOT committed and is left untracked.
- `data/speak.db` has 2 test sessions (hometown, ids 2–3) from an earlier E2E run that reused a manually started stack. Not deleted; waiting for the user's decision.
- ASR on CPU is about the answer length with `small.en` (accepted by the user; shown as progress in the UI).
- `install.sh` is tested on Linux only. Not tested on macOS or on non-apt distros other than the Linux run.
- Not verified: real microphone and human speech (fake mic fixture only). Conda env path (Python 3.9 spec) untested.
- `scripts/eval.sh band` needs the logged-in `claude` CLI (sonnet), about 24 calls per run.

## Next session: start here
1. User checks `ui-design` on each screen at 375px and 1280px: nav, Free talk (empty, recording, messages), topic list and past tests, topic detail, session question and timer, finishing and scoring skeleton, report; keyboard focus visible. Set `passes: true` only if confirmed.
2. Decide on `distil-small.en` after testing real learner recordings (`ASR_MODEL` env). No default change until then.
3. User manual UI check of the topic features with a real microphone (`question-audio`, `topic-answer`, `follow-up`, `async-answers`, `tts-prewarm`, `band-score`, `session-history`; then `band-eval` after `band-score`).
4. User decides about the 2 test sessions in `data/speak.db` (ids 2–3).
5. Later: more topics; human-labelled band accuracy; Phase 3 phrase practice (`lesson-list`, …); user records 30 clips for `eval-dataset`.

## Gotchas
- First `./init.sh` run downloads torch and models (several minutes; HF cache).
- `pkill -f` with a pattern that appears in your own command kills your shell. Anchor patterns, e.g. `'^\.venv/bin/python server\.py$'`.
- Playwright `webServer` starts `./init.sh`, and `reuseExistingServer: true` means it reuses servers already running. Stop any manually started `./init.sh` first (ports 8001, 8080, 5173), or E2E tests the old Go build.
- A manually started `./init.sh` that Playwright reuses still uses `data/speak.db`, not `data/e2e.db`. Stop it before E2E.
- `go run` leaves a child binary at `~/.cache/go-build/.../server` that keeps holding :8080. Kill that too.
- faster-whisper's own `decode_audio` is broken with PyAV >= 15. Keep `engines.decode_audio`.
- ruff must use `--target-version py39` to stay compatible with the conda spec.
- `claude` CLI must be logged in, or replies fail.
- `scripts/eval.sh band` calls the real Claude CLI (sonnet), about 24 calls per run. Run it after changing the scoring prompt, `CLAUDE_SCORE_MODEL` or `internal/score`.
- No raw hex colours outside `:root` in `frontend/src/index.css`. Use tokens and lucide icons (see `docs/DESIGN.md`).
- `CLAUDE.md` and `AGENTS.md` must stay identical.
