import { type Ref, useEffect, useRef, useState } from 'react'
import type { Me, SeenPerson } from '../api/contract'
import { keyOf, suitOf } from '../api/crew'
import { useLive } from '../api/live'
import { t } from '../i18n'
import { type Target, View } from '../render/view'
import { Course } from './Course'

/** Windows where a panel leaves no room for the planet: as in index.css. */
const SMALL = '(max-width: 640px), (max-height: 560px)'

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const portrait = useRef<HTMLDivElement>(null)
  const name = useRef<HTMLDivElement>(null)
  const voyage = useRef<HTMLButtonElement>(null)
  // One panel at a time: the course, or someone aboard.
  const [chosen, setChosen] = useState<string | null>(null)
  const [courseOpen, setCourseOpen] = useState(false)
  const [named, setNamed] = useState<Target | null>(null)
  const last = useRef({ live, chosen })
  useEffect(() => { last.current = { live, chosen } })
  /** Asked for, and done at the next image: the panels closed are then gone. */
  const looks = useRef<'planet' | 'sun' | null>(null)
  function look(at: 'planet' | 'sun' = 'planet') {
    if (!last.current.live.sky) return // during a jump, there is nothing to look at
    if (matchMedia(SMALL).matches) {
      setChosen(null)
      setCourseOpen(false)
    }
    looks.current = at
  }
  function choose(key: string | null) {
    setChosen(key)
    if (key !== null) setCourseOpen(false)
  }
  function closeCourse() {
    setCourseOpen(false)
    voyage.current?.focus()
  }
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setChosen(null)
        setCourseOpen(false)
      }
      if (event.key.toLowerCase() === 'v' && !event.ctrlKey && !event.metaKey && !event.altKey && !event.repeat) look()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [])
  const [broken, setBroken] = useState(false)
  const [crewShown, setCrewShown] = useState(true)

  const { deck, seen, connected } = live
  useEffect(() => {
    if (!deck || !canvas.current) return
    let view: View
    try {
      view = new View(canvas.current, deck, choose, setCrewShown, setNamed)
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const { live: { seen, sky, deck, crew, connected }, chosen } = last.current
      if (deck) view.build(deck)
      if (seen) {
        view.show(seen, sky, crew, chosen, portrait.current, name.current, connected, Math.max(0, now - before) / 1000)
        if (looks.current && sky && seen.voyage) view.look(looks.current === 'sun' ? 'sun' : seen.voyage.planet, sky, Array.from(document.querySelectorAll('.panel, .help'), (panel) => panel.getBoundingClientRect()))
        looks.current = null
      }
      before = now
      request = requestAnimationFrame(image)
    })
    return () => {
      cancelAnimationFrame(request)
      view.dispose()
    }
  }, [deck === null]) // the view follows the deck by itself: neither a cell built nor a new welcome may make it again

  const person = live.crew.find(({ who }) => keyOf(who) === chosen)
  return (
    <>
      <canvas ref={canvas} className="view" />
      <div ref={name} className="planet-name">{named === 'sun' ? t.sun : named && seen?.system && t.planet(seen.system, named)}</div>
      <div className="hud">
        <div className="panel">
          <h1>{t.title}</h1>
          <span className="quiet">{t.version(version)}</span>
          {me.admin && <a href="/admin">{t.toAdmin}</a>}
        </div>
        <div className="panel">
          {seen && <span className="figures">{t.time(seen.time)}</span>}
          {seen && connected && <span className={seen.vigil.guards ? 'figures guarded' : 'figures exposed'}>{t.vigil(seen.vigil)}</span>}
          {seen && connected && (
            <button ref={voyage} type="button" className="voyage figures" aria-expanded={courseOpen} title={t.course.open}
              onClick={() => { setChosen(null); setCourseOpen(!courseOpen) }}>
              {seen.system && seen.voyage && <span>{t.voyage(seen.system, seen.voyage)}</span>}
              {seen.system && seen.course.next && <span>{t.next(seen.system, seen.course.next)}</span>}
              {seen.jump.to && <span>{t.jump(seen.jump)}</span>}
            </button>
          )}
          {seen?.works && connected && <span className="figures">{t.works(seen.works)}</span>}
          <span role="status" className="quiet">{connected ? (crewShown ? '' : t.crewLate) : seen ? t.lost : t.connecting}</span>
        </div>
        {courseOpen && seen && <Course seen={seen} systems={live.systems} speeds={live.speeds} onLook={look} onClose={closeCourse} onRefused={onRefused} />}
        {person && <Person person={person} suit={suitOf(live.crew, person.who)} portrait={portrait} />}
        {broken ? <p className="panel message">{t.noWebGL}</p> : <p className="quiet help">{t.help}</p>}
      </div>
    </>
  )
}

/** The portrait is a window on the canvas behind: the 3D view draws in it, and listens to it. */
function Person({ person, suit, portrait }: { person: SeenPerson; suit: number | null; portrait: Ref<HTMLDivElement> }) {
  return (
    <section className="panel person">
      <div ref={portrait} className="portrait" tabIndex={0} role="img" aria-label={t.crew.portrait(person.who)} title={t.crew.turn} />
      <h2>{suit !== null && <span className="suit" style={{ background: `var(--color-suit-${suit})` }} />}{t.name(person.who)}</h2>
      <p className="quiet">{t.crew.kind(person.who)}</p>
      <dl>
        <dt>{t.crew.doing}</dt><dd>{t.crew.activity(person.doing)}</dd>
        <dt>{t.crew.where}</dt><dd>{t.crew.place(person.place)}</dd>
        {person.doing === 'walks' && <><dt>{t.crew.towards}</dt><dd>{person.room ? t.crew.place(person.room) : t.crew.site}</dd></>}
        <dt>{t.crew.since}</dt><dd className="figures">{t.time(person.since)}</dd>
        {person.needs && (
          <>
            <dt>{t.crew.hunger}</dt><dd className="figures">{t.crew.points(person.needs.hunger)}</dd>
            <dt>{t.crew.fatigue}</dt><dd className="figures">{t.crew.points(person.needs.fatigue)}</dd>
            <dt>{t.crew.morale}</dt><dd className="figures">{t.crew.points(person.needs.morale)}</dd>
          </>
        )}
      </dl>
    </section>
  )
}
