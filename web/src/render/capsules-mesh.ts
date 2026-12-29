import { BoxGeometry, type BufferGeometry, CapsuleGeometry, CylinderGeometry, DynamicDrawUsage, InstancedMesh, Matrix4, type MeshStandardMaterial, Vector3 } from 'three'
import { type Cell, MOST_THINGS, type SeenCapsule, type Thing, THING_WIDE } from '../api/contract'
import { oneAt } from '../api/corners'
import { sameThings } from '../api/deck'
import { CUBE, type CubesMesh, MOST_LADEN } from './cubes-mesh'
import { BLOCK, CELL } from './deck-mesh'
import { Flight, flown, LEAVES, type Position } from './flight'
import type { Box } from './framing'
import { GLASS, LACQUER, LIGHT, merge, METAL, type Paint, part, RUBBER, SHELL } from './shine'

const HALF = THING_WIDE / 2
/** The top of the edge of a cradle, where the cubes stand, and the top of a capsule, in tiles. */
const EDGE = 0.18
const RACK = 0.2
const TOP = 0.76
/** As high as its cubes go, in tiles. */
export const STACK = RACK + (MOST_LADEN / 8) * CUBE

/** What the view knows of the way out. */
export interface Outside {
  /** The direction of the planet from the ship, as it is shown. */
  readonly planet: Vector3
  /** The box around the hull. */
  readonly ship: Box
}

/** The capsules and their cradles, in two draw calls: a cradle stays, its capsule goes (ADR 0034). */
export class CapsulesMesh {
  readonly cradles: InstancedMesh
  readonly pods: InstancedMesh
  readonly #cubes: CubesMesh
  /** Those shown, the one about to be placed last, what the server says of each, and how it flies: null for one that is not on the deck. */
  #things: readonly Thing[] = []
  #known: readonly (SeenCapsule | undefined)[] = []
  #flights: readonly (Flight | null)[] = []
  /** The flights of those on the deck, by their corner, kept while a plan is drawn. */
  readonly #flying = new Map<string, Flight>()
  #followed: readonly SeenCapsule[] = []
  #tick = -1
  /** Which one is each capsule in sight, and which has each cube in the air. */
  readonly #seen: number[] = []
  readonly #laden: number[] = []
  /** Whether capsules came or went since they were last put. */
  #stale = false
  readonly #position: Position = { x: 0, y: 0, z: 0, turn: 0, size: 1 }
  readonly #matrix = new Matrix4()
  readonly #other = new Matrix4()
  readonly #scale = new Vector3()

  constructor(material: MeshStandardMaterial, paint: Paint, cubes: CubesMesh) {
    this.#cubes = cubes
    const made = (geometry: BufferGeometry) => {
      const mesh = new InstancedMesh(geometry, material, MOST_THINGS + 1)
      mesh.instanceMatrix.setUsage(DynamicDrawUsage)
      mesh.count = 0
      mesh.visible = false
      return mesh
    }
    this.cradles = made(cradle(paint))
    this.pods = made(pod(paint))
    this.pods.frustumCulled = false // they move: the sphere around them would be out of date
  }

  /** Shows these ones, whether each is on the deck too, and what the server says of them. */
  show(things: readonly Thing[], aboard: (thing: Thing) => boolean, capsules: readonly SeenCapsule[]): void {
    const same = sameThings(things, this.#things)
    this.#things = things
    this.#known = things.map((thing) => (aboard(thing) ? oneAt(capsules, thing.at) : undefined))
    this.#flights = things.map(({ at }, i) => (this.#known[i] ? (this.#flying.get(key(at)) ?? null) : null))
    this.#stale = true
    if (same) return
    this.cradles.count = things.length
    things.forEach(({ at }, i) => this.cradles.setMatrixAt(i, this.#matrix.makeTranslation((at.x + HALF) * CELL, 0, (at.z + HALF) * CELL)))
    this.cradles.visible = things.length > 0
    this.cradles.instanceMatrix.needsUpdate = true
    if (things.length > 0) this.cradles.computeBoundingSphere()
  }

  /** Takes the last news of all those on the deck, shown or not. True when some of them came or went: they are to be shown again. */
  follow(capsules: readonly SeenCapsule[], tick: number, moves: boolean): boolean {
    if (tick === this.#tick && capsules === this.#followed) return false
    const next = this.#tick >= 0 && tick === this.#tick + 1
    let others = false
    for (const { at, flight } of capsules) {
      const name = key(at)
      const known = this.#flying.get(name)
      const mine = known ?? new Flight()
      if (!known) {
        this.#flying.set(name, mine)
        others = true
      }
      mine.follow(flight, moves && (known ? next : next && flight === 0))
    }
    for (const name of this.#flying.keys()) {
      if (capsules.some(({ at }) => key(at) === name)) continue
      this.#flying.delete(name)
      others = true
    }
    this.#tick = tick
    this.#followed = capsules
    this.#stale = true
    return others
  }

  /** Puts the cubes of those on their cradle, which stay as they are. */
  fill(): void {
    this.#things.forEach(({ at }, i) => {
      if (this.#flights[i]?.shown !== 0) return
      this.#stack(i, this.#matrix.makeTranslation((at.x + HALF) * CELL, 0, (at.z + HALF) * CELL))
    })
  }

  /** Moves those in the air. True when one is just back on its cradle, or just gone from it: its cubes are to be put again. */
  advance(seconds: number, { planet, ship }: Outside): boolean {
    let [moved, other] = [this.#stale, false]
    for (const flight of this.#flights) {
      if (!flight) continue
      const was = flight.shown
      if (!flight.advance(seconds)) continue
      moved = true
      if ((was === 0) !== (flight.shown === 0)) other = true
    }
    if (!moved) return false
    this.#stale = false
    this.pods.count = 0
    for (let i = 0; i < this.#things.length; i++) {
      const thing = this.#things[i] as Thing
      const shown = this.#flights[i]?.shown ?? 0
      if (shown >= LEAVES) continue
      this.#place(thing.at, shown, planet, ship)
      this.#seen[this.pods.count] = i
      this.pods.setMatrixAt(this.pods.count++, this.#matrix)
    }
    this.pods.visible = this.pods.count > 0
    this.pods.instanceMatrix.needsUpdate = true
    return other
  }

  /** Puts the cubes of those in the air, at each image. */
  carry({ planet, ship }: Outside): void {
    this.#laden.length = 0
    for (let i = 0; i < this.#things.length; i++) {
      const shown = this.#flights[i]?.shown ?? 0
      if (shown === 0 || shown >= LEAVES || !this.#known[i]?.cubes) continue
      this.#place((this.#things[i] as Thing).at, shown, planet, ship)
      this.#stack(i, this.#matrix)
      while (this.#laden.length < this.#cubes.moving) this.#laden.push(i)
    }
  }

  /** The one that has a capsule in sight, or a cube in the air, by its number. */
  podOf = (instance: number): Thing | undefined => this.#things[this.#seen[instance] ?? -1]
  cubeOf = (moving: number): Thing | undefined => this.#things[this.#laden[moving] ?? -1]

  /** Puts the matrix where a capsule is. */
  #place(at: Cell, shown: number, planet: Vector3, ship: Box): void {
    const [x, z] = [(at.x + HALF) * CELL, (at.z + HALF) * CELL]
    if (shown === 0) {
      this.#matrix.makeTranslation(x, 0, z)
      return
    }
    const position = this.#position
    flown(position, shown, x, z, planet, ship)
    this.#matrix.makeRotationY(position.turn).scale(this.#scale.setScalar(position.size)).setPosition(x + position.x, position.y, z + position.z)
  }

  /** Puts the cubes of a capsule: along its two sides, four by two on each, those below first. */
  #stack(i: number, matrix: Matrix4): void {
    const known = this.#known[i]
    if (!known?.material) return
    for (let cube = 0; cube < Math.min(known.cubes, MOST_LADEN); cube++) {
      const [along, side, below] = [cube >> 1 & 3, cube & 1, cube >> 3]
      this.#other.makeTranslation((along + 0.5 - HALF) * CELL, RACK + (below + 0.5) * CUBE, (side ? HALF - 0.5 : 0.5 - HALF) * CELL).premultiply(matrix)
      this.#cubes.put(this.#other, known.material)
    }
  }
}

const key = ({ x, z }: Cell): string => `${x} ${z}`

/** A box from a corner to another, in cells from the corner of the thing, and in tiles above the floor. */
function box(x0: number, z0: number, x1: number, z1: number, low: number, high: number): BufferGeometry {
  return new BoxGeometry((x1 - x0) * CELL, high - low, (z1 - z0) * CELL).translate(((x0 + x1) / 2 - HALF) * CELL, (low + high) / 2, ((z0 + z1) / 2 - HALF) * CELL)
}

/** A dark hollow with a yellow edge. Its lights are under the capsule: they are only seen without it. */
function cradle(paint: Paint): BufferGeometry {
  const [dark, trim, light] = [paint('capsule-dark'), paint('capsule-trim'), paint('capsule-light')]
  const sides = (from: number, wide: number, low: number, high: number) => [
    box(from, from, 4 - from, from + wide, low, high), box(from, 4 - from - wide, 4 - from, 4 - from, low, high),
    box(from, from + wide, from + wide, 4 - from - wide, low, high), box(4 - from - wide, from + wide, 4 - from, 4 - from - wide, low, high),
  ]
  return merge([
    part(box(0, 0, 4, 4, BLOCK, BLOCK + 0.01), dark, RUBBER),
    ...sides(0, 0.16, BLOCK + 0.01, EDGE - 0.012).map((side) => part(side, dark, METAL)),
    ...sides(0, 0.16, EDGE - 0.012, EDGE).map((side) => part(side, trim, LACQUER)),
    ...sides(0.75, 0.14, BLOCK + 0.01, BLOCK + 0.025).map((side) => part(side, light, LIGHT)),
    part(box(1.8, 1.3, 2.2, 2.7, BLOCK + 0.01, BLOCK + 0.025), light, LIGHT),
    part(box(1.3, 1.8, 2.7, 2.2, BLOCK + 0.01, BLOCK + 0.025), light, LIGHT),
    // Where its feet stand.
    ...FEET.map(([x, z]) => part(box(x - 0.3, z - 0.3, x + 0.3, z + 0.3, BLOCK + 0.01, BLOCK + 0.035), dark, METAL)),
  ])
}

/** The feet of a capsule, in cells: between its two racks, at both ends. */
const FEET = [0.5, 3.5].flatMap((x) => [1.35, 2.65].map((z) => [x, z] as const))

/** A long body between two racks where the cubes stand, on four legs. Its two ends are alike. */
function pod(paint: Paint): BufferGeometry {
  const [shell, dark, trim, metal, light] = [paint('capsule'), paint('capsule-dark'), paint('capsule-trim'), paint('robot-metal'), paint('capsule-light')]
  const [middle, tall] = [(TOP - 0.02 + 0.26) / 2, (TOP - 0.02 - 0.26) / 2]
  const wide = 0.94 * CELL
  /** Around the axis of the ship, flattened to the height of the body. */
  const round = (geometry: BufferGeometry) => geometry.rotateZ(Math.PI / 2).scale(1, tall / wide, 1).translate(0, middle, 0)
  return merge([
    part(round(new CapsuleGeometry(wide, 3.8 * CELL - 2 * wide, 8, 24)), shell, SHELL),
    // Two bands, and a dark window at each end.
    ...[1.45, 2.55].map((x) => part(round(new CylinderGeometry(wide * 1.02, wide * 1.02, 0.1 * CELL, 24)).translate((x - HALF) * CELL, 0, 0), trim, LACQUER)),
    ...[-1, 1].map((end) => part(round(new CapsuleGeometry(wide * 0.62, 0.5 * CELL, 6, 16)).scale(1, 0.62, 1).translate(end * 1.12 * CELL, 0.225, 0), dark, GLASS)),
    part(box(1.75, 1.75, 2.25, 2.25, TOP - 0.03, TOP), metal, METAL),
    // The racks: a tray under the cubes, and a rail that holds them against the body.
    ...[0.1, 3].flatMap((z) => [
      part(box(0.06, z, 3.94, z + 0.9, RACK - 0.02, RACK), dark, METAL),
      ...[0.03, 3.89].map((x) => part(box(x, z, x + 0.08, z + 0.9, RACK, 0.34), metal, METAL)),
    ]),
    ...[0.94, 2.98].map((z) => part(box(0.3, z, 3.7, z + 0.08, RACK, 0.4), metal, METAL)),
    part(box(0.6, 0.9, 3.4, 3.1, RACK - 0.02, 0.32), dark, METAL),
    // The legs, and the lights under the belly.
    ...FEET.map(([x, z]) => part(box(x - 0.1, z - 0.1, x + 0.1, z + 0.1, BLOCK + 0.035, 0.42), metal, METAL)),
    ...FEET.map(([x, z]) => part(box(x - 0.24, z - 0.24, x + 0.24, z + 0.24, BLOCK + 0.035, BLOCK + 0.05), dark, RUBBER)),
    ...[1.2, 2.4].map((x) => part(box(x, 1.7, x + 0.4, 2.3, RACK - 0.03, RACK - 0.02), light, LIGHT)),
  ])
}
