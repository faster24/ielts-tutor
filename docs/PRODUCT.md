# Product

## Goal
Help beginner–intermediate English learners (≈ CEFR A2–B1: read English, speak hesitantly) speak phrases
**more clearly and confidently**, offline, with content we author ourselves.

## Users
One learner on their own machine. No accounts, no cloud services. Runs via `./init.sh`.

## MVP (redefined by the user 2026-12-07): voice conversation demo
Learner speaks → speech recognition turns it into text → **Claude (via Claude Code CLI)** answers as a friendly
tutor → the reply is spoken back with Kokoro. Done = usable demo, verified end-to-end with Playwright.

## Phase 2: practice loop (after MVP)
1. **Pick** a lesson.
2. **Listen** — phrase spoken by Kokoro TTS.
3. **Repeat** — learner records themselves (max 15 s).
4. **Feedback** — each target word marked ok / missed / wrong / unclear, plus extra words; score and pass (≥ 80 %).
5. Retry or move on. Attempts are saved so progress shows over time.

## MVP success criteria (voice conversation)
| # | Criterion | How it is checked |
|---|-----------|-------------------|
| 1 | Learner speaks in the browser and sees their words transcribed | Playwright `conversation.spec.ts` |
| 2 | Claude replies in simple English and the reply is spoken aloud | Playwright + `api.spec.ts` (WAV returned, plays) |
| 3 | Multi-turn: the conversation keeps context | Playwright (2 turns) + Go unit test of history |
| 4 | Bad uploads rejected cleanly (413/415/422), service keeps running | `api.spec.ts` + Go unit tests |
| 5 | Runtime, lint and all tests green | Tier 1 + E2E, results in `docs/TEST-RESULTS.md` |

## Phase 2 success criteria (practice loop)
| # | Criterion | How it is checked |
|---|-----------|-------------------|
| 1 | A learner completes a full lesson (listen → record → feedback) with no errors | API tests + manual UI checklist (`docs/TEST.md`) |
| 2 | Phrase audio is fast: p95 < 1.5 s cold (first synthesis), < 100 ms cached | automated latency check in API tests |
| 3 | Feedback is trustworthy on real speech: false pass ≤ 5 %, false fail ≤ 10 %, per-word label accuracy ≥ 90 % | scorer eval on 30 real labeled clips (`scripts/eval.sh`) |

TTS audio quality is **not** measured — we trust Kokoro.

## In MVP scope
Lessons from `resources/lessons/` (with focus words), TTS playback with cache, recording, local word-level
speech recognition (faster-whisper), word-level feedback, attempt history in SQLite.

## Later
Phoneme-level pronunciation scoring, learner-improvement trend metrics, Playwright E2E with fake mic,
IPA / translations in lessons.

## Non-goals
Cloud TTS/ASR (Claude replies are the one cloud call, by user decision), multi-user or hosted deployment, accounts, mobile apps,
exam (IELTS/TOEFL) grading.
