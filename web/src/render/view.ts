import { AmbientLight, BufferGeometry, DirectionalLight, Float32BufferAttribute, LineSegments, Mesh, OrthographicCamera, Points, PointsMaterial, Scene, WebGLRenderer } from 'three'
import type { Deck, SeenVigil } from '../api/contract'
import { aim } from './camera'
import { cellLines, deckMesh } from './deck-mesh'
import { drag, type Framing, frameDeck, turn, zoom } from './framing'
import { themeColour } from './palette'
import { VigilMesh } from './vigil-mesh'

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
  readonly #reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
  #framing: Framing
  /** Quarter turns shown, on their way to those of the framing. */
  #turnsShown = 0
  readonly #gone = new AbortController()

  constructor(canvas: HTMLCanvasElement, deck: Deck) {
    this.#canvas = canvas
    this.#renderer = new WebGLRenderer({ canvas, antialias: true })
    this.#renderer.autoClear = false
    this.#framing = frameDeck(deck.width, deck.depth, canvas.clientWidth / Math.max(canvas.clientHeight, 1))

    const sun = new DirectionalLight(themeColour('sunlight'), 2.2)
    sun.position.set(3, 8, 5)
    this.#vigil = new VigilMesh(deck)
    this.#scene.add(deckMesh(deck), ...cellLines(deck), this.#vigil.mesh, sun, new AmbientLight(themeColour('ambient'), 1.6))
    this.#listen()
  }

  /** Draws one image, with the real seconds since the last one. */
  show(vigil: SeenVigil, seconds: number): void {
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
    canvas.addEventListener('pointerdown', (event) => canvas.setPointerCapture(event.pointerId), { signal })
    canvas.addEventListener('pointermove', (event) => {
      if (!event.isPrimary || !canvas.hasPointerCapture(event.pointerId)) return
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

  /** Gives back what the graphics card holds. */
  dispose(): void {
    this.#gone.abort()
    for (const scene of [this.#scene, this.#sky.scene])
      scene.traverse((object) => {
        if (!(object instanceof Mesh || object instanceof Points || object instanceof LineSegments)) return
        object.geometry.dispose()
        object.material.dispose()
      })
    this.#renderer.dispose()
  }
}
