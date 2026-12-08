import { useRef, useState } from 'react'
import { AlertCircle, LoaderCircle, MessagesSquare, Mic, Play, Square } from 'lucide-react'
import { audioUrl, talk, type Turn } from '../api/talk'
import { useRecorder } from '../hooks/useRecorder'

interface Message extends Turn {
  audio?: string
}

type Status = 'idle' | 'recording' | 'thinking'

export default function ConversationPage() {
  const [messages, setMessages] = useState<Message[]>([])
  const [thinking, setThinking] = useState(false)
  const [error, setError] = useState('')
  const player = useRef<HTMLAudioElement>(null)

  const { recording, start, stop } = useRecorder(async (blob) => {
    setThinking(true)
    try {
      const history = messages.map(({ role, text }) => ({ role, text }))
      const res = await talk(blob, history)
      const url = audioUrl(res.audio, res.audioType)
      setMessages((m) => [...m, { role: 'learner', text: res.transcript }, { role: 'tutor', text: res.reply, audio: url }])
      if (player.current) {
        player.current.src = url
        player.current.play().catch(() => {}) // autoplay may be blocked; replay button stays available
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setThinking(false)
    }
  })

  const status: Status = recording ? 'recording' : thinking ? 'thinking' : 'idle'
  const label = { idle: 'Start talking', recording: 'Stop and send', thinking: 'Thinking…' }[status]
  const Icon = { idle: Mic, recording: Square, thinking: LoaderCircle }[status]

  async function onTalk() {
    setError('')
    if (recording) return stop()
    try {
      await start()
    } catch {
      setError('Microphone not available. Please allow microphone access.')
    }
  }

  return (
    <main className="conversation">
      <h1>Speak</h1>
      <p className="hint">Press the button, say something in English, then press it again. Your tutor will answer out loud.</p>

      {messages.length === 0 && (
        <div className="empty">
          <MessagesSquare aria-hidden size={56} strokeWidth={1.5} />
          <span>No messages yet. Say hello, or tell your tutor about your day.</span>
        </div>
      )}

      <ol className="messages" aria-live="polite">
        {messages.map((m, i) => (
          <li key={i} className={`msg ${m.role}`} data-testid={`msg-${m.role}`}>
            <span className="who">{m.role === 'learner' ? 'You' : 'Tutor'}</span>
            <span className="text">{m.text}</span>
            {m.audio && (
              <button type="button" className="replay" onClick={() => new Audio(m.audio).play()} aria-label="Replay tutor reply">
                <Play aria-hidden size={16} /> Replay
              </button>
            )}
          </li>
        ))}
      </ol>

      {error && (
        <p role="alert" className="error" data-testid="error">
          <AlertCircle aria-hidden size={18} />
          {error}
        </p>
      )}

      <div className="talk-dock">
        <button type="button" className={`talk ${status}`} onClick={onTalk} disabled={thinking} data-testid="talk-button" data-status={status}>
          <Icon aria-hidden size={22} fill={status === 'recording' ? 'currentColor' : 'none'} />
          {label}
        </button>
      </div>
      <audio ref={player} data-testid="reply-audio" />
    </main>
  )
}
