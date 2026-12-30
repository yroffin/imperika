import { BufferGeometry, Color, DynamicDrawUsage, Float32BufferAttribute, InstancedBufferAttribute, InstancedMesh, type Matrix4, type MeshStandardMaterial, type Texture, Vector3 } from 'three'
import { type KnownMaterial, MOST_CUBES, MOST_THINGS, THING_WIDE } from '../api/contract'
import { CELL } from './deck-mesh'
import { type Finish, shining } from './shine'

/** A cube of 50 cm, in tiles, a little less than its cell: those of two lanes do not touch. */
export const CUBE = 0.88 * CELL
/** How much of half a side its edges lose. */
const CUT = 0.14
/** Its edges are darker, so that a cube is told from the one below. */
const EDGE = 0.55
/** The most cubes shown on a capsule: three on each of its places. */
export const MOST_LADEN = 24
/** How some take the light (ADR 0017), and how the others do: the file of the technologies may have more of them (ADR 0036). */
const PLAIN: Finish = [0.5, 0.15, 0]
const FINISHES: Readonly<Record<string, Finish>> = {
  iron_ore: [0.8, 0.15, 0], coal: [0.42, 0.1, 0], steel: [0.35, 0.45, 0], copper_ore: [0.7, 0.25, 0], ice: [0.12, 0.05, 0], lithium: [0.5, 0.35, 0],
  plastic: [0.45, 0, 0], battery: [0.4, 0.1, 0], motor: [0.38, 0.4, 0], drill: [0.55, 0.05, 0],
}
/** Of one that the server has not told yet. */
const UNKNOWN = new Color()

/** All the cubes in sight, in one draw call: first those of the printers and of the capsules on their cradle, which stay as they are
 * from one news to the next, then those in the air and on robots, put again at each image. */
export class CubesMesh {
  readonly mesh: InstancedMesh<BufferGeometry, MeshStandardMaterial>
  readonly #colours = new Map<string, Color>()
  #known: readonly KnownMaterial[] | null = null
  /** How many stay where they are. */
  #held = 0
  /** The first one that the graphics card does not know yet. */
  #from = 0

  /** Around is what they reflect, and robots how many may carry one. */
  constructor(around: Texture, robots: number) {
    this.mesh = cubes(shining(around), MOST_THINGS * Math.max((THING_WIDE + 1) * MOST_CUBES, MOST_LADEN) + robots)
    this.mesh.count = 0
  }

  /** Takes the materials as the server tells them. True when they changed: the cubes that stay are to be put again. The same list costs nothing. */
  know(materials: readonly KnownMaterial[] | null): boolean {
    if (materials === this.#known) return false
    this.#known = materials
    this.#colours.clear()
    for (const { id, color } of materials ?? []) this.#colours.set(id, new Color(color))
    return true
  }

  /** Puts one more, and tells its place among them all. */
  put(at: Matrix4, of: string): void {
    this.mesh.setMatrixAt(this.mesh.count, at)
    this.dress(this.mesh, this.mesh.count++, of)
  }

  /** Gives a cube the look of what it is made of. */
  dress(mesh: InstancedMesh, index: number, of: string): void {
    mesh.setColorAt(index, this.#colours.get(of) ?? UNKNOWN)
    const [rough, metal, glow] = FINISHES[of] ?? PLAIN
    ;(mesh.geometry.getAttribute('finish') as InstancedBufferAttribute).setXYZ(index, rough, metal, glow)
  }

  /** How many were put since the image began. */
  get moving(): number {
    return this.mesh.count - this.#held
  }

  /** Which of those that move is one of them all, under 0 for one that does not. */
  among(index: number): number {
    return index - this.#held
  }

  /** Those that stay are put again: forgets them. */
  restart(): void {
    this.mesh.count = this.#held = this.#from = 0
  }

  /** Those put since stay where they are. */
  hold(): void {
    this.#held = this.mesh.count
  }

  /** An image begins: those that move are put again. */
  begin(): void {
    this.mesh.count = this.#held
  }

  /** All are put. Only what changed is given to the graphics card. */
  end(): void {
    const { mesh } = this
    mesh.visible = mesh.count > 0
    if (mesh.count > this.#from) {
      for (const attribute of [mesh.instanceMatrix, mesh.instanceColor, mesh.geometry.getAttribute('finish')] as InstancedBufferAttribute[]) {
        attribute.clearUpdateRanges()
        attribute.addUpdateRange(this.#from * attribute.itemSize, (mesh.count - this.#from) * attribute.itemSize)
        attribute.needsUpdate = true
      }
    }
    this.#from = this.#held
  }

  /** One alone, for the portrait. */
  alone(): InstancedMesh {
    return cubes(this.mesh.material, 1, this.mesh.geometry)
  }
}

/** Room for some cubes. The points are shared, but how each takes the light is its own. */
function cubes(material: MeshStandardMaterial, most: number, shape: BufferGeometry = cube()): InstancedMesh<BufferGeometry, MeshStandardMaterial> {
  const geometry = new BufferGeometry().setIndex(shape.index)
  for (const name of ['position', 'normal', 'color']) geometry.setAttribute(name, shape.getAttribute(name))
  geometry.setAttribute('finish', new InstancedBufferAttribute(new Float32Array(3 * most), 3).setUsage(DynamicDrawUsage))
  const mesh = new InstancedMesh(geometry, material, most)
  mesh.instanceMatrix.setUsage(DynamicDrawUsage)
  mesh.instanceColor = new InstancedBufferAttribute(new Float32Array(3 * most), 3).setUsage(DynamicDrawUsage)
  mesh.frustumCulled = false // they move: the sphere around them would be out of date
  return mesh
}

/** A cube around its middle, its edges and its corners cut. */
export function cube(): BufferGeometry {
  const [positions, colours, corners]: [number[], number[], number[]] = [[], [], []]
  const [far, near] = [CUBE / 2, (CUBE / 2) * (1 - CUT)]
  const flat = (points: Vector3[], shade: number) => {
    const [one, two, three] = points as [Vector3, Vector3, Vector3]
    // Seen from outside: the middle of the cube is behind each of its sides.
    const outwards = two.clone().sub(one).cross(three.clone().sub(one)).dot(one) > 0
    const first = positions.length / 3
    for (const { x, y, z } of points) {
      positions.push(x, y, z)
      colours.push(shade, shade, shade)
    }
    for (let i = 2; i < points.length; i++) corners.push(first, ...(outwards ? [first + i - 1, first + i] : [first + i, first + i - 1]))
  }
  const ends = [-1, 1]
  /** A point by its sides along an axis and the two after it. */
  const point = (axis: number, along: number, next: number, last: number) => new Vector3().setComponent(axis, along).setComponent((axis + 1) % 3, next).setComponent((axis + 2) % 3, last)
  for (const axis of [0, 1, 2])
    for (const one of ends) {
      flat([[-near, -near], [near, -near], [near, near], [-near, near]].map(([next = 0, last = 0]) => point(axis, one * far, next, last)), 1)
      for (const other of ends) flat([[-near, near, far], [near, near, far], [near, far, near], [-near, far, near]].map(([along = 0, next = 0, last = 0]) => point(axis, along, one * next, other * last)), EDGE)
    }
  for (const x of ends) for (const y of ends) for (const z of ends) flat([[far, near, near], [near, far, near], [near, near, far]].map(([a = 0, b = 0, c = 0]) => new Vector3(x * a, y * b, z * c)), EDGE)
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3)).setAttribute('color', new Float32BufferAttribute(colours, 3)).setIndex(corners)
  geometry.computeVertexNormals()
  return geometry
}
