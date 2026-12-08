import { useEffect, useRef, useState } from 'react'
import {
  followUpAudioUrl,
  listFollowUps,
  questionAudioUrl,
  scoreSession,
  sendAnswer,
  type Answer,
  type Report,
  type Topic,
} from '../api/topics'
import { AlertCircle, ArrowLeft, Mic, RotateCcw, Square } from 'lucide-react'
import ReportPage from './ReportPage'
import { useRecorder } from '../hooks/useRecorder'

export const MAX_ANSWER_MS = 40_000
/** A main answer recorded for less than this gets one scripted follow-up (no transcript needed, so no wait). */
export const FOLLOW_UP_UNDER_MS = 8_000

/** One answer the examiner collects: a main question or its scripted follow-up. */
interface Slot {
  key: string
  qIndex: number
  question: string
  followUp: number | null // index into the follow-up lines, null for the main question
}

/** An answer plus the question it answered, as sent for scoring. */
export interface SessionAnswer extends Answer {
  question: string
  isFollowUp: boolean
}

// One background upload per slot. Keys are like "q1" / "q1-follow-up" (non-numeric), so the object keeps answer order.
type Upload = { slot: Slot } & ({ status: 'pending' } | { status: 'ok'; answer: SessionAnswer } | { status: 'failed'; error: string })

const elapsedMs = (since: number) => Date.now() - since

// ready → asking (examiner speaks) → answering (recording) → next question/follow-up … (uploads run in the background)
// → finishing (wait for uploads) → review (re-ask failed answers, if any) → scoring → report.
// done: scoring failed or nothing to score.
type Phase = 'ready' | 'asking' | 'answering' | 'finishing' | 'review' | 'scoring' | 'report' | 'done'

export default function TopicSessionPage({ topic, onExit }: { topic: Topic; onExit: () => void }) {
  const [phase, setPhase] = useState<Phase>('ready')
  const [slot, setSlot] = useState<Slot | null>(null)
  const [uploads, setUploads] = useState<Record<string, Upload>>({})
  const [error, setError] = useState('')
  const [secondsLeft, setSecondsLeft] = useState(MAX_ANSWER_MS / 1000)
  const [report, setReport] = useState<Report | null>(null)
  const [scoringSecs, setScoringSecs] = useState(0)
  const [followLines, setFollowLines] = useState<string[]>([])
  const player = useRef<HTMLAudioElement>(null)
  // The recorder callback and upload promises outlive renders: keep the live state in refs.
  const slotRef = useRef<Slot | null>(null)
  const pending = useRef<Record<string, Promise<unknown>>>({})
  const uploadsRef = useRef<Record<string, Upload>>({})
  const reasking = useRef(false)
  const followCount = useRef(0)
  const recordStart = useRef(0)

  useEffect(() => {
    listFollowUps().then(setFollowLines, () => setFollowLines([])) // no follow-ups if unavailable; the test still works
  }, [])

  const { recording, start, stop, cancel } = useRecorder((blob) => {
    const current = slotRef.current
    if (!current) return
    const short = elapsedMs(recordStart.current) < FOLLOW_UP_UNDER_MS
    upload(current, blob) // background: the examiner moves on immediately
    if (reasking.current) finish()
    else if (current.followUp === null && short && followLines.length > 0) askFollowUp(current.qIndex)
    else if (current.qIndex + 1 < topic.questions.length) ask(current.qIndex + 1)
    else finish()
  }, MAX_ANSWER_MS)

  function setUpload(key: string, u: Upload) {
    uploadsRef.current = { ...uploadsRef.current, [key]: u }
    setUploads(uploadsRef.current)
  }

  function upload(slot: Slot, blob: Blob) {
    setUpload(slot.key, { slot, status: 'pending' })
    pending.current[slot.key] = sendAnswer(topic.id, topic.questions[slot.qIndex].id, blob).then(
      (answer) => setUpload(slot.key, { slot, status: 'ok', answer: { ...answer, question: slot.question, isFollowUp: slot.followUp !== null } }),
      (e: unknown) => setUpload(slot.key, { slot, status: 'failed', error: e instanceof Error ? e.message : String(e) }),
    )
  }

  /** Wait for every background upload, then re-ask failures or score. */
  async function finish() {
    reasking.current = false
    setSlot(null)
    setPhase('finishing')
    await Promise.all(Object.values(pending.current))
    const all = Object.values(uploadsRef.current)
    if (all.some((u) => u.status === 'failed')) return setPhase('review')
    const ok = all.flatMap((u) => (u.status === 'ok' ? [u.answer] : []))
    if (ok.length === 0) {
      setError('No answers could be heard, so there is nothing to score. Check your microphone and start again.')
      return setPhase('done')
    }
    score(ok)
  }

  useEffect(() => {
    if (!recording) return
    const deadline = Date.now() + MAX_ANSWER_MS
    const id = window.setInterval(() => setSecondsLeft(Math.max(0, Math.ceil((deadline - Date.now()) / 1000))), 250)
    return () => window.clearInterval(id)
  }, [recording])

  useEffect(() => {
    if (phase !== 'scoring') return
    const started = Date.now()
    const id = window.setInterval(() => setScoringSecs(Math.floor((Date.now() - started) / 1000)), 500)
    return () => window.clearInterval(id)
  }, [phase])

  async function score(all: SessionAnswer[]) {
    setError('')
    setScoringSecs(0)
    setPhase('scoring')
    try {
      const body = all.map(({ qid, isFollowUp, question, transcript, features }) => ({ qid, isFollowUp, question, transcript, features }))
      setReport(await scoreSession(topic.id, body))
      setPhase('report')
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setPhase('done')
    }
  }

  async function answer() {
    setError('')
    setSecondsLeft(MAX_ANSWER_MS / 1000)
    try {
      await start()
      recordStart.current = Date.now()
      setPhase('answering')
    } catch {
      setError('Microphone not available. Please allow microphone access, then press Repeat question.')
    }
  }

  function speak(s: Slot) {
    slotRef.current = s
    setSlot(s)
    setError('')
    setPhase('asking')
    const a = player.current
    if (!a) return
    a.onended = () => answer()
    a.src = s.followUp === null ? questionAudioUrl(topic.id, topic.questions[s.qIndex].id) : followUpAudioUrl(s.followUp)
    a.play().catch(() => answer()) // audio blocked or failed: the question is on screen, so let them answer
  }

  function ask(i: number) {
    const q = topic.questions[i]
    speak({ key: q.id, qIndex: i, question: q.text, followUp: null })
  }

  function askFollowUp(qIndex: number) {
    const n = followCount.current++ % followLines.length // rotate the lines so they don't repeat back to back
    speak({ key: `${topic.questions[qIndex].id}-follow-up`, qIndex, question: followLines[n], followUp: n })
  }

  function repeatQuestion() {
    if (recording) cancel() // discard the partial answer; it would also capture the examiner's voice
    if (slotRef.current) speak(slotRef.current)
  }

  function reask(slot: Slot) {
    reasking.current = true
    speak(slot)
  }

  function skip(key: string) {
    delete pending.current[key]
    const rest = { ...uploadsRef.current }
    delete rest[key]
    uploadsRef.current = rest
    setUploads(rest)
    finish()
  }

  const left = Object.values(uploads).filter((u) => u.status === 'pending').length
  const failed = Object.values(uploads).flatMap((u) => (u.status === 'failed' ? [u] : []))

  return (
    <main className="conversation" data-testid="session" data-phase={phase}>
      <button type="button" className="replay" onClick={onExit}>
        <ArrowLeft aria-hidden size={18} /> Leave test
      </button>
      <h1>{topic.title}</h1>

      {phase === 'ready' && (
        <>
          <p className="hint">
            The examiner will ask {topic.questions.length} questions. Answer each one out loud (up to 40 seconds). You will see your
            results at the end.
          </p>
          <button type="button" className="talk" onClick={() => ask(0)} data-testid="start-test">
            <Mic aria-hidden size={22} /> Start test
          </button>
        </>
      )}

      {(phase === 'asking' || phase === 'answering') && slot && (
        <section aria-live="polite">
          <div className="question-card">
            <p className="who">
              Question {slot.qIndex + 1} of {topic.questions.length}
              {slot.followUp !== null && <span data-testid="follow-up-label"> · follow-up</span>}
            </p>
            <p className="question" data-testid="question-text">
              {slot.question}
            </p>
          </div>
          <p className="hint" data-testid="session-status">
            {phase === 'asking' ? 'Listen to the question…' : 'Answering…'}
            {phase === 'answering' && (
              <span className="timer" data-testid="timer">
                {' '}
                <span className="mono">{secondsLeft}</span> s left
              </span>
            )}
          </p>
          {error && (
            <p role="alert" className="error" data-testid="error">
              <AlertCircle aria-hidden size={18} />
              {error}
            </p>
          )}
          <div className="actions">
            {phase === 'answering' && (
              <button type="button" className="talk recording" onClick={stop} data-testid="done-button">
                <Square aria-hidden size={20} fill="currentColor" /> Done
              </button>
            )}
            <button type="button" className="secondary" onClick={repeatQuestion} data-testid="repeat-question">
              <RotateCcw aria-hidden size={18} /> Repeat question
            </button>
          </div>
        </section>
      )}

      {phase === 'finishing' && (
        <>
          <p className="hint" data-testid="finishing-status" aria-live="polite">
            Listening back to your answers… {left} left
          </p>
          <Skeletons />
        </>
      )}

      {phase === 'review' && (
        <section data-testid="review" aria-live="polite">
          <h2>
            We couldn&apos;t hear {failed.length} {failed.length === 1 ? 'answer' : 'answers'}
          </h2>
          <ul className="topics">
            {failed.map((u) => (
              <li key={u.slot.key} className="failed" data-testid="failed-answer">
                <span className="who">{u.slot.question}</span>
                <span className="error">
                  <AlertCircle aria-hidden size={18} />
                  {u.error}
                </span>
                <div className="actions">
                  <button type="button" className="secondary" onClick={() => reask(u.slot)} data-testid="reask">
                    Answer again
                  </button>
                  <button type="button" className="replay" onClick={() => skip(u.slot.key)} data-testid="skip">
                    Skip
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}

      {phase === 'scoring' && (
        <>
          <p className="hint" data-testid="scoring-status" aria-live="polite">
            The examiner is scoring your test… {scoringSecs} s (usually 20–60 s)
          </p>
          <Skeletons />
        </>
      )}

      {phase === 'report' && report && <ReportPage report={report} />}

      {phase === 'done' && (
        <section data-testid="session-done">
          <h2>Test complete</h2>
          {error && (
            <p role="alert" className="error" data-testid="error">
              <AlertCircle aria-hidden size={18} />
              {error}
            </p>
          )}
          {Object.keys(uploads).length > 0 && (
            <button type="button" className="talk" onClick={() => finish()} data-testid="score-again">
              Score again
            </button>
          )}
        </section>
      )}
      <audio ref={player} data-testid="examiner-audio" />
    </main>
  )
}

/** Placeholder rows while answers are transcribed or scored (DESIGN.md: skeletons, not spinners). */
function Skeletons() {
  return (
    <div className="skeletons" aria-hidden>
      <div className="skeleton" />
      <div className="skeleton" />
      <div className="skeleton" />
    </div>
  )
}
