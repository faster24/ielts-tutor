export type Role = 'learner' | 'tutor'
export interface Turn {
  role: Role
  text: string
}
export interface TalkResult {
  transcript: string
  reply: string
  audio: string // base64 WAV
  audioType: string
  timingsMs: Record<string, number>
}

/** Send one learner recording plus recent history; get transcript, tutor reply and reply audio. */
export async function talk(audio: Blob, history: Turn[]): Promise<TalkResult> {
  const form = new FormData()
  form.append('audio', audio, 'speech.webm')
  form.append('history', JSON.stringify(history.slice(-10)))
  const res = await fetch('/api/talk', { method: 'POST', body: form })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`)
  return body as TalkResult
}

export function audioUrl(base64: string, type: string): string {
  const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0))
  return URL.createObjectURL(new Blob([bytes], { type }))
}
