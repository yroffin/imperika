import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, KnownLore, KnownPlanet, KnownSpeed, KnownSystem, Seen } from '../api/contract'
import { systemOf, targetOf } from '../api/systems'
import { t } from '../i18n'
import { Close } from './Close'
import { Matter } from './Matter'

type Send = (kind: DecisionRequest['kind'], more?: Partial<DecisionRequest>) => void

/** Where the ark goes next (ADR 0025, ADR 0028). The server says what may be done: a choice shows once it has it. */
export function Course({ seen, systems, speeds, lore, onLook, onClose, onRefused }: {
  seen: Seen
  systems: readonly KnownSystem[]
  speeds: readonly KnownSpeed[]
  /** The names of what is gathered, and what was found on the forgotten worlds, of all the systems. */
  lore: KnownLore | null
  onLook: (at: 'planet' | 'sun') => void
  onClose: () => void
  onRefused: () => void
}) {
  const { course, voyage } = seen
  /** The one the ark is in: none during a jump. */
  const system = systemOf(systems, seen.system)
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const send: Send = (kind, more) => {
    decide(kind, { stop: course.stop, ...more })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  return (
    <section ref={panel} className="panel sheet course" data-over="" tabIndex={-1} aria-label={t.entries.course}>
      <header>
        <h2>{t.entries.course}</h2>
        <Close onClose={onClose} />
      </header>
      <div className="speeds" role="group" aria-label={t.course.speed}>
        {speeds.map(({ speed, lasts }) => (
          <button key={speed} type="button" aria-pressed={course.speed === speed} onClick={() => send('set_speed', { speed })}
            disabled={course.held || !course.speeds.some((seen) => seen.speed === speed && (seen.throttle === 'free' || seen.throttle === 'same'))}>
            <strong>{t.course.speeds[speed]}</strong><span className="quiet">{t.course.lasts(lasts)}</span>
          </button>
        ))}
      </div>
      <p className="quiet figures">{t.course.throttled(course)}</p>
      {system && voyage && (
        <ul>
          {system.planets.map((known) => {
            const { planet, name, clouds } = known
            const [here, chosen] = [voyage.planet === planet, course.next === planet]
            return (
              <li key={planet}>
                <button type="button" aria-pressed={chosen} disabled={!course.open.includes(planet)} onClick={() => send('choose_course', { planet })}>
                  <span className="ball" style={{ background: clouds.color }} />
                  <span className="known"><strong>{name}</strong><span className="quiet">{t.course.size(known)}, {t.course.rank(known)}</span>
                    <span className="holds quiet">{known.holds.map((of) => <Matter key={of} lore={lore} of={of} />)}</span>
                  </span>
                  <span className="state">{here ? (voyage.left === null ? t.course.here : t.course.towards) : chosen ? t.course.chosen : ''}</span>
                </button>
                <Forgotten planet={known} system={system.system} lore={lore} />
              </li>
            )
          })}
        </ul>
      )}
      <p className="figures">{t.course.departs(course, voyage)}</p>
      <p className="quiet figures">{t.course.leaving(course)}</p>
      {system && (
        <>
          <p className="figures">{t.course.recall(course)}</p>
          <div className="actions">
            <button type="button" className="primary" disabled={course.leaving !== 'ready'} onClick={() => send('leave_now', { planet: course.next })}>{t.course.leave}</button>
            <button type="button" disabled={!course.next || course.held} onClick={() => send('drop_course')}>{t.course.drop}</button>
            <button type="button" onClick={() => onLook('planet')}>{t.course.look}</button>
            <button type="button" disabled={!system.sunSeen} onClick={() => onLook('sun')}>{t.course.lookAtSun}</button>
          </div>
          <p className="quiet">{!system.sunSeen && t.course.sunTooFaint}</p>
        </>
      )}
      <Jump seen={seen} systems={systems} send={send} />
      <p role="alert">{failed && t.course.failed}</p>
    </section>
  )
}

/** What is told of a forgotten world: whether it was searched, and the message found there, to be read again. */
function Forgotten({ planet: { planet, forgotten }, system, lore }: { planet: KnownPlanet; system: KnownSystem['system']; lore: KnownLore | null }) {
  const [open, setOpen] = useState(false)
  if (!forgotten) return null
  const found = lore?.searched.find((world) => world.system === system && world.planet === planet)
  const about = found && lore?.technologies[found.technology]?.about
  return (
    <div className="forgotten">
      <span className="quiet">{t.course.forgotten(found !== undefined)}</span>
      {found && <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}>{open ? t.course.hide : t.course.read}</button>}
      {found && open && <>{about && <p>{t.found.makes(about)}</p>}<blockquote>{t.found.words(found)}</blockquote></>}
    </div>
  )
}

/** The jump to another system: it asks to confirm, for nothing stops it once it has begun. */
function Jump({ seen: { jump, system, course }, systems, send }: { seen: Seen; systems: readonly KnownSystem[]; send: Send }) {
  const [asked, setAsked] = useState(false)
  const ready = jump.can === 'ready'
  useEffect(() => { if (!ready) setAsked(false) }, [ready])
  const [picked, setPicked] = useState<string | null>(null)
  const target = targetOf(jump, picked)
  const [there, here] = [target, system].map((id) => systemOf(systems, id))
  if (!there) return null
  return (
    <div className="jump" role="group" aria-label={t.course.jump.title}>
      <h2>{t.course.jump.title}</h2>
      {jump.open.length > 1 && (
        <div className="actions" role="group" aria-label={t.course.jump.choose}>
          {jump.open.map((id) => (
            <button key={id} type="button" aria-pressed={id === target} onClick={() => { setPicked(id); setAsked(false) }}>{systemOf(systems, id)?.name}</button>
          ))}
        </div>
      )}
      <p className="quiet">{t.course.jump.there(there)} {here && t.course.jump.here(here)}</p>
      <p className="figures">{t.jump(jump, there.name)}</p>
      <p className="quiet figures">{t.course.jump.why(jump)}</p>
      <p className="figures">{t.course.jump.recall(course, jump)}</p>
      <div className="actions">
        {jump.to ? (
          jump.can === 'preparing' && <button type="button" onClick={() => send('call_off_jump')}>{t.course.jump.callOff}</button>
        ) : ready && asked ? (
          <>
            <button type="button" className="primary" onClick={() => { setAsked(false); send('prepare_jump', { system: there.system }) }}>{t.course.jump.confirm}</button>
            {/* The key that asked, held down, must not confirm. */}
            <button type="button" autoFocus onClick={() => setAsked(false)}>{t.course.jump.giveUp}</button>
          </>
        ) : (
          <button type="button" disabled={!ready} onClick={() => setAsked(true)}>{t.course.jump.go}</button>
        )}
      </div>
    </div>
  )
}
