import { BufferGeometry, type Color, DoubleSide, Float32BufferAttribute, Mesh, MeshBasicMaterial, NoBlending, ShapeUtils, Vector2 } from 'three'
import type { Mark } from '../api/contract'
import { sameMarks } from '../api/tools'
import { CELL } from './deck-mesh'
import { themeColour } from './palette'

/** As high as the lines of the floor, which are drawn after and stay in sight. Neither writes its depth: they never flicker together. */
const LIFT = 0.01
/** The dark edge of a shape, in tiles, inside the cells of the mark: 4 cm. */
const EDGE = 0.02
/** A line is 12 cm wide, its edges aside. */
const BAND = 0.06
/** Sides of a circle: it is within 1 cm of a round one. */
const ROUND = 40

type Point = readonly [along: number, across: number]

/** The marks on the floor: flat shapes in one draw call, the last one on top (ADR 0029). Made again only when they change. */
export class MarksMesh {
  readonly mesh: Mesh<BufferGeometry, MeshBasicMaterial>
  #marks: readonly Mark[] = []

  constructor() {
    // Among what lets see through only to be drawn after the floor: nothing is blended, which costs. Without forceSinglePass,
    // Three.js would draw it twice, one face after the other, and the last one painted would not be on top.
    this.mesh = new Mesh(new BufferGeometry(), new MeshBasicMaterial({ vertexColors: true, side: DoubleSide, forceSinglePass: true, transparent: true, blending: NoBlending, depthWrite: false, polygonOffset: true, polygonOffsetFactor: -1, polygonOffsetUnits: -1 }))
    this.mesh.renderOrder = -1 // before the lines of the floor, and all else that lets see through
    this.mesh.visible = false
  }

  /** The same marks cost nothing, whatever the image. */
  show(marks: readonly Mark[]): void {
    if (marks === this.#marks) return
    const same = sameMarks(marks, this.#marks)
    this.#marks = marks
    if (same) return
    const paint = new Painter()
    for (const mark of marks) draw(paint, mark)
    this.mesh.geometry.dispose()
    this.mesh.geometry = paint.geometry()
    this.mesh.visible = marks.length > 0
  }

  dispose(): void {
    this.mesh.geometry.dispose()
    this.mesh.material.dispose()
  }
}

/** Gathers triangles, in tiles, in the order they are to be seen. */
class Painter {
  readonly #positions: number[] = []
  readonly #colours: number[] = []
  /** The points of each triangle: they share them. */
  readonly #corners: number[] = []
  readonly #known = new Map<string, Color>()

  /** A flat shape without hole, given by its outline. */
  shape(outline: readonly Point[], name: string): void {
    const points = outline.map(([x, z]) => new Vector2(x, z))
    const first = this.#positions.length / 3
    for (const point of outline) this.#put(point, name)
    for (const corners of ShapeUtils.triangulateShape(points, [])) for (const i of corners) this.#corners.push(first + i)
  }

  /** A shape on its edge, a larger one: fewer triangles than a frame around it. */
  edged(outline: readonly Point[], edge: readonly Point[], name: string): void {
    this.shape(edge, 'paint-edge')
    this.shape(outline, name)
  }

  ring([x, z]: Point, inner: number, outer: number, name: string): void {
    const first = this.#positions.length / 3
    for (let i = 0; i < ROUND; i++) {
      const [ahead, aside] = [Math.cos((i / ROUND) * 2 * Math.PI), Math.sin((i / ROUND) * 2 * Math.PI)]
      for (const radius of [inner, outer]) this.#put([x + ahead * radius, z + aside * radius], name)
      const [here, next] = [first + 2 * i, first + 2 * ((i + 1) % ROUND)]
      this.#corners.push(here, here + 1, next + 1, here, next + 1, next)
    }
  }

  #put([x, z]: Point, name: string): void {
    const colour = this.#known.get(name) ?? themeColour(name)
    this.#known.set(name, colour)
    this.#positions.push(x, LIFT, z)
    this.#colours.push(colour.r, colour.g, colour.b)
  }

  geometry(): BufferGeometry {
    return new BufferGeometry().setAttribute('position', new Float32BufferAttribute(this.#positions, 3)).setAttribute('color', new Float32BufferAttribute(this.#colours, 3)).setIndex(this.#corners)
  }
}

const block = (x0: number, z0: number, x1: number, z1: number): readonly Point[] => [[x0, z0], [x1, z0], [x1, z1], [x0, z1]]

/** An arrow along x, around its centre. One turned is the same, turned. */
const ARROW: readonly Point[] = [[-0.42, -0.07], [0.02, -0.07], [0.02, -0.19], [0.42, 0], [0.02, 0.19], [0.02, 0.07], [-0.42, 0.07]]
const QUARTERS = { '': 0, bow: 0, starboard: 1, stern: 2, port: 3 } as const

function draw(paint: Painter, { kind, from, to, way }: Mark): void {
  const [x0, z0, x1, z1] = [from.x * CELL, from.z * CELL, (to.x + 1) * CELL, (to.z + 1) * CELL]
  const middle: Point = [(x0 + x1) / 2, (z0 + z1) / 2]
  const moved = (outline: readonly Point[]) => outline.map(([x, z]): Point => [middle[0] + x, middle[1] + z])
  /** A shape around the middle, its edge outside. */
  const put = (outline: readonly Point[], name: string) => paint.edged(moved(outline), moved(inset(outline, -EDGE)), name)
  /** A shape with its edge inside. */
  const within = (outline: readonly Point[], name: string) => paint.edged(inset(outline, EDGE), outline, name)
  switch (kind) {
    case 'arrow': {
      const turn = ([x, z]: Point): Point => ([[x, z], [-z, x], [-x, -z], [z, -x]] as const)[QUARTERS[way]]
      return put(ARROW.map(turn), 'paint-white')
    }
    case 'line': {
      const half = BAND / 2 + EDGE
      return within(from.z === to.z ? block(x0, middle[1] - half, x1, middle[1] + half) : block(middle[0] - half, z0, middle[0] + half, z1), 'paint-yellow')
    }
    case 'walkway': {
      const alongX = to.x - from.x >= to.z - from.z
      const long = (alongX ? to.x - from.x : to.z - from.z) + 1
      for (let cell = 0; cell < long; cell += 2)
        within(alongX ? block(x0 + cell * CELL, z0, x0 + (cell + 1) * CELL, z1) : block(x0, z0 + cell * CELL, x1, z0 + (cell + 1) * CELL), 'paint-white')
      return
    }
    case 'landing': {
      const [out, arm, thick] = [1.5, 0.45, 0.06]
      paint.ring(middle, 1.02 - EDGE, 1.14 + EDGE, 'paint-edge')
      paint.ring(middle, 1.02, 1.14, 'paint-yellow')
      const cross: readonly Point[] = [[-arm, -thick], [-thick, -thick], [-thick, -arm], [thick, -arm], [thick, -thick], [arm, -thick], [arm, thick], [thick, thick], [thick, arm], [-thick, arm], [-thick, thick], [-arm, thick]]
      put(cross, 'paint-yellow')
      for (const [sideX, sideZ] of [[-1, -1], [1, -1], [1, 1], [-1, 1]] as const) {
        const corner = ([[0, 0], [0.5, 0], [0.5, 0.12], [0.12, 0.12], [0.12, 0.5], [0, 0.5]] as const).map(([x, z]): Point => [sideX * (out - EDGE - x), sideZ * (out - EDGE - z)])
        put(corner, 'paint-yellow')
      }
    }
  }
}

/** An outline brought inwards by some tiles, or outwards when negative: each side stays straight and moves by that much. */
export function inset(outline: readonly Point[], by: number): readonly Point[] {
  const count = outline.length
  const at = (i: number) => outline[(i + count) % count] as Point
  const area = outline.reduce((sum, [x, z], i) => sum + x * at(i + 1)[1] - at(i + 1)[0] * z, 0)
  const inwards = by * Math.sign(area)
  return outline.map(([x, z], i): Point => {
    const [before, after] = [at(i - 1), at(i + 1)]
    const [ax, az, bx, bz] = [x - before[0], z - before[1], after[0] - x, after[1] - z]
    const [a, b] = [Math.hypot(ax, az), Math.hypot(bx, bz)]
    // The point as far from the two sides that meet there.
    const [nx, nz] = [-az / a - bz / b, ax / a + bx / b]
    const share = (2 * inwards) / (nx * nx + nz * nz)
    return [x + nx * share, z + nz * share]
  })
}
