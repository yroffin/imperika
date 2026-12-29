import { AmbientLight, BufferGeometry, Color, DirectionalLight, InstancedBufferAttribute, InstancedMesh, type Material, Matrix4, PerspectiveCamera, Scene, type WebGLRenderer } from 'three'
import type { CrewMesh, Shown } from './crew-mesh'
import { CUBE, type CubesMesh } from './cubes-mesh'
import { themeColour } from './palette'
import { ROBOT } from './robot'

/** How the one looked at is turned, in radians: around, 0 when they face us, and over, from the floor up. */
export interface Turn {
  readonly around: number
  readonly over: number
}

/** Three quarters from the front, a little from above. */
export const OPENING: Turn = { around: 0.6, over: 0.15 }
export const HIGHEST = Math.PI / 3
/** What dragging across the whole frame turns, and what an arrow does. */
const DRAGGED = 1.5 * Math.PI
const ARROW = Math.PI / 12

/** Turns by shares of the frame: without limit to the sides, bounded up and down. */
export function turn({ around, over }: Turn, right: number, down: number): Turn {
  return { around: around + right * DRAGGED, over: Math.min(HIGHEST, Math.max(0, over + down * DRAGGED)) }
}

/** Angle seen from top to bottom, in degrees, and how much of the frame a body takes. */
const FIELD = 24
const FILLED = 0.86

/** How far the camera is to see a whole body in a frame of this shape, turned in any way. */
export function distanceFor(height: number, aspect: number): number {
  const half = Math.tan((FIELD * Math.PI) / 360) * FILLED
  // The width of a cell, and its depth, which comes closer to us.
  return Math.max(height / 2 / half, WIDE / 2 / (half * aspect)) + WIDE / 2
}
const WIDE = 0.25

/** Someone alone, in a part of the canvas seen through a window of the page (ADR 0019). */
export class Portrait {
  readonly scene = new Scene()
  readonly #camera = new PerspectiveCamera(FIELD, 1, 0.1, 10)
  /** The same meshes as on the deck, for one: by the mesh there. */
  readonly #people = new Map<InstancedMesh, InstancedMesh>()
  readonly #robot: InstancedMesh
  /** The cube on the robot. */
  readonly #cube: InstancedMesh
  readonly #crew: CrewMesh
  readonly #cubes: CubesMesh
  readonly #canvas: HTMLCanvasElement
  readonly #matrix = new Matrix4()
  /** Draws again at once: the window moved, and what was drawn is no longer behind it. */
  readonly #redraw: () => void
  #turn = OPENING
  #chosen: string | null = null
  #frame: HTMLElement | null = null
  #left = 0
  #bottom = 0
  #width = 0
  #height = 0
  #gone = new AbortController()
  readonly #moved = new ResizeObserver(() => {
    this.#measure()
    this.#redraw()
  })

  constructor(canvas: HTMLCanvasElement, crew: CrewMesh, cubes: CubesMesh, redraw: () => void) {
    this.#canvas = canvas
    this.#crew = crew
    this.#cubes = cubes
    this.#redraw = redraw
    this.#robot = alone(crew.robots)
    this.#cube = cubes.alone()
    const sun = new DirectionalLight(themeColour('sunlight'), 2.2)
    sun.position.set(3, 6, 7)
    this.scene.background = themeColour('portrait')
    this.scene.add(this.#robot, this.#cube, sun, new AmbientLight(themeColour('ambient'), 1.6))
  }

  /** Shows the humans as the people who came. */
  wear(people: readonly InstancedMesh[]): void {
    for (const mesh of people) {
      const mine = alone(mesh)
      this.#people.set(mesh, mine)
      this.scene.add(mine)
    }
  }

  /** Takes the window to be seen through, null when there is none. */
  through(frame: HTMLElement | null): void {
    if (frame === this.#frame) return
    this.dispose()
    this.#frame = frame
    this.#turn = OPENING
    if (!frame) return
    this.#gone = new AbortController()
    this.#measure()
    // The window follows its panel, which grows with its texts and stands at the edge of the canvas.
    this.#moved.observe(this.#canvas)
    this.#moved.observe(frame)
    if (frame.parentElement) this.#moved.observe(frame.parentElement)
    this.#listen(frame)
  }

  /** Draws the one chosen, as they are on the deck: the same look, the same steps. */
  draw(renderer: WebGLRenderer, chosen: string | null): void {
    const shown = this.#crew.chosen
    if (!this.#frame || !shown || this.#width < 3 || this.#height < 3) return
    if (chosen !== this.#chosen) this.#turn = OPENING
    this.#chosen = chosen
    this.#wear(shown)
    const height = shown.tall
    const aspect = this.#width / this.#height
    const far = distanceFor(height, aspect)
    this.#camera.aspect = aspect
    this.#camera.updateProjectionMatrix()
    this.#camera.position.set(0, height / 2 + far * Math.sin(this.#turn.over), far * Math.cos(this.#turn.over))
    this.#camera.lookAt(0, height / 2, 0) // never from straight above

    renderer.setViewport(this.#left, this.#bottom, this.#width, this.#height)
    renderer.setScissor(this.#left, this.#bottom, this.#width, this.#height)
    renderer.setScissorTest(true)
    renderer.clear()
    renderer.render(this.scene, this.#camera)
    renderer.setScissorTest(false)
    renderer.setViewport(0, 0, this.#canvas.clientWidth, this.#canvas.clientHeight)
  }

  dispose(): void {
    this.#gone.abort()
    this.#moved.disconnect()
  }

  /** The body turns, not the camera: the light stays on the side of who looks. */
  #wear({ human, index, load }: Shown): void {
    const worn = human ? this.#crew.worn(index) : []
    this.#robot.visible = !human
    this.#cube.visible = load !== null
    for (const mesh of this.#people.values()) mesh.visible = false
    this.#matrix.makeRotationY(this.#turn.around)
    if (!human) this.#place(this.#robot)
    if (load) {
      this.#cubes.dress(this.#cube, 0, load)
      for (const attribute of [this.#cube.instanceColor, this.#cube.geometry.getAttribute('finish')]) if (attribute) attribute.needsUpdate = true
      this.#matrix.setPosition(0, ROBOT + CUBE / 2, 0)
      this.#place(this.#cube)
    }
    for (const { mesh, slot } of worn) {
      const mine = this.#people.get(mesh)
      if (!mine) continue
      mine.visible = true
      this.#own(mine, mesh, slot)
    }
  }

  #place(mesh: InstancedMesh): void {
    mesh.setMatrixAt(0, this.#matrix)
    mesh.instanceMatrix.needsUpdate = true
  }

  /** Gives a body what belongs to this human. */
  #own(mesh: InstancedMesh, all: InstancedMesh, index: number): void {
    this.#place(mesh)
    if (all.instanceColor && mesh.instanceColor) {
      mesh.instanceColor.copyAt(0, all.instanceColor, index)
      mesh.instanceColor.needsUpdate = true
    }
    for (const name of OWN) {
      const mine = mesh.geometry.getAttribute(name) as InstancedBufferAttribute | undefined
      if (!mine) continue
      mine.copyAt(0, all.geometry.getAttribute(name) as InstancedBufferAttribute, index)
      mine.needsUpdate = true
    }
  }

  #measure(): void {
    if (!this.#frame) return
    const canvas = this.#canvas.getBoundingClientRect()
    const { left, bottom, width, height } = this.#frame.getBoundingClientRect()
    // One pixel more on each side, under the panel: places on the page are not whole pixels, and the deck would show.
    this.#left = left - canvas.left - 1
    this.#bottom = canvas.bottom - bottom - 1
    this.#width = width + 2
    this.#height = height + 2
  }

  #listen(frame: HTMLElement): void {
    const { signal } = this.#gone
    let held: { id: number; x: number; y: number } | null = null
    frame.addEventListener('pointerdown', (event) => {
      if (!event.isPrimary) return
      frame.setPointerCapture(event.pointerId)
      held = { id: event.pointerId, x: event.clientX, y: event.clientY }
    }, { signal })
    frame.addEventListener('pointermove', (event) => {
      if (held?.id !== event.pointerId) return
      this.#turn = turn(this.#turn, (event.clientX - held.x) / this.#width, (event.clientY - held.y) / this.#height)
      held = { id: event.pointerId, x: event.clientX, y: event.clientY }
    }, { signal })
    const release = () => { held = null }
    frame.addEventListener('pointerup', release, { signal })
    frame.addEventListener('pointercancel', release, { signal })
    frame.addEventListener('keydown', (event) => {
      const way = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
      if (!way || event.ctrlKey || event.metaKey || event.altKey) return
      event.preventDefault()
      this.#turn = turn(this.#turn, (way * ARROW) / DRAGGED, 0)
    }, { signal })
  }
}

/** What each human has of their own, besides the colour of their suit. */
const OWN = ['skinTone', 'hairTone', 'stride'] as const

/** One body of the crew: the points, the faces and the material are those of all, already on the graphics card. */
function alone(all: InstancedMesh): InstancedMesh {
  const geometry = new BufferGeometry().setIndex(all.geometry.index)
  for (const [name, attribute] of Object.entries(all.geometry.attributes))
    geometry.setAttribute(name, attribute instanceof InstancedBufferAttribute ? new InstancedBufferAttribute(new Float32Array(attribute.itemSize), attribute.itemSize) : attribute)
  if ('near' in all.geometry.userData) geometry.setDrawRange(0, all.geometry.userData.near as number) // in full detail, however far they are on the deck
  const mesh = new InstancedMesh(geometry, all.material as Material, 1)
  if (all.instanceColor) mesh.setColorAt(0, new Color())
  mesh.frustumCulled = false
  return mesh
}
