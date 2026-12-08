import { useEffect, useState } from 'react'
import { getTopic, listTopics, type Topic, type TopicSummary } from '../api/topics'

export default function TopicListPage() {
  const [topics, setTopics] = useState<TopicSummary[]>([])
  const [open, setOpen] = useState<Topic | null>(null)
  const [error, setError] = useState('')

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
          <ol>
            {open.questions.map((q) => (
              <li key={q.id}>{q.text}</li>
            ))}
          </ol>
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
