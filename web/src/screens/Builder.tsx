import { useEffect, useRef } from 'react'
import { LONGEST_DRAFT, MOST_MARKS, MOST_THINGS } from '../api/contract'
import type { Drafted } from '../api/draft'
import { PAINTS, PLACES, THINGS, type Tool, turns } from '../api/tools'
import { t } from '../i18n'
import { Close } from './Close'

/** The tools to draw a target, and the order to build it (ADR 0029). The server says what the draft gives, and whether one could live there. */
export function Builder({ drafted, tool, connected, onTool, onTurn, onUndo, onDrop, onOrder, onClose }: {
  drafted: Drafted
  tool: Tool
  connected: boolean
  onTool: (tool: Tool) => void
  /** Turns the arrow or the printer by a quarter. */
  onTurn: () => void
  onUndo: () => void
  onDrop: () => void
  onOrder: () => void
  onClose: () => void
}) {
  const { strokes, answer, missed, known, ordering, failed } = drafted
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const full = strokes.length >= LONGEST_DRAFT
  const unchanged = answer !== null && answer.unchanged
  const refusals = [missed, answer?.refusal ?? null].flatMap((refusal) => (refusal ? [t.builder.refused(refusal, answer?.areas ?? [])] : []))
  return (
    <section ref={panel} className="panel sheet builder" data-over="" tabIndex={-1} aria-label={t.entries.builder}>
      <header>
        <h2>{t.entries.builder}</h2>
        <Close onClose={onClose} />
      </header>
      <div className="tools" role="group" aria-label={t.builder.tools}>
        {PLACES.map((place) => {
          const area = answer?.areas.find((one) => one.place === place)
          return (
            <button key={place} type="button" aria-pressed={tool === place} disabled={full} onClick={() => onTool(place)}>
              <span className="swatch" style={{ background: `var(--color-${place})` }} />
              <span className="known"><strong>{t.builder.tool(place)}</strong><span className="quiet figures">{area && t.builder.area(place, area.squareMetres)}</span></span>
            </button>
          )
        })}
      </div>
      <h3>{t.builder.things}{answer && <span className="quiet figures">{t.builder.placed(answer.target.things.length, MOST_THINGS)}</span>}</h3>
      <div className="tools things" role="group" aria-label={t.builder.things}>
        {THINGS.map((thing) => (
          <button key={thing} type="button" aria-pressed={tool === thing} disabled={full} onClick={() => onTool(thing)}>
            <span className="swatch" style={{ background: `var(--color-${thing === 'reserve' ? 'reserve-light' : thing})` }} />
            <span className="known"><strong>{t.builder.thing(thing)}</strong><span className="quiet figures">{t.builder.thingSize}</span></span>
          </button>
        ))}
      </div>
      <h3>{t.builder.paint}{answer && <span className="quiet figures">{t.builder.marks(answer.marks.length, MOST_MARKS)}</span>}</h3>
      <div className="tools paint" role="group" aria-label={t.builder.paint}>
        {PAINTS.map((paint) => (
          <button key={paint} type="button" aria-pressed={tool === paint} disabled={full} onClick={() => onTool(paint)}>
            <span className="swatch" style={{ background: `var(--color-paint-${paint === 'arrow' || paint === 'walkway' ? 'white' : 'yellow'})` }} />
            <span className="known"><strong>{t.builder.paints[paint]}</strong><span className="quiet figures">{t.builder.sizes[paint]}</span></span>
          </button>
        ))}
        <button type="button" aria-pressed={tool === 'rub'} disabled={full} onClick={() => onTool('rub')}><strong>{t.builder.rub}</strong></button>
      </div>
      <button type="button" disabled={full || !turns(tool)} onClick={onTurn}>{t.builder.turn}</button>
      <p role="status">{refusals.length > 0 ? refusals.join(' ') : unchanged && strokes.length > 0 ? t.builder.unchanged : ''}</p>
      <p className="quiet">{full && t.builder.full(LONGEST_DRAFT)}</p>
      <div className="actions">
        <button type="button" className="primary" disabled={!known || !answer || unchanged || answer.refusal !== null || ordering || !connected} onClick={onOrder}>{t.builder.order}</button>
        <button type="button" disabled={strokes.length === 0 || ordering} onClick={onUndo}>{t.builder.undo}</button>
        <button type="button" disabled={strokes.length === 0 || ordering} onClick={onDrop}>{t.builder.drop}</button>
      </div>
      <p role="alert">{failed && t.builder.failed}</p>
      <p className="quiet">{t.builder.help}</p>
    </section>
  )
}
