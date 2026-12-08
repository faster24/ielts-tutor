import { useEffect, useRef, useState } from 'react'
import TopicSessionPage from './TopicSessionPage'
import { getTopic, listTopics, questionAudioUrl, type Topic, type TopicSummary } from '../api/topics'

export default function TopicListPage() {
  const [topics, setTopics] = useState<TopicSummary[]>([])
  const [open, setOpen] = useState<Topic | null>(null)
  const [error, setError] = useState('')
  const [testing, setTesting] = useState(false)
  const player = useRef<HTMLAudioElement>(null)

  function play(topicId: string, qid: string) {
    const a = player.current
    if (!a) return
    a.src = questionAudioUrl(topicId, qid)
    a.play().catch(() => setError('Could not play the question audio.'))
  }

  useEffect(() => {
    listTopics().then(setTopics, (e: Error) => setError(e.message))
  }, [])

  async function choose(id: string) {
    setError('')
    try {
      setOpen(await getTopic(id))
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  if (open && testing) return <TopicSessionPage topic={open} onExit={() => setTesting(false)} />

  return (
    <main className="conversation">
      <h1>Speaking topics</h1>
      <p className="hint">Pick a topic. The examiner will ask you its questions, then give you an estimated band.</p>
      {error && (
        <p role="alert" className="error" data-testid="error">
          {error}
        </p>
      )}
      {open ? (
        <section data-testid="topic-detail">
          <button type="button" className="replay" onClick={() => setOpen(null)}>
            ← All topics
          </button>
          <h2>{open.title}</h2>
          <button type="button" className="talk" onClick={() => setTesting(true)} data-testid="open-test">
            Start test
          </button>
          <ol>
            {open.questions.map((q) => (
              <li key={q.id}>
                {q.text}{' '}
                <button type="button" className="replay" onClick={() => play(open.id, q.id)} aria-label={`Play question ${q.id}`}>
                  ▶ Play
                </button>
              </li>
            ))}
          </ol>
          <audio ref={player} data-testid="question-audio" />
        </section>
      ) : (
        <ul className="topics" data-testid="topic-list">
          {topics.map((t) => (
            <li key={t.id}>
              <button type="button" className="topic" onClick={() => choose(t.id)}>
                <span>{t.title}</span>
                <span className="who">{t.questionCount} questions</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}
