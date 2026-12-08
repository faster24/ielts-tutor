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
