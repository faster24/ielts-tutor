import { useEffect, useRef, useState } from 'react'
import { questionAudioUrl, sendAnswer, type Answer, type Topic } from '../api/topics'
import { useRecorder } from '../hooks/useRecorder'

export const MAX_ANSWER_MS = 40_000

const secondsSince = (t: number) => Math.round((Date.now() - t) / 1000)

// ready → asking (examiner speaks) → answering (recording) → sending → next question … → done.
// retry: the answer could not be used (e.g. no speech); learner answers again or hears the question again.
type Phase = 'ready' | 'asking' | 'answering' | 'sending' | 'retry' | 'done'

export default function TopicSessionPage({ topic, onExit }: { topic: Topic; onExit: () => void }) {
  const [phase, setPhase] = useState<Phase>('ready')
  const [index, setIndex] = useState(0)
  const [answers, setAnswers] = useState<Answer[]>([])
  const [error, setError] = useState('')
  const [secondsLeft, setSecondsLeft] = useState(MAX_ANSWER_MS / 1000)
  const player = useRef<HTMLAudioElement>(null)
  const indexRef = useRef(0) // the recorder callback outlives renders; read the current question from a ref
  const recordStart = useRef(0)
  const [answerSecs, setAnswerSecs] = useState(0) // length of the answer being transcribed
  const [sendingSecs, setSendingSecs] = useState(0)

  const question = topic.questions[index]

  const { recording, start, stop, cancel } = useRecorder(async (blob) => {
    const i = indexRef.current
    setAnswerSecs(secondsSince(recordStart.current))
    setSendingSecs(0)
    setPhase('sending')
    try {
      const answer = await sendAnswer(topic.id, topic.questions[i].id, blob)
      setAnswers((a) => [...a, answer])
      if (i + 1 < topic.questions.length) ask(i + 1)
      else setPhase('done')
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setPhase('retry')
    }
  }, MAX_ANSWER_MS)

  useEffect(() => {
    if (!recording) return
    const deadline = Date.now() + MAX_ANSWER_MS
    const id = window.setInterval(() => setSecondsLeft(Math.max(0, Math.ceil((deadline - Date.now()) / 1000))), 250)
    return () => window.clearInterval(id)
  }, [recording])

  // Transcription on CPU takes about as long as the answer itself, so show elapsed time and an estimate.
  useEffect(() => {
    if (phase !== 'sending') return
    const started = Date.now()
    const id = window.setInterval(() => setSendingSecs(Math.floor((Date.now() - started) / 1000)), 500)
    return () => window.clearInterval(id)
  }, [phase])

  async function answer() {
    setError('')
    setSecondsLeft(MAX_ANSWER_MS / 1000)
    try {
      await start()
      recordStart.current = Date.now()
      setPhase('answering')
    } catch {
      setError('Microphone not available. Please allow microphone access.')
      setPhase('retry')
    }
  }

  function ask(i: number) {
    indexRef.current = i
    setIndex(i)
    setError('')
    setPhase('asking')
    const a = player.current
    if (!a) return
    a.onended = () => answer()
    a.src = questionAudioUrl(topic.id, topic.questions[i].id)
    a.play().catch(() => answer()) // audio blocked or failed: the question is on screen, so let them answer
  }

  function repeatQuestion() {
    if (recording) cancel() // discard the partial answer; it would also capture the examiner's voice
    ask(indexRef.current)
  }

  return (
    <main className="conversation" data-testid="session" data-phase={phase}>
      <button type="button" className="replay" onClick={onExit}>
        ← Leave test
      </button>
      <h1>{topic.title}</h1>

      {phase === 'ready' && (
        <>
          <p className="hint">
            The examiner will ask {topic.questions.length} questions. Answer each one out loud (up to 40 seconds). You will see your
            results at the end.
          </p>
          <button type="button" className="talk" onClick={() => ask(0)} data-testid="start-test">
            Start test
          </button>
        </>
      )}

      {phase !== 'ready' && phase !== 'done' && (
        <section aria-live="polite">
          <p className="who">
            Question {index + 1} of {topic.questions.length}
          </p>
          <p className="question" data-testid="question-text">
            {question.text}
          </p>
          <p className="hint" data-testid="session-status">
            {{ asking: 'Listen to the question…', answering: 'Answering…', sending: `Listening back to your answer… ${sendingSecs} s (usually about ${Math.max(3, answerSecs)} s)`, retry: '' }[phase]}
            {phase === 'answering' && (
              <span data-testid="timer"> {secondsLeft} s left</span>
            )}
          </p>
          {error && (
            <p role="alert" className="error" data-testid="error">
              {error}
            </p>
          )}
          <div className="actions">
            {phase === 'answering' && (
              <button type="button" className="talk recording" onClick={stop} data-testid="done-button">
                Done
              </button>
            )}
            {phase === 'retry' && (
              <button type="button" className="talk" onClick={answer} data-testid="answer-again">
                Answer again
              </button>
            )}
            {(phase === 'asking' || phase === 'answering' || phase === 'retry') && (
              <button type="button" className="secondary" onClick={repeatQuestion} data-testid="repeat-question">
                Repeat question
              </button>
            )}
          </div>
        </section>
      )}

      {phase === 'done' && (
        <section data-testid="session-done">
          <h2>Test complete</h2>
          <p className="hint">Your band report comes next. Here is what the examiner heard:</p>
          <ol className="answers">
            {answers.map((a) => (
              <li key={a.qid} data-testid="answer">
                <span className="who">{topic.questions.find((q) => q.id === a.qid)?.text}</span>
                <span>{a.transcript}</span>
              </li>
            ))}
          </ol>
        </section>
      )}
      <audio ref={player} data-testid="examiner-audio" />
    </main>
  )
}
