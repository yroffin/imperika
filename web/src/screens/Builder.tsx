import { type KeyboardEvent, useEffect, useRef } from 'react'
import { LONGEST_DRAFT } from '../api/contract'
import type { Drafted } from '../api/draft'
import { turns } from '../api/tools'
import { t } from '../i18n'
import { Close } from './Close'
import { Icon } from './Icon'
import { clearing, type InHand, TABS, taken, toolOf, toolsOf, turnedTo } from './tools'

/** Where a key goes among the tabs, null for the others. */
function tabAt(key: string, at: number): number | null {
  if (key === 'ArrowRight') return (at + 1) % TABS.length
  if (key === 'ArrowLeft') return (at + TABS.length - 1) % TABS.length
  return key === 'Home' ? 0 : key === 'End' ? TABS.length - 1 : null
}

/** The tools to draw a target, and the order to build it (ADR 0029), in a tray over the bar. The server says what the draft gives, and whether one could live there. */
export function Builder({ drafted, hand, connected, low, onHand, onTurn, onUndo, onDrop, onOrder, onClose }: {
  drafted: Drafted
  hand: InHand
  connected: boolean
  /** The window is low: the line of the draft is beside the tabs. */
  low: boolean
  onHand: (hand: InHand) => void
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
  const tabs = useRef<HTMLDivElement>(null)
  const at = TABS.findIndex(({ tab }) => tab === hand.tab)
  const tool = toolOf(hand)
  const clears = TABS[at]?.clears
  const full = strokes.length >= LONGEST_DRAFT
  const unchanged = answer !== null && answer.unchanged
  const refusals = [missed, answer?.refusal ?? null].flatMap((refusal) => (refusal ? [t.builder.refused(refusal, answer?.areas ?? [])] : []))
  const said = refusals.length > 0 ? refusals.join(' ') : unchanged && strokes.length > 0 ? t.builder.unchanged : ''
  const areaOf = (place: string) => answer?.areas.find((one) => one.place === place)
  const corridor = clears === 'corridor' ? areaOf('corridor') : undefined
  const count = answer && TABS[at]?.counts?.(answer)
  const onKey = (event: KeyboardEvent) => {
    const next = tabAt(event.key, at)
    const to = next !== null && TABS[next]
    if (!to) return
    event.preventDefault()
    onHand(turnedTo(hand, to.tab))
    tabs.current?.querySelectorAll('button')[next]?.focus()
  }
  const draft = (
    <p className="draft figures"><strong>{t.builder.draft}</strong> {t.builder.drawn(strokes.length, answer?.changes.reduce((sum, { long }) => sum + long, 0) ?? 0)}</p>
  )
  return (
    <section ref={panel} className="panel tray builder" data-over="" tabIndex={-1} aria-label={t.entries.builder}>
      <header>
        <div ref={tabs} className="tabs" role="tablist" aria-label={t.builder.tools} onKeyDown={onKey}>
          {TABS.map(({ tab, name }) => (
            <button key={tab} id={`tab-${tab}`} type="button" role="tab" aria-selected={tab === hand.tab} aria-controls="tab-cards" tabIndex={tab === hand.tab ? 0 : -1} onClick={() => onHand(turnedTo(hand, tab))}>{name}</button>
          ))}
        </div>
        <div className="said">
          <p role="status">{said}</p>
          <p>{full && t.builder.full(LONGEST_DRAFT)}</p>
          <p role="alert">{failed && t.builder.failed}</p>
          {!said && !full && !failed && !(low && strokes.length > 0) && <p className="quiet">{t.builder.help}</p>}
        </div>
        {low && draft}
        {count && <p className="count figures">{count}</p>}
        <Close onClose={onClose} />
      </header>
      <div className="body">
        <div id="tab-cards" className="cards" role="tabpanel" aria-labelledby={`tab-${hand.tab}`}>
          {toolsOf(hand.tab).map(({ tool: one, name, picture, size }) => {
            const area = areaOf(one)
            return (
              <button key={one} type="button" className="card" aria-pressed={tool === one} disabled={full} onClick={() => onHand(taken(hand, one))}>
                {'image' in picture ? <img src={picture.image} alt="" /> : <span className="picture" style={{ background: picture.on, color: picture.in }}><Icon of={picture.icon} /></span>}
                <span className="tells"><strong>{name}</strong><span className="quiet figures">{size ?? (area && t.builder.squareMetres(area.squareMetres))}</span></span>
              </button>
            )
          })}
        </div>
        <div className="besides">
          <button type="button" aria-pressed={hand.clears} disabled={full} title={corridor && t.builder.area('corridor', corridor.squareMetres)} onClick={() => onHand(clearing(hand))}>
            <Icon of="clear" />
            <span className="tells">{clears === 'rub' ? t.builder.rub : t.builder.tool('corridor')}{corridor && <span className="quiet figures">{t.builder.squareMetres(corridor.squareMetres)}</span>}</span>
          </button>
          <button type="button" disabled={full || !turns(tool)} aria-keyshortcuts="t" onClick={onTurn}><Icon of="right" />{t.builder.turn}<kbd aria-hidden="true">T</kbd></button>
        </div>
        <div className="order">
          {!low && draft}
          <button type="button" className="primary" disabled={!known || !answer || unchanged || answer.refusal !== null || ordering || !connected} onClick={onOrder}>{t.builder.order}</button>
          {([[t.builder.undo, onUndo], [t.builder.drop, onDrop]] as const).map(([[name, does], on]) => (
            <button key={name} type="button" title={does} disabled={strokes.length === 0 || ordering} onClick={on}>{name}</button>
          ))}
        </div>
      </div>
    </section>
  )
}
