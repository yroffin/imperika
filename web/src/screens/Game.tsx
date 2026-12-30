import { useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import { decide, isRefused, tryStrokes } from '../api/client'
import { type Cell, LONGEST_DRAFT, type Me, type SeenSky, type Strip, type Way } from '../api/contract'
import { oneAt } from '../api/corners'
import { keyOf, suitOf } from '../api/crew'
import { Drafting } from '../api/draft'
import { type Learned, learnedSince, type Lore } from '../api/found'
import { useLive } from '../api/live'
import { materialOf } from '../api/lore'
import { planetOf } from '../api/systems'
import { berths, gestureOf, shapeOf, turned, turns } from '../api/tools'
import { t } from '../i18n'
import { type Rect, roomIn } from '../render/framing'
import { type Target, TO_THE_SUN } from '../render/look'
import type { Plan } from '../render/plan-mesh'
import { NOTHING_OVER } from '../render/tree-turn'
import { View } from '../render/view'
import { Band } from './Band'
import { Bar, Camera } from './Bar'
import { Builder } from './Builder'
import { Capsule } from './Capsule'
import { Course } from './Course'
import { Deciding } from './Deciding'
import { Found } from './Found'
import { labelsOf } from './labels'
import { Menu } from './Menu'
import { clicked, decided, listed, type OnScreen, type Opened, type Panel, pressed, toggled } from './panel'
import { Person } from './Person'
import { Printer } from './Printer'
import { Stock } from './Stock'
import { Technologies } from './Technologies'
import { EMPTY_HAND, toolOf } from './tools'
import { TreeOfLight, TreeTools } from './TreeOfLight'

/** Windows where a panel leaves no room for the planet: as in index.css. */
const SMALL = '(max-width: 640px), (max-height: 560px)'
/** Windows where the builder is lower, to leave room for the deck: as in index.css. */
const LOW = '(max-height: 799px)'
/** The main pointer is a finger: one does not draw on the deck with it. */
const FINGER = '(pointer: coarse)'
/** Nothing is to move by itself. */
const STILL = '(prefers-reduced-motion: reduce)'
/** Under this width, the tree goes beside the panel of the goal. In a wider window, it stays in the middle. */
const BESIDE = 1400
const NOTHING: readonly Strip[] = []

/** What is over the view, in pixels: each has its mark, `data-over`. What is always there, at the top and at the bottom, is its edge. */
const over = (marks: string): readonly Rect[] => Array.from(document.querySelectorAll(marks), (one) => one.getBoundingClientRect()).filter(({ width }) => width > 0)
const EDGES = '[data-over="edge"]'
const ALL = '[data-over]'

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const portrait = useRef<HTMLDivElement>(null)
  const name = useRef<HTMLDivElement>(null)
  const view = useRef<View | null>(null)
  const buttons = useRef(new Map<Opened, HTMLButtonElement | null>())
  const buttonOf = (opens: Opened) => (button: HTMLButtonElement | null) => void buttons.current.set(opens, button)
  const goal = useRef<HTMLElement>(null)
  const side = useRef<HTMLElement>(null)
  const { lore, study } = live
  const [on, setOn] = useState<OnScreen>({ panel: null, tree: false })
  const [broken, setBroken] = useState(false)
  /** The tree was tried, and cannot be drawn. */
  const [treeless, setTreeless] = useState(false)
  const small = useMedia(SMALL)
  const low = useMedia(LOW)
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
  const { decisions } = live
  useEffect(() => { if (panel === 'deciding' && decisions.length === 0) setPanel(() => null) }, [panel, decisions]) // the last one was made, maybe by someone else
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

  // The draft, and the tool of each tab, are kept while the builder is closed.
  const [hand, setHand] = useState(EMPTY_HAND)
  const tool = toolOf(hand)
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

  const last = useRef({ live, panel, chosen, plan, tool, way, inTree, labels, picked, flat })
  useEffect(() => { last.current = { live, panel, chosen, plan, tool, way, inTree, labels, picked, flat } })
  /** Asked for, and done at the next image: the panels closed are then gone, and those opened are there. Alone is once no panel is left. */
  const looks = useRef<{ readonly at: 'planet' | 'sun' | 'deck'; readonly alone: boolean } | null>(null)
  function look(at: 'planet' | 'sun' = 'planet') {
    if (!last.current.live.sky) return // during a jump, there is nothing to look at
    const alone = matchMedia(SMALL).matches || last.current.panel === 'builder' || last.current.panel === 'course'
    if (alone) setPanel(() => null)
    looks.current = { at, alone }
  }
  /** Turns the view as it was asked. When there is no place for the planet beside a panel, this one goes, and the view looks again. */
  function turnTo(view: View, sky: SeenSky | null, planet: string | undefined) {
    const asked = looks.current
    if (!asked || (asked.alone && last.current.panel !== null)) return
    looks.current = null
    if (asked.at === 'deck') {
      if (last.current.panel === 'builder') view.above(roomIn({ width: innerWidth, height: innerHeight }, over(`${EDGES}, .builder`)))
    } else if (sky && planet && !view.look(asked.at === 'sun' ? TO_THE_SUN : planet, sky, over(ALL)) && last.current.panel !== null) {
      setPanel(() => null)
      looks.current = { at: asked.at, alone: true }
    }
  }
  /** What is over the tree at each side. */
  const around = useRef(NOTHING_OVER)
  const beside = picked !== null
  useLayoutEffect(() => {
    if (!inTree) return
    const measure = () => {
      const { top, bottom } = roomIn({ width: innerWidth, height: innerHeight }, over(EDGES))
      around.current = {
        top, bottom: innerHeight - bottom,
        left: goal.current && (beside || innerWidth < BESIDE) ? goal.current.getBoundingClientRect().right : 0,
        right: side.current ? innerWidth - side.current.getBoundingClientRect().left : 0,
      }
    }
    measure()
    addEventListener('resize', measure)
    return () => removeEventListener('resize', measure)
  }, [inTree, beside, live.connected])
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
      looks.current = { at: 'deck', alone: false }
    }
    if (next.tree && !on.tree) {
      setPicked(null)
      setFlat(matchMedia(STILL).matches) // turned, the tree would not tell all at once
    }
    setOn(next)
    if (on.tree && !next.tree) buttons.current.get('technologies')?.focus()
    else if (next.panel === null && !next.tree && typeof on.panel === 'string') buttons.current.get(on.panel)?.focus()
  }
  const open = (which: Opened) => show(toggled(on, which, trees))
  const close = () => show({ panel: null, tree: false })
  const toShip = () => show({ ...on, tree: false })
  const toList = () => show({ panel: 'technologies', tree: false })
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
    let shown: View
    try {
      shown = new View(canvas.current, deck, (on) => setPanel((panel) => clicked(panel, on, last.current.live.printers, last.current.live.capsules)), setCrewShown, setNamed, draw, () => over(EDGES))
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    view.current = shown
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const { live: { seen, systems, sky, deck, printers, capsules, painted, crew, lore, study, connected }, chosen, plan, inTree, labels, picked, flat } = last.current
      const seconds = Math.max(0, now - before) / 1000
      if (inTree && lore && study) {
        try {
          shown.showTree({ lore, study, labels, picked, flat, over: around.current }, setPicked, seconds)
        } catch (error) {
          console.error(error)
          setTreeless(true)
        }
      } else {
        if (deck) shown.build(deck, printers, capsules, painted, plan, lore?.materials ?? null)
        shown.know(systems)
        if (seen) {
          shown.show(seen, sky, crew, chosen, portrait.current, name.current, connected, seconds)
          if (looks.current) turnTo(shown, sky, seen.voyage?.planet)
        }
      }
      before = now
      request = requestAnimationFrame(image)
    })
    return () => {
      cancelAnimationFrame(request)
      view.current = null
      shown.dispose()
    }
  }, [deck === null]) // the view follows the deck by itself: neither a cell built nor a new welcome may make it again

  const person = live.crew.find(({ who }) => keyOf(who) === chosen)
  const linked = seen !== null && connected
  return (
    <>
      {/* A click takes the focus: the panel it opens then has no ring around, as from a button. */}
      <canvas ref={canvas} className="view" tabIndex={-1} />
      <div ref={name} className={inTree ? 'planet-name away' : 'planet-name'}>{named === TO_THE_SUN ? t.sun : named && planetOf(live.systems, seen?.system, named)?.name}</div>
      <div className={building ? 'hud opened building' : panel ? 'hud opened' : 'hud'}>
        <Band seen={seen} systems={live.systems} stock={live.stock} lore={lore} crew={live.crew} connected={connected} small={small} course={panel === 'course'} menu={panel === 'menu'} menuButton={buttonOf('menu')}
          onCourse={() => open('course')} onStock={() => open('stock')} onMenu={() => open('menu')} />
        <div className="notices">
          <p role="status" className="panel" data-over="">{connected ? (crewShown ? '' : t.crewLate) : seen ? t.lost : t.connecting}</p>
          {broken && <p className="panel">{t.noWebGL}</p>}
          {message && <Found key={message.about.id} learned={message} systems={live.systems} onClose={read} />}
        </div>
        {linked && !inTree && listed(panel) && <Deciding decisions={decisions} study={study} lore={lore} systems={live.systems} system={seen.system} small={small} open={panel === 'deciding'} button={buttonOf('deciding')}
          onDecide={(decision) => show(decided(on, decision, trees))} onStudy={() => open('technologies')} onOpen={() => open('deciding')} />}
        {panel === 'menu' && <Menu version={version} admin={me.admin} finger={finger} onClose={close} />}
        {panel === 'course' && seen && <Course seen={seen} systems={live.systems} speeds={live.speeds} lore={lore} onLook={look} onClose={close} onRefused={onRefused} />}
        {panel === 'stock' && seen && <Stock stock={live.stock} lore={lore} onClose={close} />}
        {panel === 'technologies' && lore && study && <Technologies lore={lore} study={study} onClose={close} onRefused={onRefused} />}
        {printer && lore && <Printer key={`${printer.at.x} ${printer.at.z}`} printer={printer} lore={lore} study={study} onClose={close} onRefused={onRefused} />}
        {capsule && <Capsule key={`${capsule.at.x} ${capsule.at.z}`} capsule={capsule} lore={lore} planet={planetOf(live.systems, seen?.system, capsule.planet)} onClose={close} onRefused={onRefused} />}
        {person && <Person person={person} load={materialOf(lore, person.load)?.name ?? null} suit={suitOf(live.crew, person.who)} portrait={portrait} onClose={close} />}
        {building && <Builder drafted={drafted} hand={hand} connected={connected} low={low} onHand={setHand} onTurn={turn} onUndo={() => drafting.undo()} onDrop={() => drafting.drop()} onOrder={() => void drafting.order()} onClose={close} />}
        {inTree && <TreeOfLight lore={lore} study={study} picked={picked} flat={flat} goal={goal} side={side} onList={toList} onBack={toShip} onRefused={onRefused} />}
        {linked && <Bar open={inTree ? 'technologies' : typeof panel === 'string' && panel !== 'deciding' ? panel : null} finger={finger} buttons={buttonOf} onOpen={open} />}
        {inTree ? <TreeTools flat={flat} onFlat={() => setFlat(!flat)} onList={toList} /> : seen && !broken && <Camera finger={finger} onDo={(does) => (does === 'planet' ? look() : does === 'back' ? view.current?.back() : view.current?.quarter(does === 'left' ? -1 : 1))} />}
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
