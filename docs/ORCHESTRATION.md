# Multi-agent Orchestration

One rule: **Opus reasons, Haiku drafts.**

| Role | Model | How |
|------|-------|-----|
| Orchestrator + reasoner | Opus 5.5 (main Claude Code session) | you talk to it |
| Light workers | Haiku (Claude Code subagents) | `.claude/agents/*.md` with `model: haiku`; Opus delegates via the Agent tool |

Both run in the same session: the main session stays on Opus; each delegated subagent runs on Haiku in its own
context and returns only its result. Same Claude login and plan — no API key, no extra service.

## Agents
| Agent | Does | May write |
|-------|------|-----------|
| `handoff-writer` | end-of-session `SESSION_HANDOFF.md` + `PROGRESS.md` entry | those two files |
| `doc-scribe` | format a decided plan, summaries, commit-message drafts, doc chores | `docs/`, files named in the brief |

## Routing policy
| Delegate to Haiku | Never delegate — Opus only |
|---|---|
| Draft handoff, PROGRESS entry | Architecture and design decisions |
| Write up a plan Opus already decided | Writing, fixing or refactoring code |
| Summarize a diff, log or file | Debugging, root-cause analysis |
| Draft a commit message | Code review, security, boundary changes |
| Repetitive doc chores | Picking the next feature, setting `passes: true` |
| | Anything that needs judgment |

- Give the subagent everything it needs in the prompt — it starts with no conversation context.
- Opus reviews every Haiku output (`git diff`) before it is kept or committed.
- If Haiku's output is wrong or the task turned out to need judgment, Opus does it itself.

## Limits
- `tools:` limits which tools an agent has, not which paths — path rules live in each agent's prompt; Opus review is the backstop.
- Haiku runs still count against the same Claude plan usage (cheaper than Opus).
- Only Claude Code reads `.claude/agents/`. Other agents reading `AGENTS.md` do these tasks themselves.
