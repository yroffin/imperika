import { type Color, PerspectiveCamera, Scene, type WebGLRenderer } from 'three'
import type { KnownLore, KnownTechnology, SeenStudy } from '../api/contract'
import { FIELD } from './framing'
import type { Paint } from './shine'
import { type At, SPREADS, TreeLinks } from './tree-links'
import { type Look, looksOf, spreads } from './tree-looks'
import { type Label, TreeNames } from './tree-names'
import { RING, TreeNodes } from './tree-nodes'
import { APART, type Arrow, flattened, LEVEL, type Order, orderOf, ringed, type Ringed, towards, wayTo } from './tree-places'
import { type Over, pixelsAt, type Places, placed, READABLE, seenAt, type Size, sizeOf, Turning } from './tree-turn'

/** What the tree is to show. The same objects until something changes. */
export interface TreeShown {
  readonly lore: Pick<KnownLore, 'technologies'>
  readonly study: SeenStudy
  /** What is written beside each technology. */
  readonly labels: readonly Label[]
  /** The one chosen, by its place in the file, null for none. */
  readonly picked: number | null
  /** Whether it is unfolded on a plane. */
  readonly flat: boolean
  /** What is over the tree at each side of the window. The same object until it changes. */
  readonly over: Over
}

/** Pixels the pointer may move and still be a click, and those around a node that still choose it. */
const STILL = 5
const REACH = 16
/** Height of a name and its recipe together, for a click, in tiles. */
const WRITTEN = 0.55
const NOBODY = { solid: 0, outline: 0, ring: 0, point: 0, filled: 0, runs: false, flickers: false } satisfies Look

/** The last order found: it takes long for a large graph, and always gives the same. */
let last: { readonly graph: string; readonly order: Order } | null = null
const graphOf = (technologies: readonly KnownTechnology[]) => JSON.stringify(technologies.map(({ column, needs }) => [column, needs]))

/** The technologies as a tree made of light, in the canvas of the ship and in its place (ADR 0037). It changes nothing of the world, and says who is chosen. */
export class TreeScene {
  readonly scene = new Scene()
  readonly #camera = new PerspectiveCamera((FIELD * 180) / Math.PI, 1, 0.1, 400)
  readonly #canvas: HTMLCanvasElement
  readonly #onPick: (picked: number | null) => void
  readonly #paint: Record<'known' | 'studied' | 'reach' | 'later' | 'way', Color>
  readonly #graph: string
  readonly #order: Order
  readonly #rings: readonly Ringed[]
  /** How far to the right each slot is on the plane. */
  #flat: readonly number[]
  #size: Size
  /** Which ones are on the way to the goal. */
  #way: readonly boolean[] = []
  readonly #nodes: TreeNodes
  readonly #links: TreeLinks
  readonly #names: TreeNames
  readonly #turning: Turning
  readonly #places: Places
  /** Where each is in the window, by three numbers. */
  readonly #seen: Float32Array
  #shown: TreeShown
  /** The looks as the server tells them, and until when some keep the light that they have. */
  #looks: readonly Look[] = []
  readonly #until: Float32Array
  /** The seconds shown. Still with reduced motion. */
  #time = 0
  readonly #reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
  readonly #gone = new AbortController()

  constructor(canvas: HTMLCanvasElement, shown: TreeShown, paint: Paint, onPick: (picked: number | null) => void) {
    this.#canvas = canvas
    this.#onPick = onPick
    this.#shown = shown
    this.scene.background = paint('space')
    this.#paint = { known: paint('tree-known'), studied: paint('tree-studied'), reach: paint('tree-reach'), later: paint('tree-later'), way: paint('tree-way') }
    const { lore: { technologies }, study, labels } = shown
    const count = technologies.length
    this.#graph = graphOf(technologies)
    if (last?.graph !== this.#graph) last = { graph: this.#graph, order: orderOf(technologies) }
    this.#order = last.order
    this.#rings = ringed(this.#order, technologies)
    this.#places = { ring: new Float32Array(3 * count), flat: new Float32Array(3 * count), now: new Float32Array(3 * count) }
    this.#seen = new Float32Array(3 * count)
    this.#until = new Float32Array(count)
    this.#names = new TreeNames(count, paint)
    this.#names.write(labels)
    this.#flat = flattened(this.#order, this.#names.wide)
    this.#size = this.#measure()
    this.#place()
    this.#nodes = new TreeNodes(count)
    this.#links = new TreeLinks(this.#order.links, this.#at, paint)
    const { clientWidth: width, clientHeight } = canvas
    this.#turning = new Turning(this.#size, width, Math.max(clientHeight, 1), shown.flat, this.#around(study.goal), shown.over)
    this.#light()
    this.scene.add(this.#links.mesh, this.#nodes.mesh, this.#names.mesh)
    this.#listen()
  }

  /** Whether these technologies are the ones of the tree: with another graph, another tree is to be made. */
  fits(technologies: readonly KnownTechnology[]): boolean {
    return technologies === this.#shown.lore.technologies || graphOf(technologies) === this.#graph
  }

  /** Draws one image, with the real seconds since the last one. */
  show(renderer: WebGLRenderer, shown: TreeShown, seconds: number): void {
    const before = this.#shown
    this.#shown = shown
    const moves = !this.#reducedMotion.matches
    if (shown.labels !== before.labels && this.#names.write(shown.labels)) {
      this.#flat = flattened(this.#order, this.#names.wide)
      this.#size = this.#measure()
      this.#place()
      this.#links.spread(this.#at)
      this.#turning.resize(this.#size)
    }
    if (moves) this.#time += seconds
    if (shown.study !== before.study || shown.lore !== before.lore) {
      if (moves) this.#spread(before.study, shown.study)
      this.#light()
    } else if (shown.picked !== before.picked) this.#light()
    if (shown.picked !== null && shown.picked !== before.picked) this.#bring(shown.picked)

    const { clientWidth: width, clientHeight } = this.#canvas
    const height = Math.max(clientHeight, 1)
    this.#turning.window(width, height, shown.over)
    this.#turning.advance(seconds, shown.flat, shown.picked !== null, moves, shown.over.right - shown.over.left)
    const { shown: pose, fold, aside, lift } = this.#turning
    placed(this.#places, pose.turn, fold)
    seenAt(this.#seen, this.#places, pose, aside, width, height, lift)
    this.#camera.aspect = width / height
    this.#camera.setViewOffset(width, height, aside / 2, lift / 2, width, height) // it gives the lens its new shape too
    this.#camera.position.set(pose.x, pose.y + Math.sin(pose.tilt) * pose.distance, Math.cos(pose.tilt) * pose.distance)
    this.#camera.rotation.set(-pose.tilt, 0, 0)
    const { around } = this.#size
    for (let i = 0; i < this.#until.length; i++) {
      const until = this.#until[i] as number
      if (until === 0 || until > this.#time) continue
      this.#until[i] = 0
      this.#dress(i)
    }
    this.#nodes.show(this.#places.now, pose.turn, fold, pose.distance, around, this.#time, moves, seconds)
    this.#links.show(pose.turn, fold, pose.distance, around, this.#time, moves)
    this.#names.show(this.#places.now, this.#seen, shown.picked, fold, pose.distance, around, height, moves ? seconds : 1)
    renderer.clear()
    renderer.render(this.scene, this.#camera)
  }

  /** Gives back what the graphics card holds. */
  dispose(): void {
    this.#gone.abort()
    for (const mesh of [this.#nodes.mesh, this.#links.mesh, this.#names.mesh]) {
      mesh.geometry.dispose()
      mesh.material.dispose()
    }
    this.#nodes.mesh.dispose()
    this.#names.dispose()
  }

  readonly #at: At = (slot) => {
    const { angle, far } = this.#rings[slot] as Ringed
    const y = this.#levelOf(slot) * LEVEL
    return { ring: [Math.sin(angle) * far, y, Math.cos(angle) * far], flat: [this.#flat[slot] as number, y, 0] }
  }

  #levelOf(slot: number): number {
    return this.#order.levels.findIndex((level) => level.includes(slot))
  }

  #place(): void {
    for (let i = 0; i < this.#places.now.length / 3; i++) {
      const { ring, flat } = this.#at(i)
      this.#places.ring.set(ring, 3 * i)
      this.#places.flat.set(flat, 3 * i)
    }
  }

  /** The widest ring, and the plane with its names. */
  #measure(): Size {
    const across = this.#names.wide.map((wide, i) => Math.max(-(this.#flat[i] as number), (this.#flat[i] as number) + APART + wide))
    return sizeOf(this.#order.levels.length, Math.max(1, ...this.#rings.map(({ far }) => far)), 2 * Math.max(1, ...across))
  }

  /** Where one is on the plane, to look around it. */
  #around(of: number | null): { readonly x: number; readonly y: number } | null {
    return of === null ? null : { x: this.#places.flat[3 * of] ?? 0, y: this.#places.flat[3 * of + 1] ?? 0 }
  }

  #bring(picked: number): void {
    const around = this.#around(picked)
    if (around && this.#rings[picked]) this.#turning.bring(this.#rings[picked].angle, around.x + ((this.#names.wide[picked] ?? 0) + APART) / 2, around.y)
  }

  /** Lights all as the server tells, but for those that wait for a light on its way. */
  #light(): void {
    const { lore: { technologies }, study } = this.#shown
    this.#looks = looksOf(technologies, study)
    this.#way = wayTo(technologies, study.goal)
    for (let i = 0; i < technologies.length; i++) if (this.#until[i] === 0) this.#dress(i)
    this.#links.light(study.progress.map(({ standing }) => standing === 'known'), this.#way)
  }

  #dress(i: number): void {
    const { lore: { technologies }, study: { progress, goal }, picked } = this.#shown
    const standing = technologies[i]?.about ? (progress[i]?.standing ?? 'later') : 'later'
    const way = this.#way[i] === true
    const tint = standing === 'later' && way ? this.#paint.way : this.#paint[standing]
    const glow = { known: 0.45, studied: 0.6, reach: 0.25, later: 0.1 }[standing] + (way ? 0.25 : 0) + (goal === i ? 0.4 : 0) + (picked === i ? 0.5 : 0)
    this.#nodes.dress(i, this.#looks[i] ?? NOBODY, tint, glow)
  }

  /** What was just learned shines, and its light goes to what it brings within reach, which changes when it is there. */
  #spread(before: SeenStudy, after: SeenStudy): void {
    for (const [need, to] of spreads(this.#shown.lore.technologies, before.progress, after.progress)) {
      this.#links.send(need, to, this.#time)
      this.#until[to] = this.#time + SPREADS
    }
  }

  /** The one under the pointer: its node, or what is written beside it. The closest to the eye comes first. */
  #under(clientX: number, clientY: number): number | null {
    const { left, top, height } = this.#canvas.getBoundingClientRect()
    const [x, y] = [clientX - left, clientY - top]
    let found: number | null = null
    let least = Infinity
    for (let i = 0; i < this.#places.now.length / 3; i++) {
      const [right, down, away] = [this.#seen[3 * i] as number, this.#seen[3 * i + 1] as number, this.#seen[3 * i + 2] as number]
      if (away <= 0) continue
      const pixels = pixelsAt(away, height)
      const on = Math.hypot(x - right, y - down) < Math.max(REACH, RING * pixels)
      const beside = x > right && x < right + (APART + (this.#names.wide[i] ?? 0)) * pixels && Math.abs(y - down) < Math.max(READABLE, (WRITTEN / 2) * pixels)
      if (!on && !beside) continue
      const rank = on ? away : away + 1000 // a node before the name of another
      if (rank >= least) continue
      least = rank
      found = i
    }
    return found
  }

  #listen(): void {
    const canvas = this.#canvas
    const { signal } = this.#gone
    let held: { x: number; y: number } | null = null
    let pressed: { x: number; y: number } | null = null // null once it is a drag
    canvas.addEventListener('wheel', (event) => {
      event.preventDefault()
      const { left, top, width, height } = canvas.getBoundingClientRect()
      const half = height / 2
      this.#turning.zoom(Math.exp(Math.sign(event.deltaY) * 0.1), (event.clientX - left - (width - this.#turning.aside) / 2) / half, 1 - (event.clientY - top + this.#turning.lift / 2) / half)
    }, { passive: false, signal })
    canvas.addEventListener('contextmenu', (event) => event.preventDefault(), { signal })
    canvas.addEventListener('pointerdown', (event) => {
      if (!event.isPrimary) return
      canvas.setPointerCapture(event.pointerId)
      held = { x: event.clientX, y: event.clientY }
      pressed = event.button === 0 ? held : null
    }, { signal })
    canvas.addEventListener('pointermove', (event) => {
      if (!event.isPrimary || !held) return
      if (pressed && Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) <= STILL) return
      pressed = null
      this.#turning.drag((event.clientX - held.x) / canvas.clientHeight, (event.clientY - held.y) / canvas.clientHeight)
      held = { x: event.clientX, y: event.clientY }
    }, { signal })
    canvas.addEventListener('pointerup', (event) => {
      if (!event.isPrimary) return
      if (pressed) this.#onPick(this.#under(event.clientX, event.clientY))
      held = pressed = null
    }, { signal })
    canvas.addEventListener('pointercancel', () => { held = pressed = null }, { signal })
    addEventListener('keydown', (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return
      if (isArrow(event.key)) {
        event.preventDefault() // the panel at the side would scroll
        const { lore: { technologies }, study: { goal }, picked } = this.#shown
        return this.#onPick(towards(this.#order, technologies, this.#flat, picked, event.key, goal))
      }
      if (event.repeat) return
      // The letters of the ship: the same key turns the same way.
      const letter = event.key.toLowerCase()
      if (letter === 'a') this.#turning.quarter(1)
      if (letter === 'e') this.#turning.quarter(-1)
      if (letter === 'r') this.#turning.back(this.#around(this.#shown.study.goal))
    }, { signal })
  }
}

const isArrow = (key: string): key is Arrow => key === 'ArrowUp' || key === 'ArrowDown' || key === 'ArrowLeft' || key === 'ArrowRight'
