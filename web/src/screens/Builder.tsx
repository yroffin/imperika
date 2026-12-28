import { useEffect, useRef } from 'react'
import { LONGEST_DRAFT, type Place, ZONES } from '../api/contract'
import type { Drafted } from '../api/draft'
import { t } from '../i18n'

/** The zones, then what separates them, then what clears all of it. */
const TOOLS: readonly Place[] = [...ZONES.filter((zone) => zone !== 'corridor'), 'wall', 'door', 'corridor']

/** The tools to draw a target, and the order to build it (ADR 0029). The server says what the draft gives, and whether one could live there. */
export function Builder({ drafted, tool, connected, onTool, onUndo, onDrop, onOrder, onClose }: {
  drafted: Drafted
  tool: Place
  connected: boolean
  onTool: (tool: Place) => void
  onUndo: () => void
  onDrop: () => void
  onOrder: () => void
  onClose: () => void
}) {
  const { strokes, answer, missed, known, ordering, failed } = drafted
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const full = strokes.length >= LONGEST_DRAFT
  const unchanged = answer !== null && answer.changes.length === 0
  const refusals = [missed, answer?.refusal ?? null].flatMap((refusal) => (refusal ? [t.builder.refused(refusal, answer?.areas ?? [])] : []))
  return (
    <section ref={panel} className="panel builder" tabIndex={-1} aria-label={t.builder.title}>
      <header>
        <h2>{t.builder.title}</h2>
        <button type="button" onClick={onClose}>{t.builder.close}</button>
      </header>
      <div className="tools" role="group" aria-label={t.builder.tools}>
        {TOOLS.map((place) => {
          const area = answer?.areas.find((one) => one.place === place)
          return (
            <button key={place} type="button" aria-pressed={tool === place} disabled={full} onClick={() => onTool(place)}>
              <span className="swatch" style={{ background: `var(--color-${place})` }} />
              <span className="known"><strong>{t.builder.tool(place)}</strong><span className="quiet figures">{area && t.builder.area(place, area.squareMetres)}</span></span>
            </button>
          )
        })}
      </div>
      <p role="status">{refusals.length > 0 ? refusals.join(' ') : unchanged && strokes.length > 0 ? t.builder.unchanged : ''}</p>
      <p className="quiet">{full && t.builder.full(LONGEST_DRAFT)}</p>
      <div className="actions">
        <button type="button" className="primary" disabled={!known || !answer || unchanged || answer.refusal !== null || ordering || !connected} onClick={onOrder}>{t.builder.order}</button>
        <button type="button" disabled={strokes.length === 0 || ordering} onClick={onUndo}>{t.builder.undo}</button>
        <button type="button" disabled={strokes.length === 0 || ordering} onClick={onDrop}>{t.builder.drop}</button>
      </div>
      <p role="alert">{failed && t.builder.failed}</p>
    </section>
  )
}
