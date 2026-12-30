import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { KnownLore, KnownSystem, SeenDecision, SeenStudy, Undecided } from '../api/contract'
import { planetOf } from '../api/systems'
import { t } from '../i18n'
import type { Rect } from '../render/framing'
import { Close } from './Close'
import { Gauge } from './Gauge'
import { Icon, type IconName } from './Icon'

const ICONS: Record<Undecided, IconName> = { course: 'course', search: 'planet', recipe: 'printer', goal: 'technologies', study: 'technologies' }

/** Pixels kept between the list and a panel. */
const APART = 8

/** Whether the list has no room beside the panels: it is then one button. */
export const folds = (list: Rect, panels: readonly Rect[]): boolean => panels.some((panel) => panel.left < list.right + APART && panel.right > list.left - APART && panel.top < list.bottom + APART && panel.bottom > list.top - APART)

/** What waits for a choice of the players, then what is studied, at the left of the ship (ADR 0041). The server makes the list, the same for all: here are only its words. In a small window, or without room beside a panel, it is a button that opens it. */
export function Deciding({ decisions, study, lore, systems, system, small, open, button, onDecide, onStudy, onOpen }: {
  decisions: readonly SeenDecision[]
  study: SeenStudy | null
  lore: KnownLore | null
  systems: readonly KnownSystem[]
  /** The one the ark is in, where the planet to search is. */
  system: string | null
  small: boolean
  /** Whether it was opened from its button. */
  open: boolean
  button: (button: HTMLButtonElement | null) => void
  onDecide: (decision: SeenDecision) => void
  onStudy: () => void
  /** Opens it from its button, or closes it. */
  onOpen: () => void
}) {
  const list = useRef<HTMLElement>(null)
  const [folded, setFolded] = useState(false)
  // Its place is kept while it is folded: it is known when there is room again.
  useLayoutEffect(() => {
    const measure = () => setFolded(!small && list.current !== null && folds(list.current.getBoundingClientRect(), Array.from(document.querySelectorAll('.hud > .panel'), (panel) => panel.getBoundingClientRect())))
    measure()
    addEventListener('resize', measure)
    return () => removeEventListener('resize', measure)
  })
  useEffect(() => { if (open) list.current?.focus() }, [open])
  const nameOf = (technology: number | null) => (technology === null ? null : lore?.technologies[technology]?.about?.name ?? null)
  const waits = decisions.length > 0
  const progress = study !== null && study.studied !== null && study.printers > 0 ? study.progress[study.studied] : undefined
  if (!waits && !progress) return null
  const lines = (
    <>
      {decisions.map((decision) => {
        const [title, more] = t.deciding.tells(decision, planetOf(systems, system, decision.planet)?.name ?? null, nameOf(decision.technology))
        return <Line key={decision.kind} icon={ICONS[decision.kind]} title={title} more={more} onPress={() => onDecide(decision)} />
      })}
      {study && progress && <Line studied={(100 * progress.made) / Math.max(1, progress.made + progress.left)} icon="technologies" title={t.deciding.studies(nameOf(study.studied))} more={t.deciding.trials(progress)} onPress={onStudy} />}
    </>
  )
  return (
    <>
      {(small || folded) && waits && <button ref={button} type="button" className="to-decide" data-over="" aria-expanded={open && !folded} onClick={onOpen}>{t.deciding.folded(decisions.length)}</button>}
      {small ? open && waits && (
        <section ref={list} className="panel sheet decides" data-over="" tabIndex={-1} aria-label={t.deciding.title}>
          <header>
            <h2>{t.deciding.title}</h2>
            <Close onClose={onOpen} />
          </header>
          {lines}
        </section>
      ) : (
        <section ref={list} className={folded ? 'deciding folded' : 'deciding'} data-over={folded ? undefined : ''} tabIndex={-1} aria-label={waits ? t.deciding.title : t.printer.study}>
          {waits && <h2>{t.deciding.title}</h2>}
          {lines}
        </section>
      )}
    </>
  )
}

/** One of its lines: all of it is a button. With what is studied, a share out of 100. */
function Line({ icon, title, more, studied, onPress }: { icon: IconName; title: string; more: string; studied?: number; onPress: () => void }) {
  return (
    <button type="button" className={studied === undefined ? 'line' : 'line studies'} onClick={onPress}>
      <Icon of={icon} />
      <span className="tells">
        <strong>{title}</strong>
        {more && <span className="more figures">{more}</span>}
        {studied !== undefined && <Gauge of={studied} tells="studied" />}
      </span>
    </button>
  )
}
