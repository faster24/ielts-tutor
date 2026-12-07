# Clean State Checklist

Run through this **before ending every session**. The next session must be able to start with `./init.sh` and nothing surprising.
Anything that can't be ticked → write why in `SESSION_HANDOFF.md`.

## Code
- [ ] `cd backend && gofmt -l . && go vet ./... && go test ./...` — no output from gofmt, all pass
- [ ] `cd tts && python3 -m unittest -q` — all pass
- [ ] `cd frontend && npm run lint && npm run build` — pass
- [ ] `./scripts/check-boundaries.sh` — prints `boundaries ok`
- [ ] No debug leftovers: `print(`, `fmt.Println`, `console.log`, commented-out code, `TODO` without context

## Runtime
- [ ] `./init.sh` starts; health checks in `docs/TEST.md` all return ok
- [ ] All dev processes stopped (no stray servers on :5173, :8080, :8001)
- [ ] No generated junk committed (`*.wav`, `dist/`, `node_modules/`, `__pycache__/`)

## Tracking
- [ ] `feature-lists.json` — `passes: true` only for features verified end-to-end; still valid JSON
- [ ] `PROGRESS.md` — session entry appended
- [ ] `SESSION_HANDOFF.md` — overwritten with current state, blockers, next steps (Haiku draft, Opus reviewed)
- [ ] `CLAUDE.md` and `AGENTS.md` identical (`diff CLAUDE.md AGENTS.md`)
- [ ] Docs match code (API table in `docs/ARCHITECTURE.md`, rules in `docs/BOUNDARIES.md`)

## Git
- [ ] `git status` clean — everything committed with a descriptive message
