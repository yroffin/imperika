import { AmbientLight, Box3, type BufferGeometry, DirectionalLight, Group, InstancedMesh, LineSegments, Mesh, PerspectiveCamera, Points, Raycaster, Scene, Vector2, Vector3, WebGLRenderer, type WebGLRenderTarget } from 'three'
import crewFile from './crew.glb?url'
import { type Cell, CELLS_PER_TILE, type Deck, type KnownMaterial, type KnownSystem, type Mark, type Seen, type SeenCapsule, type SeenPerson, type SeenPrinter, type SeenSky, type Thing, THING_WIDE } from '../api/contract'
import { berthAt, markOf, thingOf } from '../api/tools'
import { insist } from '../retry'
import { cellAt, stroked } from './aim'
import { aim } from './camera'
import type { Outside } from './capsules-mesh'
import { CrewMesh, MOST } from './crew-mesh'
import { CubesMesh } from './cubes-mesh'
import { DeckMesh } from './deck-mesh'
import { Drift, NUMBERS } from './drift'
import { Dust, goingOf } from './dust'
import { Fade, FADES } from './fade'
import { type Axis, awayFrom, type Box, clearOf, drag, FIELD, type Framing, frameAbove, HALF, hold, orbit, type Pointer, type Rect, roomIn, type Size, slide, zoom } from './framing'
import { hullGeometry } from './hull'
import { frameOpening, glide, hides, lookAt, type Scenery, shapeOf, SUN, type Target, TO_THE_SUN } from './look'
import { MarksMesh } from './marks-mesh'
import { themeColour } from './palette'
import { bringPeople, type Clothed } from './people'
import { type Body, nearest } from './pick'
import { type Plan, PlanMesh } from './plan-mesh'
import { Planets, SMALLEST } from './planets'
import { Portrait } from './portrait'
import { reflections, shining } from './shine'
import { bringSky, type Stars } from './sky'
import { frontsOf, ThingsMesh } from './things-mesh'
import { TreeScene, type TreeShown } from './tree'
import { VigilMesh } from './vigil-mesh'

/** Where the stars of each system are: a file by its id, made by assets/sky (ADR 0038). Only those of the systems seen are brought. */
const SKIES = import.meta.glob<string>('./skies/*.bin', { query: '?url', import: 'default', eager: true })

/** The stars of a system, null while they come, and how much of them is seen once there: they come gently, also when they are late. */
interface Far {
  readonly system: string
  stars: Stars | null
  come: number
}

/** Pixels the pointer may move and still be a click. */
const STILL = 5
/** Pixels around a body that still choose it: they are small on the screen. */
const REACH = 12

const NONE: readonly Mark[] = []

/** The place of the Sun, where planets have theirs in the drift. */
const THE_SUN = -1

/** Seconds to turn towards a planet, or above the deck. */
const TURNS = 1.2
/** Pixels between a planet and its name. */
const APART = 6

/** Tiles between the hull and where the camera may be. */
const MARGIN = 0.3

/** The box around the hull that the camera stays out of. */
function around(hull: BufferGeometry): Box {
  hull.computeBoundingBox()
  const { min, max } = hull.boundingBox ?? new Box3()
  return { low: [min.x - MARGIN, min.y - MARGIN, min.z - MARGIN], high: [max.x + MARGIN, max.y + MARGIN, max.z + MARGIN] }
}

/** Space, plain until its stars are there. Its camera turns but never moves: all is seen from the ark. What is around the
 * ark turns when the bow does. */
function space(): { scene: Scene; around: Group; camera: PerspectiveCamera } {
  const scene = new Scene()
  scene.background = themeColour('space')
  const around = new Group()
  scene.add(around)
  return { scene, around, camera: new PerspectiveCamera() }
}

/** The 3D view: shows the world, never changes it. Throws when the browser has no WebGL. Says when the crew cannot be
 * shown yet, and when it is there, what has its name written, if anything, and the strokes drawn. */
export class View {
  readonly #canvas: HTMLCanvasElement
  readonly #renderer: WebGLRenderer
  readonly #scene = new Scene()
  readonly #camera = new PerspectiveCamera()
  readonly #sky = space()
  /** Those of the systems seen so far. */
  readonly #stars: Far[] = []
  readonly #fading = new Fade()
  /** The system of the last image, null during a jump. */
  #system: string | null = null
  readonly #planets = new Planets()
  readonly #drift = new Drift()
  readonly #deck: DeckMesh
  /** Those on the floors, and the one a tool is about to paint. */
  readonly #marks = new MarksMesh()
  readonly #next = new MarksMesh()
  /** The things on the deck, and the one a tool is about to place. */
  readonly #things: ThingsMesh
  readonly #cubes: CubesMesh
  /** What the builder shows, and whether it is open: null when it is not. */
  readonly #planned: PlanMesh
  #plan: Plan | null = null
  /** The plan shown: the one of the draft, or the deck. */
  #shownDeck: Deck
  /** Where the stroke under way began, null when there is none, and the cells aimed at, from corner to corner. */
  #from: Cell | null = null
  #aimed: readonly [from: Cell, to: Cell] | null = null
  /** Where the pointer was last seen on the canvas, null when it is not. */
  #pointed: Pointer | null = null
  /** Whether Space is held: the left button moves the deck, also with a tool. */
  #space = false
  readonly #vigil: VigilMesh
  readonly #dust: Dust
  readonly #crew: CrewMesh
  readonly #portrait: Portrait
  #clothed: Clothed | null = null
  /** Who was chosen in the last image. */
  #chosen: string | null = null
  readonly #reflections: WebGLRenderTarget
  readonly #onChoose: (chosen: string | Thing | null) => void
  readonly #onCrew: (there: boolean) => void
  readonly #onName: (target: Target | null) => void
  readonly #onStroke: (from: Cell, to: Cell) => void
  /** What is always over the view, at its top and at its bottom. */
  readonly #edges: () => readonly Rect[]
  readonly #reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
  /** The size of the deck, in tiles. */
  readonly #width: number
  readonly #depth: number
  /** What the camera stays out of. */
  readonly #ship: Box
  /** Where the capsules go. */
  readonly #outside: Outside
  #framing: Framing
  /** The azimuth shown, on its way to the one of the framing after a quarter turn. */
  #azimuthShown: number
  /** The way to a planet, or above the deck, null once there. */
  #turning: { readonly from: Framing; readonly to: Framing; readonly now: { -readonly [K in keyof Framing]: Framing[K] }; made: number } | null = null
  /** What has its name written: its place in the drift, or THE_SUN, 0 for nothing, and where its name was put. */
  readonly #named = { body: 0, tick: 0, left: 0, top: 0 }
  readonly #way = new Vector3()
  readonly #hull: readonly Axis[]
  /** The tree of the technologies, in place of the ship while it is there. */
  #tree: TreeScene | null = null
  /** What listens to the player for the ship: nothing while the tree is there. */
  #ears = new AbortController()
  readonly #gone = new AbortController()

  constructor(canvas: HTMLCanvasElement, deck: Deck, onChoose: (chosen: string | Thing | null) => void, onCrew: (there: boolean) => void, onName: (target: Target | null) => void, onStroke: (from: Cell, to: Cell) => void, edges: () => readonly Rect[]) {
    this.#canvas = canvas
    this.#onChoose = onChoose
    this.#onCrew = onCrew
    this.#onName = onName
    this.#onStroke = onStroke
    this.#edges = edges
    this.#shownDeck = deck
    this.#renderer = new WebGLRenderer({ canvas, antialias: true })
    this.#renderer.autoClear = false
    this.#reflections = reflections(this.#renderer, themeColour)
    this.#cubes = new CubesMesh(this.#reflections.texture, MOST)
    this.#crew = new CrewMesh(this.#reflections.texture, this.#cubes)
    this.#portrait = new Portrait(canvas, this.#crew, this.#cubes, () => this.#draw())
    this.#width = deck.width / CELLS_PER_TILE
    this.#depth = deck.depth / CELLS_PER_TILE

    const sun = new DirectionalLight(themeColour('sunlight'), 2.2)
    sun.position.set(3, 8, 5)
    this.#vigil = new VigilMesh(this.#width, this.#depth)
    this.#dust = new Dust(this.#width, this.#depth)
    const hull = new Mesh(hullGeometry(deck, themeColour), shining(this.#reflections.texture))
    // After the hull: what is made first is drawn first, and from below the hull hides the deck.
    this.#deck = new DeckMesh(deck)
    this.#things = new ThingsMesh(this.#reflections.texture, themeColour, this.#cubes)
    this.#scene.add(this.#dust.mesh, hull, this.#deck.boxes, this.#marks.mesh, this.#next.mesh, ...this.#things.meshes, this.#cubes.mesh, ...this.#deck.lines, this.#vigil.mesh, this.#crew.mark, this.#crew.robots, sun, new AmbientLight(themeColour('ambient'), 1.6))
    this.#planned = new PlanMesh(this.#scene, this.#deck.boxes.count)
    this.#sky.around.add(this.#planets.mesh)
    this.#ship = around(hull.geometry)
    this.#outside = { planet: new Vector3(-1, 0, 0), ship: this.#ship }
    this.#hull = shapeOf(hull.geometry.getAttribute('position').array)
    this.#framing = this.#opening()
    this.#azimuthShown = this.#framing.azimuth
    this.#listen()
    void this.#bring()
  }

  /** The people come after the deck: they are heavy. Until then, the marks and the clicks already work. */
  async #bring(): Promise<void> {
    const { signal } = this.#gone
    const clothed = await insist(() => bringPeople(crewFile, this.#reflections.texture, themeColour, signal), (error) => {
      console.error(error)
      this.#onCrew(false)
    }, signal)
    if (!clothed) return
    if (signal.aborted) return clothed.dispose()
    this.#clothed = clothed
    const people = this.#crew.wear(clothed)
    this.#scene.add(...people)
    this.#portrait.wear(people)
    this.#onCrew(true)
  }

  /** The stars of a system come after the deck too, once. Nobody is told when they are late: nothing is missing to play. */
  async #bringStars(system: string): Promise<void> {
    const far: Far = { system, stars: null, come: 0 }
    this.#stars.push(far)
    const file = SKIES[`./skies/${system}.bin`]
    if (!file) return console.error(`There is no sky for ${system}: run node assets/sky/make.mjs`) // only while one adds a system: see make check
    const { signal } = this.#gone
    const stars = await insist(() => bringSky(file, themeColour, signal), console.error, signal)
    if (!stars) return
    if (signal.aborted) {
      stars.geometry.dispose()
      return stars.material.dispose()
    }
    stars.visible = false // until it is known which system is shown
    far.stars = stars
    this.#sky.around.add(stars)
  }

  /** Shows the deck as it is now, cell by cell, with what its printers and its capsules hold and do, in the colours of the materials: nothing else is made again. While the builder
   * is open, it is the plan being drawn, with what is not there yet. Once it is closed, a stroke under way is lost. */
  build(deck: Deck, printers: readonly SeenPrinter[], capsules: readonly SeenCapsule[], painted: readonly Mark[], plan: Plan | null, materials: readonly KnownMaterial[] | null): void {
    const other = this.#cubes.know(materials)
    this.#shownDeck = plan?.target ?? deck
    this.#deck.build(this.#shownDeck)
    this.#marks.show(plan?.marks ?? painted)
    if (plan !== this.#plan) {
      this.#plan = plan
      if (!plan?.shape) this.#aim(null)
      else if (this.#pointed) this.#aim(this.#pointed) // an arrow or a printer turns under a pointer that does not move
      if (!plan && this.#named.body === 0) this.#turning = null // the camera stays where it is, unless it goes to a planet
      this.#canvas.classList.toggle('draws', this.#draws())
    }
    this.#things.show(this.#shownDeck, deck, printers, capsules)
    if (other) this.#things.again()
    this.#planned.show(deck, plan)
  }

  /** Takes how the stars and the planets of the systems look. Called for each image: the same ones cost nothing. */
  know(systems: readonly KnownSystem[]): void {
    this.#planets.know(systems)
  }

  /** Goes straight above the deck, seen whole in the middle of the room that is left. */
  above(room: Rect): void {
    this.#forget()
    this.#aim(null)
    this.#goTo(frameAbove(this.#width, this.#depth, this.#window(), room, this.#azimuthShown))
  }

  /** Turns by a quarter, to the left or to the right. */
  quarter(way: -1 | 1): void {
    this.#move(orbit(this.#framing, (way * Math.PI) / 2, 0))
  }

  /** The view of the opening again, at once. */
  back(): void {
    this.#move(this.#opening())
    this.#azimuthShown = this.#framing.azimuth
  }

  /** Whether the left button draws. */
  #draws(): boolean {
    return Boolean(this.#plan?.shape) && !this.#space
  }

  /** Aims at the cell under the pointer, or at those from the beginning of the stroke. Without a pointer, the stroke under way is
   * lost. Where there is no cell, it stays as it was. */
  #aim(pointer: Pointer | null): void {
    this.#pointed = pointer
    if (!pointer) this.#from = null
    const cell = pointer && (this.#from || this.#draws()) ? cellAt(this.#shownDeck, this.#shown(), this.#aspect(), pointer) : null
    if (!cell && this.#from) return
    const berth = cell && this.#plan ? berthAt(this.#plan.berths, cell) : undefined // over a pad, a capsule goes to its middle
    this.#aimed = berth ? [berth, { x: berth.x + THING_WIDE - 1, z: berth.z + THING_WIDE - 1 }] : cell && stroked(this.#plan?.shape ?? 'cell', this.#shownDeck, this.#from ?? cell, cell)
    const mark = this.#aimed && this.#plan ? markOf(this.#plan.tool, this.#plan.way, ...this.#aimed) : null
    const thing = this.#aimed && this.#plan ? thingOf(this.#plan.tool, this.#plan.way, this.#aimed[0]) : null
    this.#planned.aim(mark || thing ? null : this.#aimed) // the mark or the thing shows by itself: lit, it would be pale
    this.#next.show(mark ? [mark] : thing ? frontsOf(thing) : NONE)
    this.#things.aim(thing)
  }

  #aspect(): number {
    return this.#canvas.clientWidth / Math.max(this.#canvas.clientHeight, 1)
  }

  #window(): Size {
    return { width: this.#canvas.clientWidth, height: Math.max(this.#canvas.clientHeight, 1) }
  }

  #opening(): Framing {
    const window = this.#window()
    return frameOpening(this.#width, this.#depth, this.#hull, window, roomIn(window, this.#edges()))
  }

  /** Draws one image, with the real seconds since the last one. The one chosen is also seen alone through the frame.
   * The name is the one of a planet or of the Sun, put beside it. Without the link, the dust stops. During a jump, there is no sky. */
  show(seen: Seen, sky: SeenSky | null, crew: readonly SeenPerson[], chosen: string | null, frame: HTMLElement | null, name: HTMLElement | null, connected: boolean, seconds: number): void {
    if (this.#tree) this.#fell()
    this.#chosen = chosen
    this.#portrait.through(frame)
    const width = this.#canvas.clientWidth
    const height = Math.max(this.#canvas.clientHeight, 1)
    const ratio = this.#fit(width, height)
    this.#turn(seconds)
    const left = this.#framing.azimuth - this.#azimuthShown
    this.#azimuthShown = this.#reducedMotion.matches || Math.abs(left) < 0.001 ? this.#framing.azimuth : this.#azimuthShown + left * Math.min(1, seconds * 10)
    const distance = clearOf(this.#ship, this.#framing, this.#azimuthShown)
    aim(this.#camera, this.#framing, width / height, this.#azimuthShown, distance, MARGIN + awayFrom(this.#ship, this.#framing, this.#azimuthShown, distance))
    this.#fading.follow(seen.tick, sky?.system ?? null, seconds)
    this.#starsAs(sky?.system ?? null, seen.jump.to, ratio, seconds)
    this.#sky.camera.quaternion.copy(this.#camera.quaternion)
    this.#sky.camera.fov = this.#camera.fov
    this.#sky.camera.aspect = this.#camera.aspect
    this.#sky.camera.updateProjectionMatrix()

    if (sky && sky.system === this.#fading.system) this.#drift.follow(seen.tick, sky, this.#reducedMotion.matches, seen.voyage?.left === null)
    this.#drift.advance(seconds)
    this.#sky.around.rotation.y = this.#drift.bow
    this.#planets.show(this.#drift, FIELD / height, this.#fading.seen)
    if (this.#named.body !== 0) this.#name(name, seen.tick, width, height)
    this.#dust.seenFrom(this.#framing.tilt, (2 * HALF) / height)
    this.#dust.advance(seconds, goingOf(seen, connected, this.#reducedMotion.matches))
    this.#vigil.show(seen.vigil, seconds)
    // Without the link, the printers and the capsules stop as the dust does: nobody knows what they do.
    if (seen.voyage && sky) {
      const body = sky.planets.findIndex((one) => one.planet === seen.voyage?.planet) + 1
      if (body > 0) this.#outside.planet.copy(this.#towards(body))
    }
    this.#things.advance(connected ? seconds : 0, !this.#reducedMotion.matches, seen.tick, this.#outside)
    this.#cubes.begin()
    this.#things.carry(this.#outside)
    this.#crew.show(crew, chosen, !this.#reducedMotion.matches, seconds)
    this.#cubes.end()
    if (this.#framing.tilt < 0) this.#crew.mark.visible = false // it is drawn over everything, the hull too
    this.#crew.detail(this.#camera, height)
    this.#draw()
  }

  /** Draws one image of the tree in place of the ship, which is not drawn: it waits as it is, and show brings it back. Throws when the tree cannot be drawn. */
  showTree(shown: TreeShown, onPick: (picked: number | null) => void, seconds: number): void {
    if (this.#tree && !this.#tree.fits(shown.lore.technologies)) {
      this.#tree.dispose()
      this.#tree = null
    }
    if (!this.#tree) {
      this.#tree = new TreeScene(this.#canvas, shown, themeColour, onPick)
      this.#ears.abort()
      this.#renderer.debug.onShaderError = () => { throw new Error('The tree cannot be drawn') } // it would only be written in the console
      this.#portrait.through(null) // it would draw the ship again as its panel goes
      this.#hold(false)
      this.#aim(null)
    }
    this.#fit(this.#canvas.clientWidth, Math.max(this.#canvas.clientHeight, 1))
    this.#tree.show(this.#renderer, shown, seconds)
  }

  /** The ship is there again. */
  #fell(): void {
    this.#tree?.dispose()
    this.#tree = null
    this.#renderer.debug.onShaderError = null
    this.#listen()
  }

  /** Gives the image the size of the canvas, and tells how many of its pixels are one of the page. */
  #fit(width: number, height: number): number {
    const ratio = Math.min(devicePixelRatio, 2) // more costs a lot and does not show
    if (this.#canvas.width !== Math.floor(width * ratio) || this.#canvas.height !== Math.floor(height * ratio)) {
      this.#renderer.setPixelRatio(ratio)
      this.#renderer.setSize(width, height, false)
    }
    return ratio
  }

  /** The stars of the system shown, and of the one the ark is about to jump to, brought during the preparation. */
  #starsAs(system: string | null, next: string | null, ratio: number, seconds: number): void {
    if (system !== this.#system) {
      // Nothing to look at any more, or something else.
      this.#system = system
      this.#turning = null
      this.#forget()
    }
    if (system && !this.#brings(system)) void this.#bringStars(system)
    if (next && !this.#brings(next)) void this.#bringStars(next)
    for (const far of this.#stars) {
      const { stars } = far
      if (!stars) continue
      const shown = far.system === this.#fading.system && this.#fading.seen > 0
      far.come = !shown ? 0 : this.#fading.placed ? 1 : Math.min(1, far.come + seconds / FADES)
      const { ratio: pixels, seen } = stars.material.uniforms
      if (pixels) pixels.value = ratio
      if (seen) seen.value = Math.min(this.#fading.seen, far.come)
      stars.visible = shown
    }
  }

  /** Whether the stars of a system are there, or come. */
  #brings(system: string): boolean {
    for (const far of this.#stars) if (far.system === system) return true
    return false
  }

  /** Turns towards a planet or the Sun, with a part of the ship, out of the panels. Its name comes with it. The player turns the
   * camera again as soon as they move it. False when there is no place for it beside the panels. */
  look(target: Target, sky: SeenSky, panels: readonly Rect[]): boolean {
    const body = target === TO_THE_SUN ? THE_SUN : sky.planets.findIndex((seen) => seen.planet === target) + 1
    if (body === 0) return true // it is not there, whatever the panels
    const to = lookAt({ way: this.#towards(body).toArray(), radius: this.#radius(body) }, this.#scenery(panels), this.#azimuthShown)
    if (!to) return false
    this.#goTo(to)
    Object.assign(this.#named, { body, left: NaN })
    this.#onName(target)
    return true
  }

  /** Turns by itself, until the player moves the camera. */
  #goTo(to: Framing): void {
    const from = this.#shown()
    this.#turning = { from, to, now: { ...from }, made: this.#reducedMotion.matches ? 1 : 0 }
  }

  /** The direction of a planet or of the Sun from the ship, as it is shown. The same vector for ever. */
  #towards(body: number): Vector3 {
    const { shown, bow } = this.#drift
    const at = body * NUMBERS
    const [x, y, z] = body === THE_SUN ? SUN : [shown[at] as number, shown[at + 1] as number, shown[at + 2] as number]
    return this.#way.set(x * Math.cos(bow) + z * Math.sin(bow), y, z * Math.cos(bow) - x * Math.sin(bow))
  }

  #radius(body: number): number {
    return Math.max(body === THE_SUN ? 0 : (this.#drift.shown[body * NUMBERS + 6] as number), (SMALLEST * FIELD) / Math.max(this.#canvas.clientHeight, 1))
  }

  #scenery(panels: readonly Rect[]): Scenery {
    return { ...this.#window(), panels, ship: this.#ship, hull: this.#hull, deck: { width: this.#width, depth: this.#depth } }
  }

  #turn(seconds: number): void {
    const turning = this.#turning
    if (!turning) return
    turning.made = Math.min(1, turning.made + seconds / TURNS)
    glide(turning.now, turning.from, turning.to, turning.made)
    this.#framing = turning.made < 1 ? turning.now : turning.to
    this.#azimuthShown = this.#framing.azimuth
    if (turning.made >= 1) this.#turning = null
  }

  /** Puts the name of the planet, or of the Sun, under it, or takes it away once the planet is out of sight. */
  #name(name: HTMLElement | null, tick: number, width: number, height: number): void {
    const named = this.#named
    // Its direction is on the axes of the ship: the camera of the sky is at their centre.
    const way = this.#towards(named.body)
    this.#sky.camera.updateMatrixWorld()
    const { x, y, z } = way.applyMatrix4(this.#sky.camera.matrixWorldInverse)
    const pixels = height / 2 / HALF
    const [right, up] = [(x / -z) * pixels, (y / -z) * pixels]
    const away = z >= 0 || Math.abs(right) > width / 2 || Math.abs(up) > height / 2
    if (!this.#turning && (away || (tick !== named.tick && hides(this.#shown(), this.#scenery([]), right, up)))) return this.#forget()
    named.tick = tick
    if (!name) return
    name.hidden = away
    // Half its width stays in the window. Moved by whole pixels, and only when it does: nothing is written otherwise.
    const off = Math.atan(Math.hypot(right, up) / pixels)
    const under = (Math.tan(Math.min(off + this.#radius(named.body), 1.4)) - Math.tan(off)) * pixels + APART
    const half = name.offsetWidth / 2
    const left = Math.round(Math.min(width - half - APART, Math.max(half + APART, width / 2 + right)))
    const top = Math.round(height / 2 - up + under)
    if (left === named.left && top === named.top) return
    named.left = left
    named.top = top
    name.style.transform = `translate(${left}px, ${top}px) translateX(-50%)`
  }

  #forget(): void {
    if (this.#named.body === 0) return
    this.#named.body = 0
    this.#onName(null)
  }

  /** The player moves the camera: it no longer turns by itself, and the name goes. */
  #move(framing: Framing): void {
    this.#framing = framing
    this.#turning = null
    this.#forget()
  }

  #draw(): void {
    this.#renderer.clear()
    this.#renderer.render(this.#sky.scene, this.#sky.camera)
    this.#renderer.clearDepth()
    this.#renderer.render(this.#scene, this.#camera)
    this.#portrait.draw(this.#renderer, this.#chosen)
  }

  #listen(): void {
    const canvas = this.#canvas
    this.#ears = new AbortController()
    const { signal } = this.#ears
    canvas.addEventListener('wheel', (event) => {
      event.preventDefault()
      this.#move(zoom(this.#framing, Math.exp(Math.sign(event.deltaY) * 0.1), this.#shown().distance))
      if (this.#plan) this.#aim(this.#pointer(event))
    }, { passive: false, signal })
    /** What the button held does. Without floor held, the view slides. */
    let held: { as: 'move'; floor: { x: number; z: number } | null } | { as: 'turn' } | { as: 'draw' } | null = null
    let pressed: { x: number; y: number } | null = null // null once it is a drag
    canvas.addEventListener('contextmenu', (event) => event.preventDefault(), { signal }) // the right button turns
    canvas.addEventListener('pointerdown', (event) => {
      if (!event.isPrimary) return
      canvas.setPointerCapture(event.pointerId)
      pressed = null
      held = null
      if (event.button === 0 && this.#draws()) {
        this.#from = cellAt(this.#shownDeck, this.#shown(), this.#aspect(), this.#pointer(event))
        this.#aim(this.#pointer(event))
        held = { as: 'draw' }
      } else if (event.button === 0 || (event.button === 1 && this.#plan)) {
        pressed = { x: event.clientX, y: event.clientY }
        held = { as: 'move', floor: hold(this.#shown(), this.#aspect(), this.#pointer(event), this.#width, this.#depth) }
      } else if (event.button === 2) held = { as: 'turn' }
    }, { signal })
    canvas.addEventListener('pointerup', (event) => {
      if (!event.isPrimary) return
      if (pressed && !this.#plan) this.#choose(event.clientX, event.clientY)
      if (this.#from && this.#aimed) this.#onStroke(...this.#aimed)
      this.#from = pressed = held = null
      if (this.#plan) this.#aim(this.#pointer(event))
    }, { signal })
    canvas.addEventListener('pointercancel', () => {
      pressed = held = null
      this.#aim(null)
    }, { signal })
    canvas.addEventListener('pointerleave', () => { if (!this.#from) this.#aim(null) }, { signal })
    canvas.addEventListener('mousedown', (event) => { if (event.button === 1) event.preventDefault() }, { signal }) // some browsers scroll with it
    canvas.addEventListener('pointermove', (event) => {
      if (!event.isPrimary) return
      if (pressed && Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) > STILL) pressed = null
      if (held?.as === 'turn') {
        // Half a turn for the height of the screen. The picture follows the hand at once.
        const around = (-event.movementX / canvas.clientHeight) * Math.PI
        this.#move(orbit(this.#framing, around, (event.movementY / canvas.clientHeight) * Math.PI))
        this.#azimuthShown += around
      } else if (held?.as === 'move') {
        const { x, z } = held.floor
          ? drag(this.#shown(), this.#aspect(), held.floor, this.#pointer(event), this.#width, this.#depth)
          : slide(this.#shown(), event.movementX / canvas.clientHeight, -event.movementY / canvas.clientHeight, this.#width, this.#depth)
        this.#move({ ...this.#framing, x, z })
      }
      if (this.#plan) this.#aim(this.#pointer(event))
    }, { signal })
    const space = (event: KeyboardEvent) => {
      if (event.key !== ' ') return
      if (this.#plan) event.preventDefault() // neither the page nor the button that has the focus takes it
      this.#hold(event.type === 'keydown' && this.#plan !== null)
    }
    addEventListener('keydown', space, { signal })
    addEventListener('keyup', space, { signal })
    addEventListener('blur', () => this.#hold(false), { signal }) // it is let go of elsewhere
    addEventListener('keydown', (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey || event.repeat) return
      // The letter, not the place of the key: A and E on every keyboard.
      const letter = event.key.toLowerCase()
      if (letter === 'a') this.quarter(-1)
      if (letter === 'e') this.quarter(1)
      if (letter === 'r') this.back()
    }, { signal })
  }

  /** Notes whether Space is held. */
  #hold(space: boolean): void {
    if (space === this.#space) return
    this.#space = space
    if (space && !this.#from) this.#aim(null)
    this.#canvas.classList.toggle('draws', this.#draws())
  }

  /** The framing as it is on the screen, also during a quarter turn, or when the ship keeps the camera away. */
  #shown(): Framing {
    return { ...this.#framing, azimuth: this.#azimuthShown, distance: clearOf(this.#ship, this.#framing, this.#azimuthShown) }
  }

  #pointer({ clientX, clientY }: Pick<MouseEvent, 'clientX' | 'clientY'>): Pointer {
    const { left, top, width, height } = this.#canvas.getBoundingClientRect()
    return { right: ((clientX - left) / width) * 2 - 1, up: 1 - ((clientY - top) / height) * 2 }
  }

  #choose(clientX: number, clientY: number): void {
    if (this.#framing.tilt < 0) return // the hull hides everyone
    const { left, top, width, height } = this.#canvas.getBoundingClientRect()
    const bodies = this.#crew.bodies(this.#camera, width, height)
    const who = (among: readonly Body[], reach: number) => nearest(among, clientX - left, clientY - top, reach)
    const { right, up } = this.#pointer({ clientX, clientY })
    const ray = new Raycaster()
    ray.setFromCamera(new Vector2(right, up), this.#camera)
    const met = this.#things.under(ray, this.#deck.boxes)
    if (!met) return this.#onChoose(who(bodies, REACH))
    // Who is right under the pointer and in front of the thing comes first, but not who is only beside.
    const away = -met.at.applyMatrix4(this.#camera.matrixWorldInverse).z
    this.#onChoose(who(bodies.filter((body) => body.away < away), 0) ?? met.thing)
  }

  /** Gives back what the graphics card holds. */
  dispose(): void {
    this.#gone.abort()
    this.#ears.abort()
    this.#tree?.dispose()
    this.#planned.show(this.#shownDeck, null)
    this.#portrait.dispose()
    for (const scene of [this.#scene, this.#sky.scene, this.#portrait.scene])
      scene.traverse((object) => {
        if (!(object instanceof Mesh || object instanceof Points || object instanceof LineSegments)) return
        object.geometry.dispose()
        object.material.dispose()
        if (object instanceof InstancedMesh) object.dispose()
      })
    this.#planets.dispose()
    this.#clothed?.dispose()
    this.#reflections.dispose()
    this.#renderer.dispose()
  }
}
