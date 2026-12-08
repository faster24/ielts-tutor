import { useEffect, useRef, useState } from 'react'
import TopicSessionPage from './TopicSessionPage'
import ReportPage from './ReportPage'
import {
  getSession,
  getTopic,
  listSessions,
  listTopics,
  questionAudioUrl,
  type Report,
  type SessionSummary,
  type Topic,
  type TopicSummary,
} from '../api/topics'

export default function TopicListPage() {
  const [topics, setTopics] = useState<TopicSummary[]>([])
  const [open, setOpen] = useState<Topic | null>(null)
  const [error, setError] = useState('')
  const [testing, setTesting] = useState(false)
  const [sessions, setSessions] = useState<SessionSummary[]>([])
  const [pastReport, setPastReport] = useState<Report | null>(null)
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

  // Refresh saved tests on load and whenever the learner comes back from a test.
  useEffect(() => {
    if (!testing) listSessions().then(setSessions, (e: Error) => setError(e.message))
  }, [testing])

  // Newest first from the API, so the first one seen per topic is the latest.
  const lastBand = new Map<string, number>()
  for (const x of sessions) if (!lastBand.has(x.topicId)) lastBand.set(x.topicId, x.overall)

  async function openPast(id: number) {
    setError('')
    try {
      setPastReport(await getSession(id))
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  async function choose(id: string) {
    setError('')
    try {
      setOpen(await getTopic(id))
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  if (open && testing) return <TopicSessionPage topic={open} onExit={() => setTesting(false)} />
  if (pastReport)
    return (
      <main className="conversation">
        <button type="button" className="replay" onClick={() => setPastReport(null)}>
          ← All topics
        </button>
        <h1>{pastReport.topicTitle}</h1>
        <ReportPage report={pastReport} />
      </main>
    )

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
                <span className="who">
                  {lastBand.has(t.id) && (
                    <span className="last-band" data-testid={`last-band-${t.id}`}>
                      Last band {lastBand.get(t.id)!.toFixed(1)} ·{' '}
                    </span>
                  )}
                  {t.questionCount} questions
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      {!open && sessions.length > 0 && (
        <section data-testid="past-tests">
          <h2>Past tests</h2>
          <ul className="topics">
            {sessions.slice(0, 10).map((x) => (
              <li key={x.id}>
                <button type="button" className="topic" onClick={() => openPast(x.id)} data-testid="past-test">
                  <span>{x.topicTitle || x.topicId}</span>
                  <span className="who">
                    Band {x.overall.toFixed(1)} · {new Date(x.createdAt).toLocaleString()}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </main>
  )
}
