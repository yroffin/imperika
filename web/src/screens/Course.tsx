import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { CourseRequest, KnownSpeed, KnownSystem, Seen } from '../api/contract'
import { t } from '../i18n'

/** Where the ark goes next (ADR 0025). The server says what may be done: a choice shows once it has it. */
export function Course({ seen, system, speeds, onLook, onClose, onRefused }: {
  seen: Seen
  /** The one the ark is in. */
  system: KnownSystem
  speeds: readonly KnownSpeed[]
  onLook: () => void
  onClose: () => void
  onRefused: () => void
}) {
  const { course, voyage } = seen
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  function send(kind: CourseRequest['kind'], planet: CourseRequest['planet'], speed: CourseRequest['speed'] = null) {
    decide({ kind, planet, stop: course.stop, speed }).then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  return (
    <section ref={panel} className="panel course" tabIndex={-1} aria-label={t.course.title}
      onKeyDown={(event) => { if (event.key === 'Escape') onClose() }}>
      <header>
        <h2>{t.course.title}</h2>
        <button type="button" onClick={onClose}>{t.course.close}</button>
      </header>
      <div className="speeds" role="group" aria-label={t.course.speed}>
        {speeds.map(({ speed, lasts }) => (
          <button key={speed} type="button" aria-pressed={course.speed === speed} onClick={() => send('set_speed', null, speed)}
            disabled={!course.speeds.some((seen) => seen.speed === speed && (seen.throttle === 'free' || seen.throttle === 'same'))}>
            <strong>{t.course.speeds[speed]}</strong><span className="quiet">{t.course.lasts(lasts)}</span>
          </button>
        ))}
      </div>
      <p className="quiet figures">{t.course.throttled(course)}</p>
      <ul>
        {system.planets.map((known) => {
          const { planet } = known
          const [here, chosen] = [voyage.planet === planet, course.next === planet]
          return (
            <li key={planet}>
              <button type="button" aria-pressed={chosen} disabled={!course.open.includes(planet)} onClick={() => send('choose_course', planet)}>
                <span className="ball" style={{ background: `var(--color-planet-${system.system}-${planet})` }} />
                <span className="known"><strong>{t.planet(system.system, planet)}</strong><span className="quiet">{t.course.size(known)}, {t.course.rank(known)}</span></span>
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
