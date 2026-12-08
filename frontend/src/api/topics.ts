export interface TopicSummary {
  id: string
  title: string
  questionCount: number
}
export interface Topic {
  id: string
  title: string
  questions: { id: string; text: string }[]
}

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url)
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as T
}

export const listTopics = () => getJSON<TopicSummary[]>('/api/topics')
export const getTopic = (id: string) => getJSON<Topic>(`/api/topics/${encodeURIComponent(id)}`)

export const questionAudioUrl = (topicId: string, qid: string) =>
  `/api/topics/${encodeURIComponent(topicId)}/questions/${encodeURIComponent(qid)}/audio`

export interface Features {
  words: number
  spanS: number
  wpm: number
  longPauses: number
  meanPauseS: number
  meanConfidence: number
  lowConfidence: string[]
}
export interface Answer {
  qid: string
  transcript: string
  durationS: number
  features: Features
}

/** Upload one spoken answer; returns its transcript and speaking features (no feedback). */
export async function sendAnswer(topicId: string, qid: string, audio: Blob): Promise<Answer> {
  const form = new FormData()
  form.append('qid', qid)
  form.append('audio', audio, 'answer.webm')
  const res = await fetch(`/api/topics/${encodeURIComponent(topicId)}/answers`, { method: 'POST', body: form })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as Answer
}

export interface Criterion {
  key: 'fc' | 'lr' | 'gra' | 'p'
  name: string
  band: number
  reason: string
}
export interface ReportAnswer {
  qid: string
  question: string
  isFollowUp: boolean
  transcript: string
  features: Features
  notes: string
  better: string
}
export interface Report {
  topicId: string
  topicTitle: string
  overall: number
  criteria: Criterion[]
  answers: ReportAnswer[]
  disclaimer: string
}

/** Score a finished test: every answer with its question and speaking features. Takes ~20-60 s (Claude). */
export async function scoreSession(
  topicId: string,
  answers: { qid: string; isFollowUp: boolean; question: string; transcript: string; features: Features }[],
): Promise<Report> {
  const res = await fetch(`/api/topics/${encodeURIComponent(topicId)}/score`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answers }),
  })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as Report
}

export interface SessionSummary {
  id: number
  topicId: string
  topicTitle: string
  overall: number
  createdAt: string
}

export const listSessions = () => getJSON<SessionSummary[]>('/api/sessions')
export const getSession = (id: number) => getJSON<Report>(`/api/sessions/${id}`)

/** The examiner's scripted follow-up lines ("Why is that?" …). */
export const listFollowUps = () => getJSON<string[]>('/api/followups')
export const followUpAudioUrl = (n: number) => `/api/followups/${n}/audio`
