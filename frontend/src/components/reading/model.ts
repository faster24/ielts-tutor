import type { Group, Highlight, Mode, ReadingTest } from '../../api/reading'

/** Highlights never overlap: adding one trims or splits any it covers (a note stays on the left piece). */
export function addHighlight(list: Highlight[], h: Highlight): Highlight[] {
  return [...clearRange(list, h.part, h.para, h.start, h.end), h]
}

export function clearRange(list: Highlight[], part: number, para: number, start: number, end: number): Highlight[] {
  const out: Highlight[] = []
  for (const x of list) {
    if (x.part !== part || x.para !== para || x.end <= start || x.start >= end) {
      out.push(x)
      continue
    }
    if (x.start < start) out.push({ ...x, end: start })
    if (x.end > end) out.push({ ...x, id: `${x.id}r`, start: end, note: x.start < start ? undefined : x.note })
  }
  return out
}

export interface Segment {
  start: number
  end: number
  hl?: Highlight
  evidence: boolean
}

/** Cut paragraph text at every highlight / evidence edge so each piece renders as one span. */
export function segments(len: number, hls: Highlight[], evidence?: { start: number; end: number }): Segment[] {
  const cuts = new Set([0, len])
  for (const h of hls) cuts.add(h.start).add(h.end)
  if (evidence) cuts.add(evidence.start).add(evidence.end)
  const xs = [...cuts].filter((x) => x >= 0 && x <= len).sort((a, b) => a - b)
  const out: Segment[] = []
  for (let i = 0; i + 1 < xs.length; i++) {
    const [start, end] = [xs[i], xs[i + 1]]
    out.push({
      start,
      end,
      hl: hls.find((h) => h.start <= start && h.end >= end),
      evidence: !!evidence && evidence.start <= start && evidence.end >= end,
    })
  }
  return out
}

/** Question number -> index of its part. */
export function partOf(test: ReadingTest, n: number): number {
  return Math.max(0, test.parts.findIndex((p) => p.groups.some((g) => n >= g.range[0] && n <= g.range[1])))
}

export function allNumbers(test: ReadingTest): number[] {
  return test.parts.flatMap((p) => p.groups.flatMap((g) => g.questions.map((q) => q.n)))
}

/** "Choose THREE": the chosen letters, sorted, fill the group's numbers in order. */
export function multiAnswers(g: Group, chosen: string[]): Record<string, string> {
  const sorted = [...chosen].sort()
  return Object.fromEntries(g.questions.map((q, i) => [String(q.n), sorted[i] ?? '']))
}

// ---------- saved draft (localStorage) ----------

/** Everything needed to carry on after a reload. Exam clock = wall clock since startedAt (never pauses). */
export interface Draft {
  v: 1
  mode: Mode
  startedAt: number
  elapsedMs: number // practice: time banked before the current run
  runningSince: number | null // practice: null while paused
  answers: Record<string, string>
  flags: number[]
  highlights: Highlight[]
  part: number
}

const draftKey = (testId: string) => `reading:draft:${testId}`

export function loadDraft(testId: string): Draft | null {
  try {
    const d = JSON.parse(localStorage.getItem(draftKey(testId)) ?? 'null')
    return d?.v === 1 ? (d as Draft) : null
  } catch {
    return null
  }
}
export const saveDraft = (testId: string, d: Draft) => localStorage.setItem(draftKey(testId), JSON.stringify(d))
export const clearDraft = (testId: string) => localStorage.removeItem(draftKey(testId))

export function newDraft(mode: Mode, now = Date.now()): Draft {
  return { v: 1, mode, startedAt: now, elapsedMs: 0, runningSince: now, answers: {}, flags: [], highlights: [], part: 0 }
}

export function elapsedMs(d: Draft, now = Date.now()): number {
  if (d.mode === 'exam') return now - d.startedAt
  return d.elapsedMs + (d.runningSince === null ? 0 : now - d.runningSince)
}

export function clock(ms: number): string {
  const s = Math.max(0, Math.round(Math.abs(ms) / 1000))
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
}

// ---------- reader settings ----------

export type Size = 's' | 'm' | 'l'
export type Font = 'sans' | 'serif' | 'mono' | 'hand'
export type Theme = 'paper' | 'bw' | 'wb' | 'yb' | 'cream'
export interface Settings {
  size: Size
  font: Font
  theme: Theme
  split: number // passage width, % of the screen (desktop)
}
export const DEFAULT_SETTINGS: Settings = { size: 'm', font: 'sans', theme: 'paper', split: 50 }
export const FONTS: { key: Font; label: string }[] = [
  { key: 'sans', label: 'Sans' },
  { key: 'serif', label: 'Serif' },
  { key: 'mono', label: 'Mono' },
  { key: 'hand', label: 'Handwritten' },
]
export const THEMES: { key: Theme; label: string }[] = [
  { key: 'paper', label: 'Paper' },
  { key: 'bw', label: 'Black on white' },
  { key: 'wb', label: 'White on black' },
  { key: 'yb', label: 'Yellow on black' },
  { key: 'cream', label: 'Cream' },
]

export function loadSettings(): Settings {
  try {
    return { ...DEFAULT_SETTINGS, ...JSON.parse(localStorage.getItem('reading:settings') ?? '{}') }
  } catch {
    return DEFAULT_SETTINGS
  }
}
export const saveSettings = (s: Settings) => localStorage.setItem('reading:settings', JSON.stringify(s))
