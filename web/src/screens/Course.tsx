import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { CourseRequest, KnownPlanet, Seen } from '../api/contract'
import { t } from '../i18n'

/** Where the ark goes next (ADR 0025). The server says what may be done: a choice shows once it has it. */
export function Course({ seen, planets, onLook, onClose, onRefused }: {
  seen: Seen
  planets: readonly KnownPlanet[]
  onLook: () => void
  onClose: () => void
  onRefused: () => void
}) {
  const { course, voyage } = seen
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  function send(kind: CourseRequest['kind'], planet: CourseRequest['planet']) {
    decide({ kind, planet, stop: course.stop }).then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  return (
    <section ref={panel} className="panel course" tabIndex={-1} aria-label={t.course.title}
      onKeyDown={(event) => { if (event.key === 'Escape') onClose() }}>
      <header>
        <h2>{t.course.title}</h2>
        <button type="button" onClick={onClose}>{t.course.close}</button>
      </header>
      <ul>
        {planets.map((known) => {
          const { planet } = known
          const [here, chosen] = [voyage.planet === planet, course.next === planet]
          return (
            <li key={planet}>
              <button type="button" aria-pressed={chosen} disabled={!course.open.includes(planet)} onClick={() => send('choose_course', planet)}>
                <span className="ball" style={{ background: `var(--color-planet-${planet})` }} />
                <span className="known"><strong>{t.planet(planet)}</strong><span className="quiet">{t.course.size(known)}, {t.course.rank(known)}</span></span>
                <span className="state">{here ? (voyage.left === null ? t.course.here : t.course.towards) : chosen ? t.course.chosen : ''}</span>
              </button>
            </li>
          )
        })}
      </ul>
      <p className="figures">{t.course.departs(course, voyage)}</p>
      <p className="quiet figures">{t.course.leaving(course)}</p>
      <div className="actions">
        <button type="button" className="primary" disabled={course.leaving !== 'ready'} onClick={() => send('leave_now', course.next)}>{t.course.leave}</button>
        <button type="button" disabled={!course.next} onClick={() => send('drop_course', null)}>{t.course.drop}</button>
        <button type="button" onClick={onLook}>{t.course.look}</button>
      </div>
      <p role="alert">{failed && t.course.failed}</p>
    </section>
  )
}
