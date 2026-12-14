import { useEffect, useState, type CSSProperties } from 'react'
import { AlertCircle, ArrowLeft, Clock, GraduationCap, Timer } from 'lucide-react'
import ReadingTestPage from './ReadingTestPage'
import { clearDraft, loadDraft, newDraft, type Draft } from '../components/reading/model'
import {
  getAttempt,
  getReadingTest,
  listAttempts,
  listReadingTests,
  type Attempt,
  type AttemptSummary,
  type Mode,
  type ReadingSummary,
  type ReadingTest,
} from '../api/reading'

type View = { kind: 'list' } | { kind: 'start'; test: ReadingTest } | { kind: 'exam'; test: ReadingTest; draft: Draft } | { kind: 'review'; test: ReadingTest; attempt: Attempt }

export default function ReadingListPage() {
  const [tests, setTests] = useState<ReadingSummary[]>([])
  const [attempts, setAttempts] = useState<AttemptSummary[]>([])
  const [view, setView] = useState<View>({ kind: 'list' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (view.kind !== 'list') return
    Promise.all([listReadingTests(), listAttempts()])
      .then(([t, a]) => {
        setTests(t)
        setAttempts(a)
      })
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false))
  }, [view.kind])

  async function open(id: string) {
    setError('')
    try {
      setView({ kind: 'start', test: await getReadingTest(id) })
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  async function openAttempt(a: AttemptSummary) {
    setError('')
    try {
      const [test, attempt] = await Promise.all([getReadingTest(a.testId), getAttempt(a.id)])
      setView({ kind: 'review', test, attempt })
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  if (view.kind === 'exam')
    return (
      <ReadingTestPage
        key={view.draft.startedAt}
        test={view.test}
        draft={view.draft}
        onExit={() => setView({ kind: 'list' })}
        onSubmitted={(attempt) => setView({ kind: 'review', test: view.test, attempt })}
      />
    )
  if (view.kind === 'review')
    return (
      <ReadingTestPage
        key={`r${view.attempt.id}`}
        test={view.test}
        attempt={view.attempt}
        onExit={() => setView({ kind: 'list' })}
        onRetake={() => setView({ kind: 'start', test: view.test })}
      />
    )
  if (view.kind === 'start') return <StartScreen test={view.test} onBack={() => setView({ kind: 'list' })} onStart={(draft) => setView({ kind: 'exam', test: view.test, draft })} />

  const sections: { module: ReadingSummary['module']; title: string }[] = [
    { module: 'academic', title: 'Academic' },
    { module: 'general', title: 'General Training' },
  ]
  return (
    <main className="conversation">
      <h1>Reading tests</h1>
      <p className="hint">Three passages, about 40 questions, 60 minutes. You get an estimated band and a review of every answer.</p>
      {error && (
        <p role="alert" className="error" data-testid="error">
          <AlertCircle aria-hidden size={18} />
          {error}
        </p>
      )}
      {loading && (
        <div className="skeletons" aria-hidden>
          <div className="skeleton" />
          <div className="skeleton" />
          <div className="skeleton" />
        </div>
      )}
      {!loading && !error && tests.length === 0 && (
        <p className="empty">No reading tests found. Run scripts/convert-reading.py to build them from your book.</p>
      )}
      {sections.map(({ module, title }) => {
        const list = tests.filter((t) => t.module === module)
        return (
          list.length > 0 && (
            <section key={module} data-testid={`reading-${module}`}>
              <h2>{title}</h2>
              <ul className="topics">
                {list.map((t, i) => (
                  <li key={t.id} style={{ '--i': i } as CSSProperties}>
                    <button type="button" className="topic" onClick={() => open(t.id)} data-testid={`reading-test-${t.id}`}>
                      <span>
                        {t.title}
                        {loadDraft(t.id) && <span className="who"> · in progress</span>}
                      </span>
                      <span className="who">
                        {t.attempts > 0 && (
                          <span className="last-band">
                            Best <span className="mono">{t.bestBand.toFixed(1)}</span> ·{' '}
                          </span>
                        )}
                        {t.questionCount} questions
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </section>
          )
        )
      })}
      {attempts.length > 0 && (
        <section data-testid="past-attempts">
          <h2>Past attempts</h2>
          <ul className="topics">
            {attempts.slice(0, 15).map((a, i) => (
              <li key={a.id} style={{ '--i': i } as CSSProperties}>
                <button type="button" className="topic" onClick={() => openAttempt(a)} data-testid="past-attempt">
                  <span>{a.testTitle || a.testId}</span>
                  <span className="who">
                    Band <span className="mono">{a.band.toFixed(1)}</span> · <span className="mono">{a.score}/{a.total}</span> · {new Date(a.createdAt).toLocaleString()}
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

function StartScreen({ test, onBack, onStart }: { test: ReadingTest; onBack: () => void; onStart: (d: Draft) => void }) {
  const saved = loadDraft(test.id)
  const [mode, setMode] = useState<Mode>(saved?.mode ?? 'exam')
  const count = test.parts.reduce((n, p) => n + p.groups.reduce((m, g) => m + g.questions.length, 0), 0)
  return (
    <main className="conversation" data-testid="reading-start">
      <button type="button" className="replay" onClick={onBack}>
        <ArrowLeft aria-hidden size={18} /> All reading tests
      </button>
      <h1>{test.title}</h1>
      <p className="hint">
        {test.parts.length} passages · {count} questions · {test.timeLimitSec / 60} minutes. {test.book}
      </p>
      <ol className="questions">
        {test.parts.map((p, i) => (
          <li key={i}>{p.title}</li>
        ))}
      </ol>
      <fieldset className="mode-pick">
        <legend>How do you want to take it?</legend>
        <label className={`mode-card${mode === 'exam' ? ' on' : ''}`}>
          <input type="radio" name="mode" checked={mode === 'exam'} onChange={() => setMode('exam')} data-testid="mode-exam" />
          <GraduationCap aria-hidden size={22} />
          <span>
            <strong>Exam mode</strong>
            <br />
            Like the real test: the clock cannot be paused and your answers are submitted when time runs out. Warnings at 10 and 5 minutes.
          </span>
        </label>
        <label className={`mode-card${mode === 'practice' ? ' on' : ''}`}>
          <input type="radio" name="mode" checked={mode === 'practice'} onChange={() => setMode('practice')} data-testid="mode-practice" />
          <Timer aria-hidden size={22} />
          <span>
            <strong>Practice mode</strong>
            <br />
            You can pause. When time runs out you can keep going; the attempt is marked overtime.
          </span>
        </label>
      </fieldset>
      <div className="actions">
        {saved && (
          <button type="button" className="talk" onClick={() => onStart(saved)} data-testid="resume">
            <Clock aria-hidden size={20} /> Resume ({saved.mode === 'exam' ? 'exam' : 'practice'})
          </button>
        )}
        <button
          type="button"
          className={saved ? 'secondary' : 'talk'}
          onClick={() => {
            clearDraft(test.id)
            onStart(newDraft(mode))
          }}
          data-testid="start"
        >
          {saved ? 'Start over' : 'Start test'}
        </button>
      </div>
    </main>
  )
}
