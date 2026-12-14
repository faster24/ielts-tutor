import { Fragment, type ReactNode } from 'react'
import { Check, Flag, X } from 'lucide-react'
import { readingImageUrl, type Group, type Mark, type Question } from '../../api/reading'
import { multiAnswers } from './model'

interface Props {
  groups: Group[]
  answers: Record<string, string>
  onAnswer?: (patch: Record<string, string>) => void // undefined = review (read only)
  flags: Set<number>
  onFlag?: (n: number) => void
  marks?: Map<number, Mark>
  wrongOnly?: boolean
}

export default function Questions({ groups, answers, onAnswer, flags, onFlag, marks, wrongOnly }: Props) {
  const show = (n: number) => !wrongOnly || !marks?.get(n)?.correct
  return (
    <div className="question-groups">
      {groups.map((g) => {
        if (!g.questions.some((q) => show(q.n))) return null
        return (
          <section key={g.range[0]} className="q-group" aria-labelledby={`g-${g.range[0]}`} data-testid={`group-${g.range[0]}`}>
            <h3 id={`g-${g.range[0]}`}>
              Questions {g.range[0]}
              {g.range[1] > g.range[0] && `–${g.range[1]}`}
            </h3>
            <p className="rubric">{g.rubric}</p>
            {g.image && <img className="q-figure" src={readingImageUrl(g.image)} alt={`Figure for questions ${g.range[0]} to ${g.range[1]}`} />}
            <GroupBody g={g} answers={answers} onAnswer={onAnswer} flags={flags} onFlag={onFlag} marks={marks} show={show} />
          </section>
        )
      })}
    </div>
  )
}

function GroupBody({ g, show, ...p }: Omit<Props, 'groups' | 'wrongOnly'> & { g: Group; show: (n: number) => boolean }) {
  const set = (n: number, v: string) => p.onAnswer?.({ [n]: v })
  const optionList = g.type === 'choice' && g.options!.some((o) => o.text) && (
    <dl className="option-list">
      {g.title && <dt className="option-title">{g.title}</dt>}
      {g.options!.map((o) => (
        <div key={o.key}>
          <dt className="mono">{o.key}</dt>
          <dd>{o.text}</dd>
        </div>
      ))}
    </dl>
  )

  if (g.type === 'gap') {
    const blank = (n: number) => <Blank key={`b${n}`} n={n} {...p} onChange={(v) => set(n, v)} />
    const wordBox = g.options && !g.options[0].text && (
      <p className="word-box" aria-label="Words to choose from">
        {g.options.map((o) => (
          <span key={o.key}>{o.key}</span>
        ))}
      </p>
    )
    return (
      <>
        {wordBox}
        {g.text && (
          <div className="gap-text">
            {g.text.split('\n').map((line, i) => (
              <p key={i}>{fill(line, blank)}</p>
            ))}
          </div>
        )}
        {g.table && (
          <div className="table-wrap">
            <table className="gap-table">
              <thead>
                <tr>
                  {g.table[0].map((c, i) => (
                    <th key={i}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {g.table.slice(1).map((row, r) => (
                  <tr key={r}>
                    {row.map((c, i) => (
                      <td key={i}>{fill(c, blank)}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {!g.text && !g.table && (
          <ol className="label-list">
            {g.questions.filter((q) => show(q.n)).map((q) => (
              <li key={q.n}>
                <span className="q-num">{q.n}</span> {blank(q.n)}
              </li>
            ))}
          </ol>
        )}
        <FlagRow g={g} {...p} />
      </>
    )
  }

  if (g.type === 'multi') {
    const chosen = g.questions.map((q) => p.answers[q.n]).filter(Boolean)
    const toggle = (key: string) => {
      const next = chosen.includes(key) ? chosen.filter((k) => k !== key) : [...chosen, key]
      if (next.length <= g.pick!) p.onAnswer?.(multiAnswers(g, next))
    }
    return (
      <fieldset className="q-row" id={`q-${g.range[0]}`} tabIndex={-1}>
        <legend>
          {g.title ?? 'Options'} — choose {g.pick} ({chosen.length}/{g.pick})
        </legend>
        {g.options!.map((o, i) => (
          <label key={o.key} className="mcq-option">
            <input
              type="checkbox"
              checked={chosen.includes(o.key)}
              disabled={!p.onAnswer || (!chosen.includes(o.key) && chosen.length >= g.pick!)}
              onChange={() => toggle(o.key)}
              data-testid={i === 0 ? `answer-${g.range[0]}` : undefined}
            />
            <span className="mono">{o.key}</span> {o.text}
          </label>
        ))}
        {g.questions.map((q) => (
          <Result key={q.n} n={q.n} mark={p.marks?.get(q.n)} />
        ))}
        <FlagRow g={g} {...p} />
      </fieldset>
    )
  }

  if (g.type === 'short') {
    return (
      <ol className="q-list">
        {g.questions.filter((q) => show(q.n)).map((q) => (
          <li key={q.n} className="q-row">
            <span className="q-num">{q.n}</span>
            <div className="q-body">
              {q.text?.includes(`{${q.n}}`) ? (
                <p>{fill(q.text, (n) => <Blank key={n} n={n} {...p} onChange={(v) => set(n, v)} />)}</p>
              ) : (
                <>
                  <p id={`qt-${q.n}`}>{q.text}</p>
                  <Blank n={q.n} {...p} onChange={(v) => set(q.n, v)} />
                </>
              )}
            </div>
            <FlagButton n={q.n} {...p} />
          </li>
        ))}
      </ol>
    )
  }

  // choice (shared options) and mcq (own options): one radio group per question
  return (
    <>
      {optionList}
      <ol className="q-list">
        {g.questions.filter((q) => show(q.n)).map((q) => (
          <li key={q.n} className="q-row">
            <span className="q-num">{q.n}</span>
            <fieldset className="q-body">
              <legend>{q.text}</legend>
              <Choices q={q} g={g} value={p.answers[q.n] ?? ''} onChange={p.onAnswer && ((v) => set(q.n, v))} />
              <Result n={q.n} mark={p.marks?.get(q.n)} />
            </fieldset>
            <FlagButton n={q.n} {...p} />
          </li>
        ))}
      </ol>
    </>
  )
}

/** Replace {n} markers in a line of text with blanks. */
function fill(line: string, blank: (n: number) => ReactNode) {
  return line.split(/\{(\d+)\}/).map((bit, i) => (i % 2 ? blank(Number(bit)) : <Fragment key={i}>{bit}</Fragment>))
}

function Choices({ q, g, value, onChange }: { q: Question; g: Group; value: string; onChange?: (v: string) => void }) {
  const opts = g.type === 'mcq' ? q.options! : g.options!
  const long = g.type === 'mcq'
  return (
    <div className={long ? 'mcq-options' : 'chips'}>
      {opts.map((o, i) => (
        <label key={o.key} className={long ? 'mcq-option' : 'chip'}>
          <input
            type="radio"
            name={`q-${q.n}`}
            value={o.key}
            checked={value === o.key}
            disabled={!onChange}
            onChange={() => onChange?.(o.key)}
            id={i === 0 ? `q-${q.n}` : undefined}
            data-testid={i === 0 ? `answer-${q.n}` : undefined}
          />
          <span className={long ? 'mono' : undefined}>{o.key}</span>
          {long && <span> {o.text}</span>}
        </label>
      ))}
    </div>
  )
}

function Blank({ n, answers, onAnswer, marks, onChange }: { n: number; onChange: (v: string) => void } & Omit<Props, 'groups'>) {
  const value = answers[n] ?? ''
  const mark = marks?.get(n)
  const cls = `blank${mark ? (mark.correct ? ' right' : ' wrong') : ''}`
  const common = { id: `q-${n}`, 'aria-label': `Question ${n}`, 'data-testid': `answer-${n}`, disabled: !onAnswer, className: cls }
  return (
    <span className="blank-wrap">
      <span className="q-num small" aria-hidden>
        {n}
      </span>
      <input {...common} type="text" value={value} autoComplete="off" spellCheck={false} maxLength={200} onChange={(e) => onChange(e.target.value)} />
      {mark && <Result n={n} mark={mark} inline />}
    </span>
  )
}

function Result({ n, mark, inline }: { n: number; mark?: Mark; inline?: boolean }) {
  if (!mark) return null
  return (
    <span className={`result ${mark.correct ? 'right' : 'wrong'}${inline ? ' inline' : ''}`} data-testid={`mark-${n}`}>
      {mark.correct ? <Check aria-hidden size={16} /> : <X aria-hidden size={16} />}
      <span className="sr-only">{mark.correct ? 'Correct.' : 'Incorrect.'}</span>
      {!mark.correct && (
        <span>
          {' '}
          Answer: <strong>{mark.answer.join(' / ')}</strong>
        </span>
      )}
    </span>
  )
}

function FlagButton({ n, flags, onFlag }: { n: number } & Pick<Props, 'flags' | 'onFlag'>) {
  if (!onFlag) return null
  return (
    <button type="button" className="flag-btn" aria-pressed={flags.has(n)} aria-label={`Flag question ${n} for review`} onClick={() => onFlag(n)} data-testid={`flag-${n}`}>
      <Flag aria-hidden size={16} />
    </button>
  )
}

function FlagRow({ g, flags, onFlag }: { g: Group } & Pick<Props, 'flags' | 'onFlag'>) {
  if (!onFlag) return null
  return (
    <p className="flag-row">
      <span className="who">Flag for review:</span>
      {g.questions.map((q) => (
        <button key={q.n} type="button" className="flag-btn num" aria-pressed={flags.has(q.n)} aria-label={`Flag question ${q.n} for review`} onClick={() => onFlag(q.n)} data-testid={`flag-${q.n}`}>
          <Flag aria-hidden size={14} /> {q.n}
        </button>
      ))}
    </p>
  )
}
