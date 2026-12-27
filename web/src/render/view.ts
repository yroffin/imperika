import { AmbientLight, BufferGeometry, DirectionalLight, Float32BufferAttribute, InstancedMesh, LineSegments, Mesh, OrthographicCamera, Points, PointsMaterial, Scene, WebGLRenderer } from 'three'
import type { Deck, SeenPerson, SeenVigil } from '../api/contract'
import { aim } from './camera'
import { BODY_RADIUS, CrewMesh } from './crew-mesh'
import { cellLines, deckMesh } from './deck-mesh'
import { drag, type Framing, frameDeck, turn, zoom } from './framing'
import { themeColour } from './palette'
import { nearest } from './pick'
import { VigilMesh } from './vigil-mesh'

/** Pixels the pointer may move and still be a click. */
const STILL = 5
/** Pixels around a body that still choose it: they are small on the screen. */
const REACH = 12

/** Stars fixed on the screen: space is too far to move with the ship. */
function sky(): { scene: Scene; camera: OrthographicCamera } {
  const positions = Array.from({ length: 500 }, () => [Math.random() * 2 - 1, Math.random() * 2 - 1, 0]).flat()
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3))
  const scene = new Scene()
  scene.background = themeColour('space')
  scene.add(new Points(geometry, new PointsMaterial({ color: themeColour('star'), size: 1.5, sizeAttenuation: false, transparent: true, opacity: 0.7 })))
  return { scene, camera: new OrthographicCamera(-1, 1, 1, -1, -1, 1) }
}

/** The 3D view: shows the world, never changes it. Throws when the browser has no WebGL. */
export class View {
  readonly #canvas: HTMLCanvasElement
  readonly #renderer: WebGLRenderer
  readonly #scene = new Scene()
  readonly #camera = new OrthographicCamera()
  readonly #sky = sky()
  readonly #vigil: VigilMesh
  readonly #crew = new CrewMesh()
  readonly #onChoose: (key: string | null) => void
  readonly #reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
  #framing: Framing
  /** Quarter turns shown, on their way to those of the framing. */
  #turnsShown = 0
  readonly #gone = new AbortController()

  constructor(canvas: HTMLCanvasElement, deck: Deck, onChoose: (key: string | null) => void) {
    this.#canvas = canvas
    this.#onChoose = onChoose
    this.#renderer = new WebGLRenderer({ canvas, antialias: true })
    this.#renderer.autoClear = false
    this.#framing = frameDeck(deck.width, deck.depth, canvas.clientWidth / Math.max(canvas.clientHeight, 1))

    const sun = new DirectionalLight(themeColour('sunlight'), 2.2)
    sun.position.set(3, 8, 5)
    this.#vigil = new VigilMesh(deck)
    this.#scene.add(deckMesh(deck), ...cellLines(deck), this.#vigil.mesh, this.#crew.mark, this.#crew.humans, this.#crew.robots, sun, new AmbientLight(themeColour('ambient'), 1.6))
    this.#listen()
  }

  /** Draws one image, with the real seconds since the last one. */
  show(vigil: SeenVigil, crew: readonly SeenPerson[], chosen: string | null, seconds: number): void {
    const width = this.#canvas.clientWidth
    const height = Math.max(this.#canvas.clientHeight, 1)
    const ratio = Math.min(devicePixelRatio, 2) // more costs a lot and does not show
    if (this.#canvas.width !== Math.floor(width * ratio) || this.#canvas.height !== Math.floor(height * ratio)) {
      this.#renderer.setPixelRatio(ratio)
      this.#renderer.setSize(width, height, false)
    }
    const left = this.#framing.turns - this.#turnsShown
    this.#turnsShown = this.#reducedMotion.matches || Math.abs(left) < 0.001 ? this.#framing.turns : this.#turnsShown + left * Math.min(1, seconds * 10)
    aim(this.#camera, this.#framing, width / height, this.#turnsShown)

    this.#vigil.show(vigil, seconds)
    this.#crew.show(crew, chosen, !this.#reducedMotion.matches, seconds)
    this.#renderer.clear()
    this.#renderer.render(this.#sky.scene, this.#sky.camera)
    this.#renderer.clearDepth()
    this.#renderer.render(this.#scene, this.#camera)
  }

  #listen(): void {
    const canvas = this.#canvas
    const { signal } = this.#gone
    canvas.addEventListener('wheel', (event) => {
      event.preventDefault()
      this.#framing = zoom(this.#framing, Math.exp(Math.sign(event.deltaY) * 0.1))
    }, { passive: false, signal })
    let pressed: { x: number; y: number } | null = null // null once it is a drag
    canvas.addEventListener('pointerdown', (event) => {
      canvas.setPointerCapture(event.pointerId)
      pressed = event.isPrimary && event.button === 0 ? { x: event.clientX, y: event.clientY } : null
    }, { signal })
    canvas.addEventListener('pointerup', (event) => {
      if (event.isPrimary && pressed) this.#choose(event.clientX, event.clientY)
      pressed = null
    }, { signal })
    canvas.addEventListener('pointermove', (event) => {
      if (!event.isPrimary || !canvas.hasPointerCapture(event.pointerId)) return
      if (pressed && Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) > STILL) pressed = null
      this.#framing = drag(this.#framing, event.movementX / canvas.clientHeight, event.movementY / canvas.clientHeight)
    }, { signal })
    addEventListener('keydown', (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey || event.repeat) return
      // The letter, not the place of the key: A and E on every keyboard.
      const letter = event.key.toLowerCase()
      if (letter === 'a') this.#framing = turn(this.#framing, -1)
      if (letter === 'e') this.#framing = turn(this.#framing, 1)
    }, { signal })
  }

  #choose(clientX: number, clientY: number): void {
    const { left, top, width, height } = this.#canvas.getBoundingClientRect()
    const reach = Math.max(REACH, (BODY_RADIUS / this.#framing.height) * height)
    this.#onChoose(nearest(this.#crew.bodies(this.#camera, width, height), clientX - left, clientY - top, reach))
  }

  /** Gives back what the graphics card holds. */
  dispose(): void {
    this.#gone.abort()
    for (const scene of [this.#scene, this.#sky.scene])
      scene.traverse((object) => {
        if (!(object instanceof Mesh || object instanceof Points || object instanceof LineSegments)) return
        object.geometry.dispose()
        object.material.dispose()
        if (object instanceof InstancedMesh) object.dispose()
      })
    this.#renderer.dispose()
  }
}
