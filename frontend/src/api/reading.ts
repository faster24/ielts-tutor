export type Module = 'academic' | 'general'
export type Mode = 'exam' | 'practice'

export interface ReadingSummary {
  id: string
  title: string
  module: Module
  book: string
  questionCount: number
  timeLimitSec: number
  attempts: number
  bestBand: number
}

export interface Option {
  key: string
  text?: string
}
export interface Question {
  n: number
  text?: string
  options?: Option[] // mcq only
}
export type GroupType = 'choice' | 'mcq' | 'multi' | 'gap' | 'short'
export interface Group {
  kind: string
  type: GroupType
  range: [number, number]
  title?: string
  rubric: string
  text?: string // gap: blanks written {n}
  table?: string[][]
  options?: Option[]
  pick?: number
  maxWords?: number
  image?: string
  questions: Question[]
}
export interface Paragraph {
  label?: string
  text: string
  heading?: boolean
}
export interface Part {
  title: string
  paragraphs: Paragraph[]
  groups: Group[]
}
export interface ReadingTest {
  id: string
  title: string
  module: Module
  book?: string
  timeLimitSec: number
  parts: Part[]
}

export type HighlightColor = 'yellow' | 'green' | 'pink'
/** A highlight over paragraph text [start, end) in characters; a note hangs on a highlight. */
export interface Highlight {
  id: string
  part: number
  para: number
  start: number
  end: number
  color: HighlightColor
  note?: string
}
export interface Annotations {
  highlights: Highlight[]
}

export interface Explanation {
  part: number
  paragraph: number // -1: nothing to quote (e.g. NOT GIVEN)
  quote?: string
  approach: string
}
export interface Mark {
  n: number
  part: number
  kind: string
  given: string
  correct: boolean
  answer: string[]
  explain?: Explanation
}
export interface Tally {
  key: string
  correct: number
  total: number
}
export interface Result {
  score: number
  total: number
  band: number
  parts: Tally[]
  kinds: Tally[]
  marks: Mark[]
}
export interface Attempt {
  id: number
  testId: string
  testTitle: string
  module: Module
  mode: Mode
  elapsedSec: number
  overtime: boolean
  createdAt: string
  answers: Record<string, string>
  annotations?: Annotations
  result: Result
}
export interface AttemptSummary {
  id: number
  testId: string
  testTitle: string
  band: number
  score: number
  total: number
  createdAt: string
}

async function call<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as T
}
const post = (body: unknown): RequestInit => ({
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
})

export const listReadingTests = () => call<ReadingSummary[]>('/api/reading/tests')
export const getReadingTest = (id: string) => call<ReadingTest>(`/api/reading/tests/${encodeURIComponent(id)}`)
export const readingImageUrl = (name: string) => `/api/reading/img/${encodeURIComponent(name)}`
export const listAttempts = (testId = '') =>
  call<AttemptSummary[]>(`/api/reading/attempts${testId ? `?test=${encodeURIComponent(testId)}` : ''}`)
export const getAttempt = (id: number) => call<Attempt>(`/api/reading/attempts/${id}`)

export const submitReading = (
  testId: string,
  sheet: { answers: Record<string, string>; mode: Mode; elapsedSec: number; overtime: boolean; annotations: Annotations },
) => call<Attempt>(`/api/reading/tests/${encodeURIComponent(testId)}/submit`, post(sheet))

/** "Ask more": a fresh explanation of why the learner's own answer was wrong (Claude, a few seconds). */
export const explainMore = (attemptId: number, n: number) =>
  call<{ explanation: string }>(`/api/reading/attempts/${attemptId}/questions/${n}/explain`, post({}))

export const KIND_LABELS: Record<string, string> = {
  tfng: 'True / False / Not Given',
  ynng: 'Yes / No / Not Given',
  headings: 'Matching headings',
  matching: 'Matching',
  'matching-info': 'Matching information',
  classification: 'Classification',
  mcq: 'Multiple choice',
  multi: 'Choose several',
  summary: 'Summary completion',
  table: 'Table completion',
  flowchart: 'Flow-chart completion',
  diagram: 'Diagram labelling',
  sentence: 'Sentence completion',
  short: 'Short answer',
}
