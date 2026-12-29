import { type Ref, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import { decide, isRefused, tryStrokes } from '../api/client'
import { type Cell, LONGEST_DRAFT, type Me, type SeenPerson, type Strip, type Way } from '../api/contract'
import { oneAt } from '../api/corners'
import { keyOf, suitOf } from '../api/crew'
import { Drafting } from '../api/draft'
import { type Learned, learnedSince, type Lore } from '../api/found'
import { useLive } from '../api/live'
import { materialOf } from '../api/lore'
import { planetOf, systemOf } from '../api/systems'
import { berths, gestureOf, shapeOf, type Tool, turned, turns } from '../api/tools'
import { t } from '../i18n'
import { type Target, TO_THE_SUN } from '../render/look'
import type { Plan } from '../render/plan-mesh'
import { View } from '../render/view'
import { Builder } from './Builder'
import { Capsule } from './Capsule'
import { Course } from './Course'
import { Found } from './Found'
import { labelsOf } from './labels'
import { clicked, type OnScreen, type Opened, type Panel, pressed, toggled } from './panel'
import { Printer } from './Printer'
import { Stock } from './Stock'
import { Technologies } from './Technologies'
import { TreeOfLight } from './TreeOfLight'

/** Windows where a panel leaves no room for the planet: as in index.css. */
const SMALL = '(max-width: 640px), (max-height: 560px)'
/** The main pointer is a finger: one does not draw on the deck with it. */
const FINGER = '(pointer: coarse)'
/** Nothing is to move by itself. */
const STILL = '(prefers-reduced-motion: reduce)'
const NOTHING: readonly Strip[] = []

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const portrait = useRef<HTMLDivElement>(null)
  const name = useRef<HTMLDivElement>(null)
  const voyage = useRef<HTMLButtonElement>(null)
  const build = useRef<HTMLButtonElement>(null)
  const store = useRef<HTMLButtonElement>(null)
  const learn = useRef<HTMLButtonElement>(null)
  const side = useRef<HTMLElement>(null)
  const { lore, study } = live
  const [on, setOn] = useState<OnScreen>({ panel: null, tree: false })
  const [broken, setBroken] = useState(false)
  /** The tree was tried, and cannot be drawn. */
  const [treeless, setTreeless] = useState(false)
  const small = useMedia(SMALL)
  const trees = !small && !broken && !treeless
  useEffect(() => { if (on.tree && !trees) setOn({ panel: 'technologies', tree: false }) }, [on.tree, trees])
  /** The tree is there in place of the ship, whose panel waits. */
  const inTree = on.tree && trees && lore !== null && study !== null
  const panel = inTree ? null : on.panel
  const setPanel = (next: (panel: Panel) => Panel) => setOn((on) => ({ ...on, panel: next(on.panel) }))
  const [picked, setPicked] = useState<number | null>(null)
  const [flat, setFlat] = useState(false)
  const labels = useMemo(() => (lore ? labelsOf(lore) : []), [lore])
  useEffect(() => { setPicked(null) }, [lore?.technologies.length]) // the server has another file
  const [named, setNamed] = useState<Target | null>(null)
  const finger = useMedia(FINGER)
  const chosen = panel && typeof panel === 'object' && 'chosen' in panel ? panel.chosen : null
  const corner = panel && typeof panel === 'object' && 'printer' in panel ? panel.printer : null
  const printer = corner && oneAt(live.printers, corner)
  const cradle = panel && typeof panel === 'object' && 'capsule' in panel ? panel.capsule : null
  const capsule = cradle && oneAt(live.capsules, cradle)
  useEffect(() => { if ((corner && !printer) || (cradle && !capsule)) setPanel(() => null) }, [corner, printer, cradle, capsule]) // taken away: another one put there is not this one
  const building = panel === 'builder' && !finger

  /** What was found or studied while this page is open and that nobody closed yet, the oldest first. */
  const [learned, setLearned] = useState<readonly Learned[]>([])
  const known = useRef<Lore>({ lore: null, study: null })
  useEffect(() => {
    const more = learnedSince(known.current, { lore, study })
    known.current = { lore, study }
    if (more.length > 0) setLearned((all) => [...all, ...more])
  }, [lore, study])
  const [message] = learned
  const read = () => setLearned((all) => all.slice(1))

  // The draft and the tool are kept while the builder is closed.
  const [tool, setTool] = useState<Tool>('dormitory')
  const [way, setWay] = useState<Way>('bow')
  const [drafting] = useState(() => new Drafting({
    bring: tryStrokes,
    order: (target, marks) => decide('order_works', { target, marks }),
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
    return building && shown ? { target: shown, changes: answer?.changes ?? NOTHING, refused: [...(missed?.strips ?? NOTHING), ...(answer?.refusal?.strips ?? NOTHING)], shape: draws ? shapeOf(tool, way) : null, tool, way, berths: draws ? berths(tool, shown.things, answer?.marks ?? marks) : [], marks: answer?.marks ?? marks } : null
  }, [building, answer, missed, target, marks, draws, tool, way])

  const last = useRef({ live, chosen, plan, tool, way, inTree, labels, picked, flat })
  useEffect(() => { last.current = { live, chosen, plan, tool, way, inTree, labels, picked, flat } })
  /** Asked for, and done at the next image: the panels closed are then gone, and those opened are there. */
  const looks = useRef<'planet' | 'sun' | 'deck' | null>(null)
  function look(at: 'planet' | 'sun' = 'planet') {
    if (!last.current.live.sky) return // during a jump, there is nothing to look at
    const small = matchMedia(SMALL).matches
    setPanel((panel) => (small || panel === 'builder' ? null : panel))
    looks.current = at
  }
  const draw = (from: Cell, to: Cell) => {
    const gesture = gestureOf(last.current.tool, last.current.way, from, to)
    if (gesture) drafting.draw(gesture)
  }
  const turn = () => setWay(turned)
  /** Shows something else, a panel or the tree. Once it is closed, the keyboard goes back to the button that opens it. */
  function show(next: OnScreen) {
    if (next.panel === on.panel && next.tree === on.tree) return
    if (next.panel === 'builder' && (on.panel !== 'builder' || on.tree)) {
      if (!last.current.live.target) return // nothing to draw on yet
      looks.current = 'deck'
    }
    if (next.tree && !on.tree) {
      setPicked(null)
      setFlat(matchMedia(STILL).matches) // turned, the tree would not tell all at once
    }
    setOn(next)
    if (on.tree && !next.tree) learn.current?.focus()
    else if (next.panel === null && !next.tree && typeof on.panel === 'string') ({ course: voyage, builder: build, stock: store, technologies: learn })[on.panel]?.current?.focus()
  }
  const open = (which: Opened) => show(toggled(on, which, trees))
  const close = () => show({ panel: null, tree: false })
  const toShip = () => show({ ...on, tree: false })
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' && (event.ctrlKey || event.metaKey || event.altKey || event.repeat)) return
      if (event.key === 'Escape' && message) return read() // it is above the panels
      const letter = event.key.toLowerCase()
      if (inTree && letter === 'f') setFlat((flat) => !flat)
      if (!inTree && letter === 'v') look()
      if (letter === 't' && building && turns(last.current.tool)) turn()
      show(pressed(on, event.key, finger, trees))
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [on, inTree, trees, finger, message])
  const [crewShown, setCrewShown] = useState(true)

  const { deck, seen, connected } = live
  useEffect(() => {
    if (!deck || !canvas.current) return
    let view: View
    try {
      view = new View(canvas.current, deck, (on) => setPanel((panel) => clicked(panel, on, last.current.live.printers, last.current.live.capsules)), setCrewShown, setNamed, draw)
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const { live: { seen, systems, sky, deck, printers, capsules, painted, crew, lore, study, connected }, chosen, plan, inTree, labels, picked, flat } = last.current
      const seconds = Math.max(0, now - before) / 1000
      if (inTree && lore && study) {
        try {
          view.showTree({ lore, study, labels, picked, flat, aside: side.current ? innerWidth - side.current.offsetLeft : 0 }, setPicked, seconds)
        } catch (error) {
          console.error(error)
          setTreeless(true)
        }
      } else {
        if (deck) view.build(deck, printers, capsules, painted, plan, lore?.materials ?? null)
        view.know(systems)
        if (seen) {
          view.show(seen, sky, crew, chosen, portrait.current, name.current, connected, seconds)
          if (looks.current === 'deck') {
            const tools = document.querySelector('.builder')
            if (tools) view.above(tools.getBoundingClientRect())
          } else if (looks.current && sky && seen.voyage) view.look(looks.current === 'sun' ? TO_THE_SUN : seen.voyage.planet, sky, Array.from(document.querySelectorAll('.panel, .help'), (panel) => panel.getBoundingClientRect()))
          looks.current = null
        }
      }
      before = now
      request = requestAnimationFrame(image)
    })
    return () => {
      cancelAnimationFrame(request)
      view.dispose()
    }
  }, [deck === null]) // the view follows the deck by itself: neither a cell built nor a new welcome may make it again

  const [beside, next] = [seen?.voyage?.planet, seen?.course.next].map((planet) => planetOf(live.systems, seen?.system, planet))
  const person = live.crew.find(({ who }) => keyOf(who) === chosen)
  return (
    <>
      {/* A click takes the focus: the panel it opens then has no ring around, as from a button. */}
      <canvas ref={canvas} className="view" tabIndex={-1} />
      <div ref={name} className={inTree ? 'planet-name away' : 'planet-name'}>{named === TO_THE_SUN ? t.sun : named && planetOf(live.systems, seen?.system, named)?.name}</div>
      <div className="hud">
        <div className="panel">
          <h1>{t.title}</h1>
          <span className="quiet version">{t.version(version)}</span>
          {me.admin && <a href="/admin">{t.toAdmin}</a>}
        </div>
        <div className="panel">
          {seen && <span className="figures">{t.time(seen.time)}</span>}
          {seen && connected && <span className={seen.vigil.guards ? 'figures guarded' : 'figures exposed'}>{t.vigil(seen.vigil)}</span>}
          {seen && connected && (
            <button ref={voyage} type="button" className="voyage figures" aria-expanded={panel === 'course'} title={t.course.open}
              onClick={() => open('course')}>
              {seen.voyage && beside && <span>{t.voyage(beside.name, seen.voyage)}</span>}
              {next && <span>{t.next(next.name)}</span>}
              {seen.jump.to && <span>{t.jump(seen.jump, systemOf(live.systems, seen.jump.to)?.name)}</span>}
            </button>
          )}
          {seen && connected && !finger && <button ref={build} type="button" aria-expanded={building} onClick={() => open('builder')}>{t.builder.open}</button>}
          {seen && connected && <button ref={store} type="button" aria-expanded={panel === 'stock'} onClick={() => open('stock')}>{t.stock.title}</button>}
          {seen && connected && <button ref={learn} type="button" aria-expanded={inTree || panel === 'technologies'} onClick={() => open('technologies')}>{t.technologies.title}</button>}
          {seen?.works && connected && <span className="figures">{t.works(seen.works)}</span>}
          <span role="status" className="quiet">{connected ? (crewShown ? '' : t.crewLate) : seen ? t.lost : t.connecting}</span>
        </div>
        {panel === 'course' && seen && <Course seen={seen} systems={live.systems} speeds={live.speeds} lore={lore} onLook={look} onClose={close} onRefused={onRefused} />}
        {panel === 'stock' && seen && <Stock stock={live.stock} lore={lore} onClose={close} />}
        {panel === 'technologies' && lore && study && <Technologies lore={lore} study={study} onClose={close} onRefused={onRefused} />}
        {printer && lore && <Printer key={`${printer.at.x} ${printer.at.z}`} printer={printer} lore={lore} study={study} onClose={close} onRefused={onRefused} />}
        {capsule && <Capsule key={`${capsule.at.x} ${capsule.at.z}`} capsule={capsule} lore={lore} planet={planetOf(live.systems, seen?.system, capsule.planet)} onClose={close} onRefused={onRefused} />}
        {person && <Person person={person} load={materialOf(lore, person.load)?.name ?? null} suit={suitOf(live.crew, person.who)} portrait={portrait} />}
        {building && <Builder drafted={drafted} tool={tool} connected={connected} onTool={setTool} onTurn={turn} onUndo={() => drafting.undo()} onDrop={() => drafting.drop()} onOrder={() => void drafting.order()} onClose={close} />}
        {inTree && <TreeOfLight lore={lore} study={study} picked={picked} flat={flat} side={side} onFlat={() => setFlat(!flat)} onList={() => show({ panel: 'technologies', tree: false })} onBack={toShip} onRefused={onRefused} />}
        {message && <Found key={message.about.id} learned={message} systems={live.systems} onClose={read} />}
        {broken ? <p className="panel message">{t.noWebGL}</p> : <p className="quiet help">{inTree ? (flat ? t.technologies.tree.helpFlat : t.technologies.tree.help) : building ? t.builder.help : t.help(!finger)}</p>}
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
function Person({ person, load, suit, portrait }: { person: SeenPerson; load: string | null; suit: number | null; portrait: Ref<HTMLDivElement> }) {
  return (
    <section className="panel person">
      <div ref={portrait} className="portrait" tabIndex={0} role="img" aria-label={t.crew.portrait(person.who)} title={t.crew.turn} />
      <h2>{suit !== null && <span className="suit" style={{ background: `var(--color-suit-${suit})` }} />}{t.name(person.who)}</h2>
      <p className="quiet">{t.crew.kind(person.who)}</p>
      <dl>
        <dt>{t.crew.doing}</dt><dd>{t.crew.activity(person, load)}</dd>
        <dt>{t.crew.where}</dt><dd>{t.crew.place(person.place)}</dd>
        {(person.doing === 'walks' || person.thing) && t.crew.destination(person) && <><dt>{t.crew.towards}</dt><dd>{t.crew.destination(person)}</dd></>}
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
