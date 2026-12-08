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
  followUp?: { text: string; audio: string; audioType: string } // examiner asks this after a short answer
}

/** Upload one spoken answer; returns its transcript and speaking features (no feedback). */
export async function sendAnswer(topicId: string, qid: string, audio: Blob, isFollowUp = false): Promise<Answer> {
  const form = new FormData()
  form.append('qid', qid)
  if (isFollowUp) form.append('followUp', '1')
  form.append('audio', audio, 'answer.webm')
  const res = await fetch(`/api/topics/${encodeURIComponent(topicId)}/answers`, { method: 'POST', body: form })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as Answer
}
