import type { Ref } from 'react'
import type { SeenPerson } from '../api/contract'
import { t } from '../i18n'
import { Close } from './Close'
import { Gauge } from './Gauge'

const NEEDS = ['hunger', 'fatigue', 'morale'] as const

/** Someone, at the bottom left. The portrait is a window on the canvas behind: the 3D view draws in it, and listens to it. */
export function Person({ person, load, suit, portrait, onClose }: { person: SeenPerson; load: string | null; suit: number | null; portrait: Ref<HTMLDivElement>; onClose: () => void }) {
  const { who, needs, since } = person
  return (
    <section className="panel person" data-over="" aria-label={t.name(who)}>
      <div ref={portrait} className="portrait" tabIndex={0} role="img" aria-label={t.crew.portrait(who)} title={t.crew.turn} />
      <div className="told">
        <header>
          <h2>{t.name(who)}{suit !== null && <span className="suit" style={{ background: `var(--color-suit-${suit})` }} />}</h2>
          <Close onClose={onClose} />
        </header>
        <p>{t.crew.tells(person, load)}</p>
        {needs && <dl className="figures">{NEEDS.map((need) => <div key={need}><dt>{t.crew[need]}</dt><dd><Gauge of={needs[need]} tells={need} />{t.crew.points(needs[need])}</dd></div>)}</dl>}
        <p className="quiet figures">{t.crew.who(who, since)}</p>
      </div>
    </section>
  )
}
