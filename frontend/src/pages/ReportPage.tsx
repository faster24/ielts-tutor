import type { CSSProperties } from 'react'
import type { Report } from '../api/topics'

/** End-of-test band report. */
export default function ReportPage({ report }: { report: Report }) {
  return (
    <section className="report" data-testid="report">
      <div className="overall">
        <span className="who">Overall band</span>
        <span className="band-big" data-testid="overall-band">
          {report.overall.toFixed(1)}
        </span>
        <span className="hint">{report.disclaimer}</span>
      </div>

      <ul className="criteria">
        {report.criteria.map((c, i) => (
          <li key={c.key} data-testid={`criterion-${c.key}`} style={{ '--i': i } as CSSProperties}>
            <span className="criterion-head">
              <span>{c.name}</span>
              <span className="band mono">{c.band}</span>
            </span>
            <span className="hint">{c.reason}</span>
          </li>
        ))}
      </ul>

      <h2>Your answers</h2>
      <ol className="answers">
        {report.answers.map((a, i) => (
          <li key={i} data-testid="report-answer">
            <span className="who">
              {a.isFollowUp ? 'Follow-up: ' : ''}
              {a.question}
            </span>
            <span>
              <strong>You said:</strong> {a.transcript}
            </span>
            <span className="hint">
              <span className="mono">{a.features.words}</span> words · <span className="mono">{Math.round(a.features.wpm)}</span> words/min ·{' '}
              <span className="mono">{a.features.longPauses}</span> long pauses
            </span>
            <span>
              <strong>Tip:</strong> {a.notes}
            </span>
            <span className="better">
              <strong>A stronger answer:</strong> {a.better}
            </span>
          </li>
        ))}
      </ol>
    </section>
  )
}
