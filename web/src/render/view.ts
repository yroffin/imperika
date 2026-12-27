import { AmbientLight, Box3, type BufferGeometry, DirectionalLight, Group, InstancedMesh, LineSegments, Mesh, PerspectiveCamera, Points, Scene, WebGLRenderer, type WebGLRenderTarget } from 'three'
import crewFile from './crew.glb?url'
import skyFile from './sky.bin?url'
import { CELLS_PER_TILE, type Deck, type Seen, type SeenPerson, type SeenSky } from '../api/contract'
import { insist } from '../retry'
import { aim } from './camera'
import { CrewMesh } from './crew-mesh'
import { cellLines, deckMesh } from './deck-mesh'
import { Drift } from './drift'
import { Dust, underWay } from './dust'
import { awayFrom, type Box, clearOf, drag, FIELD, type Framing, frameDeck, hold, orbit, type Pointer, slide, zoom } from './framing'
import { hullGeometry } from './hull'
import { themeColour } from './palette'
import { bringPeople, type Clothed } from './people'
import { nearest } from './pick'
import { Planets } from './planets'
import { Portrait } from './portrait'
import { reflections, shining } from './shine'
import { bringSky, type Stars } from './sky'
import { VigilMesh } from './vigil-mesh'

/** Pixels the pointer may move and still be a click. */
const STILL = 5
/** Pixels around a body that still choose it: they are small on the screen. */
const REACH = 12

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
 * shown yet, and when it is there. */
export class View {
  readonly #canvas: HTMLCanvasElement
  readonly #renderer: WebGLRenderer
  readonly #scene = new Scene()
  readonly #camera = new PerspectiveCamera()
  readonly #sky = space()
  #stars: Stars | null = null
  readonly #planets = new Planets(themeColour)
  readonly #drift = new Drift()
  readonly #vigil: VigilMesh
  readonly #dust: Dust
  readonly #crew: CrewMesh
  readonly #portrait: Portrait
  #clothed: Clothed | null = null
  /** Who was chosen in the last image. */
  #chosen: string | null = null
  readonly #reflections: WebGLRenderTarget
  readonly #onChoose: (key: string | null) => void
  readonly #onCrew: (there: boolean) => void
  readonly #reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
  /** The size of the deck, in tiles. */
  readonly #width: number
  readonly #depth: number
  /** What the camera stays out of. */
  readonly #ship: Box
  #framing: Framing
  /** The azimuth shown, on its way to the one of the framing after a quarter turn. */
  #azimuthShown: number
  readonly #gone = new AbortController()

  constructor(canvas: HTMLCanvasElement, deck: Deck, onChoose: (key: string | null) => void, onCrew: (there: boolean) => void) {
    this.#canvas = canvas
    this.#onChoose = onChoose
    this.#onCrew = onCrew
    this.#renderer = new WebGLRenderer({ canvas, antialias: true })
    this.#renderer.autoClear = false
    this.#reflections = reflections(this.#renderer, themeColour)
    this.#crew = new CrewMesh(this.#reflections.texture)
    this.#portrait = new Portrait(canvas, this.#crew, () => this.#draw())
    this.#width = deck.width / CELLS_PER_TILE
    this.#depth = deck.depth / CELLS_PER_TILE
    this.#framing = this.#opening()
    this.#azimuthShown = this.#framing.azimuth

    const sun = new DirectionalLight(themeColour('sunlight'), 2.2)
    sun.position.set(3, 8, 5)
    this.#vigil = new VigilMesh(this.#width, this.#depth)
    this.#dust = new Dust(this.#width, this.#depth)
    const hull = new Mesh(hullGeometry(deck, themeColour), shining(this.#reflections.texture))
    this.#scene.add(this.#dust.mesh, hull, deckMesh(deck), ...cellLines(deck), this.#vigil.mesh, this.#crew.mark, this.#crew.robots, sun, new AmbientLight(themeColour('ambient'), 1.6))
    this.#sky.around.add(this.#planets.mesh)
    this.#ship = around(hull.geometry)
    this.#listen()
    void this.#bring()
    void this.#bringStars()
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

  /** The stars come after the deck too. Nobody is told when they are late: nothing is missing to play. */
  async #bringStars(): Promise<void> {
    const { signal } = this.#gone
    const stars = await insist(() => bringSky(skyFile, themeColour, signal), console.error, signal)
    if (!stars) return
    if (signal.aborted) {
      stars.geometry.dispose()
      return stars.material.dispose()
    }
    this.#stars = stars
    this.#sky.around.add(stars)
  }

  #aspect(): number {
    return this.#canvas.clientWidth / Math.max(this.#canvas.clientHeight, 1)
  }

  #opening(): Framing {
    return frameDeck(this.#width, this.#depth, this.#aspect())
  }

  /** Draws one image, with the real seconds since the last one. The one chosen is also seen alone through the frame.
   * Without the link, the dust stops. */
  show(seen: Seen, sky: SeenSky, crew: readonly SeenPerson[], chosen: string | null, frame: HTMLElement | null, connected: boolean, seconds: number): void {
    this.#chosen = chosen
    this.#portrait.through(frame)
    const width = this.#canvas.clientWidth
    const height = Math.max(this.#canvas.clientHeight, 1)
    const ratio = Math.min(devicePixelRatio, 2) // more costs a lot and does not show
    if (this.#canvas.width !== Math.floor(width * ratio) || this.#canvas.height !== Math.floor(height * ratio)) {
      this.#renderer.setPixelRatio(ratio)
      this.#renderer.setSize(width, height, false)
    }
    const left = this.#framing.azimuth - this.#azimuthShown
    this.#azimuthShown = this.#reducedMotion.matches || Math.abs(left) < 0.001 ? this.#framing.azimuth : this.#azimuthShown + left * Math.min(1, seconds * 10)
    const distance = clearOf(this.#ship, this.#framing, this.#azimuthShown)
    aim(this.#camera, this.#framing, width / height, this.#azimuthShown, distance, MARGIN + awayFrom(this.#ship, this.#framing, this.#azimuthShown, distance))
    if (this.#stars?.material.uniforms.ratio) this.#stars.material.uniforms.ratio.value = ratio
    this.#sky.camera.quaternion.copy(this.#camera.quaternion)
    this.#sky.camera.fov = this.#camera.fov
    this.#sky.camera.aspect = this.#camera.aspect
    this.#sky.camera.updateProjectionMatrix()

    this.#drift.follow(seen.tick, sky, this.#reducedMotion.matches)
    this.#drift.advance(seconds)
    this.#sky.around.rotation.y = this.#drift.bow
    this.#planets.show(this.#drift, FIELD / height)
    this.#dust.seenFrom(this.#framing.tilt)
    if (underWay(seen.voyage, connected, this.#reducedMotion.matches)) this.#dust.advance(seconds)
    this.#vigil.show(seen.vigil, seconds)
    this.#crew.show(crew, chosen, !this.#reducedMotion.matches, seconds)
    if (this.#framing.tilt < 0) this.#crew.mark.visible = false // it is drawn over everything, the hull too
    this.#crew.detail(this.#camera, height)
    this.#draw()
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
    const { signal } = this.#gone
    canvas.addEventListener('wheel', (event) => {
      event.preventDefault()
      this.#framing = zoom(this.#framing, Math.exp(Math.sign(event.deltaY) * 0.1), this.#shown().distance)
    }, { passive: false, signal })
    /** What the button held does. Without floor held, the view slides. */
    let held: { as: 'move'; floor: { x: number; z: number } | null } | { as: 'turn' } | null = null
    let pressed: { x: number; y: number } | null = null // null once it is a drag
    canvas.addEventListener('contextmenu', (event) => event.preventDefault(), { signal }) // the right button turns
    canvas.addEventListener('pointerdown', (event) => {
      if (!event.isPrimary) return
      canvas.setPointerCapture(event.pointerId)
      pressed = null
      held = null
      if (event.button === 0) {
        pressed = { x: event.clientX, y: event.clientY }
        held = { as: 'move', floor: hold(this.#shown(), this.#aspect(), this.#pointer(event), this.#width, this.#depth) }
      } else if (event.button === 2) held = { as: 'turn' }
    }, { signal })
    canvas.addEventListener('pointerup', (event) => {
      if (!event.isPrimary) return
      if (pressed) this.#choose(event.clientX, event.clientY)
      pressed = held = null
    }, { signal })
    canvas.addEventListener('pointercancel', () => { pressed = held = null }, { signal })
    canvas.addEventListener('pointermove', (event) => {
      if (!event.isPrimary || !held) return
      if (pressed && Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) > STILL) pressed = null
      if (held.as === 'turn') {
        // Half a turn for the height of the screen. The picture follows the hand at once.
        const around = (-event.movementX / canvas.clientHeight) * Math.PI
        this.#framing = orbit(this.#framing, around, (event.movementY / canvas.clientHeight) * Math.PI)
        this.#azimuthShown += around
      } else {
        const { x, z } = held.floor
          ? drag(this.#shown(), this.#aspect(), held.floor, this.#pointer(event), this.#width, this.#depth)
          : slide(this.#shown(), event.movementX / canvas.clientHeight, -event.movementY / canvas.clientHeight, this.#width, this.#depth)
        this.#framing = { ...this.#framing, x, z }
      }
    }, { signal })
    addEventListener('keydown', (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey || event.repeat) return
      // The letter, not the place of the key: A and E on every keyboard.
      const letter = event.key.toLowerCase()
      if (letter === 'a') this.#framing = orbit(this.#framing, -Math.PI / 2, 0)
      if (letter === 'e') this.#framing = orbit(this.#framing, Math.PI / 2, 0)
      if (letter === 'r') {
        this.#framing = this.#opening()
        this.#azimuthShown = this.#framing.azimuth
      }
    }, { signal })
  }

  /** The framing as it is on the screen, also during a quarter turn, or when the ship keeps the camera away. */
  #shown(): Framing {
    return { ...this.#framing, azimuth: this.#azimuthShown, distance: clearOf(this.#ship, this.#framing, this.#azimuthShown) }
  }

  #pointer({ clientX, clientY }: MouseEvent): Pointer {
    const { left, top, width, height } = this.#canvas.getBoundingClientRect()
    return { right: ((clientX - left) / width) * 2 - 1, up: 1 - ((clientY - top) / height) * 2 }
  }

  #choose(clientX: number, clientY: number): void {
    if (this.#framing.tilt < 0) return // the hull hides everyone
    const { left, top, width, height } = this.#canvas.getBoundingClientRect()
    this.#onChoose(nearest(this.#crew.bodies(this.#camera, width, height), clientX - left, clientY - top, REACH))
  }

  /** Gives back what the graphics card holds. */
  dispose(): void {
    this.#gone.abort()
    this.#portrait.dispose()
    for (const scene of [this.#scene, this.#sky.scene, this.#portrait.scene])
      scene.traverse((object) => {
        if (!(object instanceof Mesh || object instanceof Points || object instanceof LineSegments)) return
        object.geometry.dispose()
        object.material.dispose()
        if (object instanceof InstancedMesh) object.dispose()
      })
    this.#clothed?.dispose()
    this.#reflections.dispose()
    this.#renderer.dispose()
  }
}
