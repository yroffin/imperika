import { type ReactNode, useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { AboutTechnology, DecisionRequest, KnownLore, KnownPlanet, KnownSpeed, KnownSystem, SearchedWorld, Seen } from '../api/contract'
import { systemOf, targetOf } from '../api/systems'
import { t } from '../i18n'
import { Close } from './Close'
import { Matter } from './Matter'

type Send = (kind: DecisionRequest['kind'], more?: Partial<DecisionRequest>) => void

/** Pixels across for the radius of the Earth, and the most for the largest planet: past it, all those of its system are smaller. */
const EARTH = 19
const LARGEST = 60

/** Where the ark goes next (ADR 0025, ADR 0028), in a tray over the bar. The server says what may be done: a choice shows once it has it. */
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
  const { course, voyage, jump } = seen
  /** The one the ark is in: none during a jump. */
  const system = systemOf(systems, seen.system)
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const send: Send = (kind, more) => {
    decide(kind, { stop: course.stop, ...more })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  /** Which part was asked for. Without a choice, the jump shows while there is one. */
  const [part, setPart] = useState<'planets' | 'jump' | null>(null)
  const toJump = useRef<HTMLButtonElement>(null)
  const jumps = !system || (part ? part === 'jump' : jump.to !== null)
  /** The planet whose message is read, and the button that opened it. */
  const [read, setRead] = useState<string | null>(null)
  const opener = useRef<HTMLButtonElement>(null)
  useEffect(() => { setPart(null); setRead(null) }, [seen.system])
  const told = system?.planets.find(({ planet }) => planet === read)
  const world = system && told && searchedOn(lore, system, told)
  const target = systemOf(systems, targetOf(jump, null))
  return (
    <div className="over-bar">
      {told && world && <Message planet={told.name} world={world} about={lore?.technologies[world.technology]?.about ?? null} onClose={() => { setRead(null); opener.current?.focus() }} />}
      <section ref={panel} className="panel tray course" data-over="" tabIndex={-1} aria-label={t.entries.course}>
        <header>
          <h2>{system ? t.course.system(system.name) : t.course.between}</h2>
          {system && <span className="far">{t.course.far(system)}</span>}
          <p className="figures">{t.course.departs(course, voyage)}</p>
          <Close onClose={onClose} />
        </header>
        <div className="body">
          {jumps ? (
            <Jump seen={seen} systems={systems} send={send}>
              {system && <button type="button" onClick={() => { setPart('planets'); toJump.current?.focus() }}>{t.course.jump.back}</button>}
            </Jump>
          ) : voyage && (
            <div className="places">
              <Planets seen={seen} system={system} lore={lore} read={world ? read : null} onChoose={(planet) => send('choose_course', { planet })}
                onRead={(planet, button) => { opener.current = button; setRead(read === planet ? null : planet) }} />
              <div className="actions">
                <button type="button" onClick={() => onLook('planet')}>{t.course.look}</button>
                <button type="button" disabled={!system.sunSeen} onClick={() => onLook('sun')}>{t.course.lookAtSun}</button>
                {!system.sunSeen && <span className="quiet">{t.course.sunTooFaint}</span>}
              </div>
            </div>
          )}
          <div className="leaving">
            <div className="speeds" role="group" aria-labelledby="speeds">
              <h3 id="speeds">{t.course.speedAndTime}</h3>
              {speeds.map(({ speed, lasts }) => (
                <button key={speed} type="button" aria-pressed={course.speed === speed} onClick={() => send('set_speed', { speed })}
                  disabled={course.held || !course.speeds.some((seen) => seen.speed === speed && (seen.throttle === 'free' || seen.throttle === 'same'))}>
                  <strong>{t.course.speeds[speed]}</strong><span className="quiet">{t.course.lasts(lasts)}</span>
                </button>
              ))}
            </div>
            <div className="reasons">
              <p className="quiet figures">{t.course.throttled(course)}</p>
              <p role="alert">{failed && t.course.failed}</p>
              {system && <p className="quiet figures">{t.course.leaving(course)}</p>}
              {system && <p className="quiet figures">{t.course.recall(course)}</p>}
            </div>
            {system && (
              <>
                <button type="button" className="primary" disabled={course.leaving !== 'ready'} onClick={() => send('leave_now', { planet: course.next })}>{t.course.leave(system.planets.find(({ planet }) => planet === course.next)?.name)}</button>
                <button type="button" disabled={!course.next || course.held} onClick={() => send('drop_course')}>{t.course.drop}</button>
                {target && <button ref={toJump} type="button" className="figures" aria-expanded={jumps} onClick={() => setPart(jumps ? 'planets' : 'jump')}>{jump.to ? t.jump(jump, target.name) : jump.open.length > 1 ? t.course.jump.prepareAny : t.course.jump.prepare(target.name)}</button>}
              </>
            )}
          </div>
        </div>
      </section>
    </div>
  )
}

/** What was found on a forgotten world, once it was searched. */
const searchedOn = (lore: KnownLore | null, { system }: KnownSystem, { planet }: KnownPlanet): SearchedWorld | undefined => lore?.searched.find((world) => world.system === system && world.planet === planet)

/** The planets of a system in a line, from the closest to the star, their sizes in proportion. */
function Planets({ seen: { course, voyage }, system, lore, read, onChoose, onRead }: {
  seen: Pick<Seen, 'course' | 'voyage'>
  system: KnownSystem
  lore: KnownLore | null
  /** The one whose message is open. */
  read: string | null
  onChoose: (planet: string) => void
  onRead: (planet: string, button: HTMLButtonElement) => void
}) {
  const across = Math.min(EARTH, LARGEST / Math.max(...system.planets.map(({ size }) => size)))
  return (
    <ul className="planets">
      {system.planets.map((known) => {
        const { planet, name, clouds, forgotten } = known
        const [here, chosen] = [voyage?.planet === planet, course.next === planet]
        const searched = searchedOn(lore, system, known) !== undefined
        const state = here ? (voyage?.left === null ? t.course.here : t.course.towards) : chosen ? t.course.chosen : ''
        return (
          <li key={planet}>
            <button type="button" className="planet" aria-pressed={chosen} disabled={!course.open.includes(planet)} onClick={() => onChoose(planet)}>
              <span className="orbit"><span className="ball" style={{ backgroundColor: clouds.color, width: across * known.size, height: across * known.size }} /></span>
              <strong>{name}</strong>
              {state && <span className={here ? 'state guarded' : 'state'}>{state}</span>}
              {forgotten && <span className="state">{t.course.forgotten(searched)}</span>}
              {!state && !forgotten && <span className="quiet">{t.course.planet}</span>}
              <span className="quiet">{t.course.size(known)}</span>
              <span className="quiet">{t.course.rank(known)}</span>
              <span className="holds">{known.holds.map((of) => <Matter key={of} lore={lore} of={of} />)}</span>
            </button>
            {searched && <button type="button" aria-expanded={read === planet} onClick={(event) => onRead(planet, event.currentTarget)}>{t.course.read}</button>}
          </li>
        )
      })}
    </ul>
  )
}

/** The words found on a forgotten world, to be read again. */
export function Message({ planet, world, about, onClose }: { planet: string; world: SearchedWorld; about: AboutTechnology | null; onClose: () => void }) {
  return (
    <section className="panel message" data-over="" role="status" aria-label={t.found.title(planet)}>
      <header>
        <h2>{t.found.title(planet)}</h2>
        <Close onClose={onClose} />
      </header>
      {about && <p>{t.found.makes(about)}</p>}
      <blockquote>{t.found.words(world)}</blockquote>
    </section>
  )
}

/** The jump to another system: it asks to confirm, for nothing stops it once it has begun. The way back to the planets is given, but during the jump. */
export function Jump({ seen: { jump, system, course }, systems, send, children }: { seen: Seen; systems: readonly KnownSystem[]; send: Send; children?: ReactNode }) {
  const [asked, setAsked] = useState(false)
  const ready = jump.can === 'ready'
  useEffect(() => { if (!ready) setAsked(false) }, [ready])
  const [picked, setPicked] = useState<string | null>(null)
  const target = targetOf(jump, picked)
  const [there, here] = [target, system].map((id) => systemOf(systems, id))
  if (!there) return null
  return (
    <div className="jump" role="group" aria-labelledby="jump">
      <h3 id="jump">{t.course.jump.title}</h3>
      {jump.open.length > 1 && (
        <div className="actions" role="group" aria-label={t.course.jump.choose}>
          {jump.open.map((id) => (
            <button key={id} type="button" aria-pressed={id === target} onClick={() => { setPicked(id); setAsked(false) }}>{systemOf(systems, id)?.name}</button>
          ))}
        </div>
      )}
      <p>{t.course.jump.there(there)}</p>
      <p className="quiet">{here && t.course.jump.here(here)}</p>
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
        {children}
      </div>
    </div>
  )
}
