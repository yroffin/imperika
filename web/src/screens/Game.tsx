import { type Ref, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import { decide, isRefused, tryStrokes } from '../api/client'
import { type Cell, LONGEST_DRAFT, type Me, type SeenPerson, type Strip, type Way } from '../api/contract'
import { keyOf, suitOf } from '../api/crew'
import { Drafting } from '../api/draft'
import { useLive } from '../api/live'
import { gestureOf, shapeOf, type Tool, turned, turns } from '../api/tools'
import { t } from '../i18n'
import type { Plan } from '../render/plan-mesh'
import { type Target, View } from '../render/view'
import { Builder } from './Builder'
import { Course } from './Course'

/** Windows where a panel leaves no room for the planet: as in index.css. */
const SMALL = '(max-width: 640px), (max-height: 560px)'
/** The main pointer is a finger: one does not draw on the deck with it. */
const FINGER = '(pointer: coarse)'
const NOTHING: readonly Strip[] = []

/** What is at the right: one at a time. */
type Panel = 'course' | 'builder' | { readonly chosen: string } | null

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const portrait = useRef<HTMLDivElement>(null)
  const name = useRef<HTMLDivElement>(null)
  const voyage = useRef<HTMLButtonElement>(null)
  const build = useRef<HTMLButtonElement>(null)
  const [panel, setPanel] = useState<Panel>(null)
  const [named, setNamed] = useState<Target | null>(null)
  const finger = useMedia(FINGER)
  const chosen = panel !== null && typeof panel === 'object' ? panel.chosen : null
  const building = panel === 'builder' && !finger

  // The draft and the tool are kept while the builder is closed.
  const [tool, setTool] = useState<Tool>('dormitory')
  const [way, setWay] = useState<Way>('bow')
  const [drafting] = useState(() => new Drafting({
    bring: tryStrokes,
    order: (target, marks) => decide({ kind: 'order_works', planet: null, stop: 0, speed: null, system: null, target, marks }),
    refused: (error) => {
      if (isRefused(error)) onRefused()
      return isRefused(error)
    },
  }))
  const drafted = useSyncExternalStore(drafting.subscribe, drafting.state, drafting.state)
  const { target, marks } = live
  useEffect(() => drafting.follow(building, target, marks, live.seen?.tick ?? 0), [building, target, marks, live.seen?.tick])
  useEffect(() => () => drafting.follow(false, null, [], 0), [])
  const { answer, missed } = drafted
  const draws = drafted.strokes.length < LONGEST_DRAFT
  const plan = useMemo<Plan | null>(() => {
    const shown = answer?.target ?? target
    return building && shown ? { target: shown, changes: answer?.changes ?? NOTHING, refused: [...(missed?.strips ?? NOTHING), ...(answer?.refusal?.strips ?? NOTHING)], shape: draws ? shapeOf(tool, way) : null, tool, way, marks: answer?.marks ?? marks } : null
  }, [building, answer, missed, target, marks, draws, tool, way])

  const last = useRef({ live, chosen, plan, tool, way })
  useEffect(() => { last.current = { live, chosen, plan, tool, way } })
  /** Asked for, and done at the next image: the panels closed are then gone, and those opened are there. */
  const looks = useRef<'planet' | 'sun' | 'deck' | null>(null)
  function look(at: 'planet' | 'sun' = 'planet') {
    if (!last.current.live.sky) return // during a jump, there is nothing to look at
    const small = matchMedia(SMALL).matches
    setPanel((panel) => (small || panel === 'builder' ? null : panel))
    looks.current = at
  }
  const choose = (key: string | null) => setPanel((panel) => (key !== null ? { chosen: key } : typeof panel === 'string' ? panel : null))
  const draw = (from: Cell, to: Cell) => {
    const gesture = gestureOf(last.current.tool, last.current.way, from, to)
    if (gesture) drafting.draw(gesture)
  }
  const turn = () => setWay(turned)
  function openBuilder() {
    if (!last.current.live.target) return // nothing to draw on yet
    setPanel('builder')
    looks.current = 'deck'
  }
  function closeCourse() {
    setPanel(null)
    voyage.current?.focus()
  }
  function closeBuilder() {
    setPanel(null)
    build.current?.focus()
  }
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && building) closeBuilder()
      else if (event.key === 'Escape') setPanel(null)
      if (event.ctrlKey || event.metaKey || event.altKey || event.repeat) return
      const letter = event.key.toLowerCase()
      if (letter === 'v') look()
      if (letter === 't' && building && turns(last.current.tool)) turn()
      if (letter === 'b' && building) closeBuilder()
      else if (letter === 'b' && !finger) openBuilder()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [building, finger])
  const [broken, setBroken] = useState(false)
  const [crewShown, setCrewShown] = useState(true)

  const { deck, seen, connected } = live
  useEffect(() => {
    if (!deck || !canvas.current) return
    let view: View
    try {
      view = new View(canvas.current, deck, choose, setCrewShown, setNamed, draw)
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const { live: { seen, sky, deck, painted, crew, connected }, chosen, plan } = last.current
      if (deck) view.build(deck, painted, plan)
      if (seen) {
        view.show(seen, sky, crew, chosen, portrait.current, name.current, connected, Math.max(0, now - before) / 1000)
        if (looks.current === 'deck') {
          const tools = document.querySelector('.builder')
          if (tools) view.above(tools.getBoundingClientRect())
        } else if (looks.current && sky && seen.voyage) view.look(looks.current === 'sun' ? 'sun' : seen.voyage.planet, sky, Array.from(document.querySelectorAll('.panel, .help'), (panel) => panel.getBoundingClientRect()))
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
            <button ref={voyage} type="button" className="voyage figures" aria-expanded={panel === 'course'} title={t.course.open}
              onClick={() => setPanel(panel === 'course' ? null : 'course')}>
              {seen.system && seen.voyage && <span>{t.voyage(seen.system, seen.voyage)}</span>}
              {seen.system && seen.course.next && <span>{t.next(seen.system, seen.course.next)}</span>}
              {seen.jump.to && <span>{t.jump(seen.jump)}</span>}
            </button>
          )}
          {seen && connected && !finger && <button ref={build} type="button" aria-expanded={building} onClick={building ? closeBuilder : openBuilder}>{t.builder.open}</button>}
          {seen?.works && connected && <span className="figures">{t.works(seen.works)}</span>}
          <span role="status" className="quiet">{connected ? (crewShown ? '' : t.crewLate) : seen ? t.lost : t.connecting}</span>
        </div>
        {panel === 'course' && seen && <Course seen={seen} systems={live.systems} speeds={live.speeds} onLook={look} onClose={closeCourse} onRefused={onRefused} />}
        {person && <Person person={person} suit={suitOf(live.crew, person.who)} portrait={portrait} />}
        {building && <Builder drafted={drafted} tool={tool} connected={connected} onTool={setTool} onTurn={turn} onUndo={() => drafting.undo()} onDrop={() => drafting.drop()} onOrder={() => void drafting.order()} onClose={closeBuilder} />}
        {broken ? <p className="panel message">{t.noWebGL}</p> : <p className="quiet help">{building ? t.builder.help : t.help(!finger)}</p>}
      </div>
    </>
  )
}

/** Whether the browser is as asked, followed as it changes. */
function useMedia(query: string): boolean {
  const [matches, setMatches] = useState(() => matchMedia(query).matches)
  useEffect(() => {
    const media = matchMedia(query)
    const onChange = () => setMatches(media.matches)
    onChange()
    media.addEventListener('change', onChange)
    return () => media.removeEventListener('change', onChange)
  }, [query])
  return matches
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
