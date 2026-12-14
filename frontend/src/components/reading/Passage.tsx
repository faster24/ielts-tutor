import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Eraser, Highlighter, StickyNote, X } from 'lucide-react'
import type { Highlight, Part } from '../../api/reading'
import { addHighlight, clearRange, segments } from './model'

interface Props {
  part: Part
  index: number
  highlights: Highlight[]
  onChange?: (next: Highlight[]) => void // undefined = read only (review)
  evidence?: { para: number; quote: string }
}

interface Span {
  para: number
  start: number
  end: number
}

interface Pop {
  x: number
  y: number // selection bottom
  top: number // selection top (the picker flips above it when there is no room below)
  spans: Span[] // one per paragraph the selection covers
  hl?: Highlight // editing an existing highlight
  noting: boolean
}

/** Characters of paragraph text (spans with data-off; not the A/B label) before the DOM point (node, offset). */
function offsetIn(p: HTMLElement, node: Node, offset: number): number {
  const before = document.createRange()
  before.selectNodeContents(p)
  before.setEnd(node, offset)
  const walk = document.createTreeWalker(p, NodeFilter.SHOW_TEXT)
  let n = 0
  for (let t = walk.nextNode() as Text | null; t; t = walk.nextNode() as Text | null) {
    if (!t.parentElement?.closest('[data-off]')) continue
    if (t === node) return n + offset
    if (before.comparePoint(t, t.length) === 1) break // this text ends after the point
    n += t.length
  }
  return n
}

/** Text position under a screen point (caretPositionFromPoint where supported, else the WebKit/Blink variant). */
function caretAt(x: number, y: number): { node: Node; offset: number } | null {
  const d = document as Document & { caretRangeFromPoint?: (x: number, y: number) => Range | null }
  if (d.caretPositionFromPoint) {
    const p = d.caretPositionFromPoint(x, y)
    return p && { node: p.offsetNode, offset: p.offset }
  }
  const r = d.caretRangeFromPoint?.(x, y)
  return r ? { node: r.startContainer, offset: r.startOffset } : null
}

/** The selection as per-paragraph character ranges; works for drags across paragraphs, to line ends and triple-clicks. */
function spansOf(root: HTMLElement, range: Range, part: Part): Span[] {
  const out: Span[] = []
  for (const p of root.querySelectorAll<HTMLElement>('p[data-para]')) {
    if (!range.intersectsNode(p)) continue
    const para = Number(p.dataset.para)
    const start = p.contains(range.startContainer) ? offsetIn(p, range.startContainer, range.startOffset) : 0
    const end = p.contains(range.endContainer) ? offsetIn(p, range.endContainer, range.endOffset) : part.paragraphs[para].text.length
    if (end > start) out.push({ para, start, end })
  }
  return out
}

export default function Passage({ part, index, highlights, onChange, evidence }: Props) {
  const [pop, setPop] = useState<Pop | null>(null)
  const [note, setNote] = useState('')
  const root = useRef<HTMLElement>(null)
  const popRef = useRef<HTMLDivElement>(null)
  const [placeTop, setPlaceTop] = useState<number | null>(null) // measured picker top; null = not placed yet
  const pointer = useRef('mouse')
  const dragging = useRef(false) // a mouse drag that started in the passage may end anywhere
  const mine = highlights.filter((h) => h.part === index)

  useEffect(() => {
    if (!pop) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && close()
    // Any press outside the picker cancels it, like its X button.
    const onDown = (e: PointerEvent) => !popRef.current?.contains(e.target as Node) && close()
    window.addEventListener('keydown', onKey)
    document.addEventListener('pointerdown', onDown, true)
    return () => {
      window.removeEventListener('keydown', onKey)
      document.removeEventListener('pointerdown', onDown, true)
    }
  }, [pop])
  // Place the picker below the selection if it fits above the question bar / keyboard, else above it, else clamp.
  useLayoutEffect(() => {
    const el = popRef.current
    if (!pop || !el) return setPlaceTop(null)
    const place = () => {
      const view = window.visualViewport?.height ?? window.innerHeight
      const bar = document.querySelector('.q-bar')?.getBoundingClientRect().top ?? view
      const bottom = Math.min(view, bar) - 8
      const h = el.offsetHeight
      if (pop.y + 8 + h <= bottom) setPlaceTop(pop.y + 8)
      else if (pop.top - 8 - h >= 8) setPlaceTop(pop.top - 8 - h)
      else setPlaceTop(Math.max(8, bottom - h))
    }
    place()
    const ro = new ResizeObserver(place) // note form opening, textarea resized
    ro.observe(el)
    window.visualViewport?.addEventListener('resize', place) // phone keyboard, window resize
    return () => {
      ro.disconnect()
      window.visualViewport?.removeEventListener('resize', place)
    }
  }, [pop])

  useEffect(() => {
    if (evidence) root.current?.querySelector('.evidence')?.scrollIntoView({ block: 'center', behavior: 'smooth' })
  }, [evidence, index])

  // Touch selection ends with the handles, not a mouseup: wait for selectionchange to settle.
  useEffect(() => {
    if (!onChange) return
    let timer = 0
    const onChangeSel = () => {
      if (pointer.current !== 'touch') return
      clearTimeout(timer)
      timer = window.setTimeout(onSelect, 400)
    }
    const onUp = (e: MouseEvent) => {
      if (!dragging.current || !root.current) return
      dragging.current = false
      if (pointer.current === 'touch') return
      // Released beside the passage (pane margin, divider, questions): the browser would run the selection to the
      // passage end. End it at the same height inside the passage instead.
      const box = root.current.getBoundingClientRect()
      const sel = window.getSelection()
      if (sel && !sel.isCollapsed && (e.clientX < box.left || e.clientX > box.right)) {
        const at = caretAt(Math.min(Math.max(e.clientX, box.left + 2), box.right - 2), e.clientY)
        if (at && root.current.contains(at.node)) sel.extend(at.node, at.offset)
      }
      onSelect()
    }
    document.addEventListener('selectionchange', onChangeSel)
    document.addEventListener('mouseup', onUp)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('selectionchange', onChangeSel)
      document.removeEventListener('mouseup', onUp)
    }
  })

  function onSelect() {
    if (!onChange || !root.current) return
    const sel = window.getSelection()
    if (!sel || sel.isCollapsed || sel.rangeCount === 0) return
    const range = sel.getRangeAt(0)
    if (!root.current.contains(range.commonAncestorContainer)) return
    const spans = spansOf(root.current, range, part)
    if (!spans.length) return
    const rect = range.getBoundingClientRect()
    setNote('')
    setPop({ x: rect.left + rect.width / 2, y: Math.max(rect.bottom, 60), top: rect.top, spans, noting: false })
  }

  function openHighlight(h: Highlight, el: HTMLElement) {
    if (!onChange) return
    const rect = el.getBoundingClientRect()
    setNote(h.note ?? '')
    setPop({ x: rect.left + rect.width / 2, y: rect.bottom, top: rect.top, spans: [{ para: h.para, start: h.start, end: h.end }], hl: h, noting: !!h.note })
  }

  function apply(withNote?: string) {
    const color = 'yellow' // one highlight colour only
    if (!pop || !onChange) return
    let next = highlights
    pop.spans.forEach((sp, i) => {
      const last = i === pop.spans.length - 1 // a note goes on the last piece, where its pin shows
      const h: Highlight = pop.hl
        ? { ...pop.hl, color, note: withNote ?? pop.hl.note }
        : { id: crypto.randomUUID(), part: index, para: sp.para, start: sp.start, end: sp.end, color, note: last ? withNote : undefined }
      if (h.note === undefined || !h.note.trim()) delete h.note
      next = addHighlight(next, h)
    })
    onChange(next)
    setPop(null)
    window.getSelection()?.removeAllRanges()
  }

  function close() {
    setPop(null)
    window.getSelection()?.removeAllRanges() // a selection left behind would turn the next drag into drag-and-drop
  }

  function clear() {
    if (!pop || !onChange) return
    onChange(pop.spans.reduce((hs, sp) => clearRange(hs, index, sp.para, sp.start, sp.end), highlights))
    setPop(null)
    window.getSelection()?.removeAllRanges()
  }

  return (
    <article
      ref={root}
      className="passage"
      onPointerDown={(e) => {
        pointer.current = e.pointerType
        dragging.current = !(e.target as Element).closest('.hl-pop')
      }}
      onKeyUp={(e) => e.shiftKey && onSelect()}
      data-testid="passage"
    >
      <p className="who">Reading passage {index + 1}</p>
      <h2>{part.title}</h2>
      {onChange && (
        <p className="hint passage-hint" data-testid="highlight-hint">
          <Highlighter aria-hidden size={16} /> Select any words in the passage to highlight them or add a note.
        </p>
      )}
      {part.paragraphs.map((p, pi) => {
        if (p.heading)
          return (
            <h3 key={pi} className="passage-heading">
              {p.label && <span className="para-label">{p.label}</span>} {p.text}
            </h3>
          )
        const hls = mine.filter((h) => h.para === pi)
        const at = evidence?.para === pi ? p.text.indexOf(evidence.quote) : -1
        const ev = at >= 0 ? { start: at, end: at + evidence!.quote.length } : undefined
        const segs = segments(p.text.length, hls, ev)
        return (
          <p key={pi} data-para={pi}>
            {p.label && <span className="para-label">{p.label}</span>}
            {segs.map((s) => {
              const last = s.hl && s.end === s.hl.end
              return (
                <span key={s.start}>
                  <span
                    data-off={s.start}
                    id={s.hl && s.start === s.hl.start ? `hl-${s.hl.id}` : undefined}
                    className={[s.hl && 'hl', s.evidence && 'evidence'].filter(Boolean).join(' ') || undefined}
                    onClick={s.hl ? (e) => openHighlight(s.hl!, e.currentTarget) : undefined}
                  >
                    {p.text.slice(s.start, s.end)}
                  </span>
                  {last && s.hl!.note && (
                    <button
                      type="button"
                      className="note-pin"
                      aria-label={`Note: ${s.hl!.note}`}
                      title={s.hl!.note}
                      onClick={(e) => (onChange ? openHighlight(s.hl!, e.currentTarget) : undefined)}
                    >
                      <StickyNote aria-hidden size={14} />
                    </button>
                  )}
                </span>
              )
            })}
          </p>
        )
      })}
      {pop && (
        <div
          ref={popRef}
          className="hl-pop"
          role="dialog"
          aria-label="Highlight and note"
          style={{ left: `clamp(8px, ${pop.x - 150}px, calc(100vw - 308px))`, top: placeTop ?? pop.y + 8, visibility: placeTop === null ? 'hidden' : undefined }}
          onMouseUp={(e) => e.stopPropagation()}
          data-testid="highlight-popover"
        >
          <div className="hl-row">
            <button type="button" className="icon-btn" aria-label="Highlight" onClick={() => apply(pop.noting ? note : undefined)}>
              <Highlighter aria-hidden size={18} />
            </button>
            <button type="button" className="icon-btn" aria-label="Add note" aria-pressed={pop.noting} onClick={() => setPop({ ...pop, noting: !pop.noting })}>
              <StickyNote aria-hidden size={18} />
            </button>
            <button type="button" className="icon-btn" aria-label="Clear highlight" onClick={clear}>
              <Eraser aria-hidden size={18} />
            </button>
            <button type="button" className="icon-btn" aria-label="Close" onClick={close}>
              <X aria-hidden size={18} />
            </button>
          </div>
          {pop.noting && (
            <form
              className="hl-note"
              onSubmit={(e) => {
                e.preventDefault()
                apply(note)
              }}
            >
              <label htmlFor="hl-note-text">Note</label>
              <textarea
                id="hl-note-text"
                value={note}
                onChange={(e) => setNote(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && (e.ctrlKey || e.metaKey) && e.currentTarget.form?.requestSubmit()}
                rows={3}
                maxLength={500}
                autoFocus
                aria-describedby="hl-note-tip"
                data-testid="note-text"
              />
              <span id="hl-note-tip" className="who">
                Ctrl+Enter to save
              </span>
              <button type="submit" className="secondary" data-testid="save-note">
                Save note
              </button>
            </form>
          )}
        </div>
      )}
    </article>
  )
}
