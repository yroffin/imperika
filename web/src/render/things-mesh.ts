import { BoxGeometry, type BufferGeometry, type Color, DynamicDrawUsage, InstancedMesh, type Material as Surface, Matrix4, MeshBasicMaterial, type Raycaster, type Texture, type Vector3 } from 'three'
import { type Deck, type Mark, MOST_THINGS, type SeenCapsule, type SeenPrinter, type Thing, THING_WIDE } from '../api/contract'
import { sameThing, sameThings, thingOn, wholeThings } from '../api/deck'
import { oneAt } from '../api/corners'
import { CapsulesMesh, type Outside } from './capsules-mesh'
import { CUBE, type CubesMesh } from './cubes-mesh'
import { BLOCK, CELL } from './deck-mesh'
import { LACQUER, LIGHT, merge, METAL, type Paint, part, RUBBER, SHELL, shining } from './shine'

/** As high as a thing goes above the floor, in tiles. */
export const THING = 0.78
const QUARTERS = { '': 0, bow: 0, starboard: 1, stern: 2, port: 3 } as const
const HALF = THING_WIDE / 2

/** Where the cubes of a printer are, the top of its body, and its face, in cells: its lights stand out of it. */
const FLOOR = BLOCK + 0.02
const TOP = 0.62
const FACE = 3.96
/** The places of the cubes of a lane, in the order they fill: how far from its open end, in cells, and how many below. */
const PLACES = [[1, 0], [0, 0], [1, 1], [0, 1]] as const
/** The same for the output, where the first one is the next to go. */
const MADE = [[0, 0], [1, 0], [0, 1], [1, 1]] as const

/** Where the head is at rest across a printer, in cells from its middle, how far it goes, and the seconds to go and come back. */
const REST = 1.2
const TRAVEL = -2.4
const SWEEP = 3.2
/** How fast a head sets off, or goes back to rest: a share per second of what is left. */
const EASE = 4

/** The things on the deck: a draw call for the bodies of each kind, one for the heads of the printers and one for their lights, and two for the capsules. Only
 * those that are whole: the others are blocks of the deck. The one a tool is about to place is one more of its kind. */
export class ThingsMesh {
  readonly reserves: InstancedMesh
  readonly printers: InstancedMesh
  readonly heads: InstancedMesh
  readonly lights: InstancedMesh
  readonly #capsules: CapsulesMesh
  readonly #cubes: CubesMesh
  readonly #on: Color
  readonly #off: Color
  readonly #matrix = new Matrix4()
  readonly #other = new Matrix4()
  #shown: Deck | null = null
  #deck: Deck | null = null
  #things: readonly Thing[] = []
  #aimed: Thing | null = null
  #holding: readonly SeenPrinter[] = []
  #flying: readonly SeenCapsule[] = []
  /** The printers shown, the one about to be placed last. */
  #printers: readonly Thing[] = []
  /** Which of them work, and how much of its way each head makes: from 0, at rest, to 1. */
  readonly #works: boolean[] = []
  readonly #busy = new Float32Array(MOST_THINGS + 1)
  /** The seconds shown while heads move. */
  #time = 0

  constructor(around: Texture, paint: Paint, cubes: CubesMesh) {
    const material = shining(around)
    const made = (geometry: BufferGeometry, of: Surface = material) => {
      const mesh = new InstancedMesh(geometry, of, MOST_THINGS + 1)
      mesh.instanceMatrix.setUsage(DynamicDrawUsage)
      mesh.count = 0
      mesh.visible = false
      return mesh
    }
    this.#cubes = cubes
    this.#on = paint('printer-light')
    this.#off = paint('printer-dark')
    this.reserves = made(reserveBody(paint))
    this.printers = made(printerBody(paint))
    this.heads = made(printerHead(paint))
    this.heads.frustumCulled = false // they move: the sphere around them would be out of date
    this.lights = made(printerLights(), new MeshBasicMaterial())
    this.#capsules = new CapsulesMesh(material, paint, cubes)
  }

  get meshes(): readonly InstancedMesh[] {
    return [...this.#own, this.#capsules.cradles, this.#capsules.pods]
  }

  get #own(): readonly InstancedMesh[] {
    return [this.reserves, this.printers, this.heads, this.lights]
  }

  /** Shows the things of a plan, and what the printers and the capsules that are on the deck too hold and do. The same ones cost nothing, whatever the image. */
  show(shown: Deck, deck: Deck, printers: readonly SeenPrinter[], capsules: readonly SeenCapsule[]): void {
    if (shown === this.#shown && deck === this.#deck && printers === this.#holding && capsules === this.#flying) return
    const things = shown === this.#shown ? this.#things : wholeThings(shown)
    const same = sameThings(things, this.#things)
    this.#shown = shown
    this.#deck = deck
    this.#holding = printers
    this.#flying = capsules
    this.#things = things
    if (!same) this.#put()
    this.#fill(!same)
  }

  /** Puts the cubes again: the materials have changed. */
  again(): void {
    this.#fill(false)
  }

  /** Shows the thing about to be placed, null for none. */
  aim(thing: Thing | null): void {
    if (thing === this.#aimed || (thing && this.#aimed && sameThings([thing], [this.#aimed]))) return
    this.#aimed = thing
    this.#put()
    this.#fill(true)
  }

  /** Moves the heads of the printers at work, unless they are to stay at rest, and the capsules on their way. */
  advance(seconds: number, moves: boolean, tick: number, outside: Outside): void {
    if (this.#capsules.follow(this.#flying, tick, moves)) this.#fill(false)
    if (this.#capsules.advance(seconds, outside)) this.#fill(false)
    this.#time = (this.#time + seconds) % SWEEP
    let moved = false
    for (let i = 0; i < this.#printers.length; i++) {
      const [was, to] = [this.#busy[i] as number, moves && this.#works[i] ? 1 : 0]
      if (was === 0 && to === 0) continue
      const now = was + (to - was) * Math.min(1, seconds * EASE)
      this.#busy[i] = !moves || (to === 0 && now < 0.002) ? 0 : now
      this.#head(i)
      moved = true
    }
    if (moved) this.heads.instanceMatrix.needsUpdate = true
  }

  /** Puts the cubes of the capsules in the air, at each image, before those on robots. */
  carry(outside: Outside): void {
    this.#capsules.carry(outside)
  }

  /** The thing that a line of sight meets first, and where. Null when it meets something else before, such as one of the boxes of the deck. */
  under(ray: Raycaster, boxes: InstancedMesh): { readonly thing: Thing; readonly at: Vector3 } | null {
    for (const moving of [this.heads, this.#capsules.pods, this.#cubes.mesh]) moving.computeBoundingSphere()
    const [hit] = ray.intersectObjects([boxes, ...this.meshes, this.#cubes.mesh].filter(({ visible }) => visible))
    if (!hit || !this.#shown) return null
    // A capsule in the air is far from its cradle, and so are its cubes.
    const instance = hit.instanceId ?? -1
    const flown = hit.object === this.#capsules.pods ? this.#capsules.podOf(instance) : hit.object === this.#cubes.mesh ? this.#capsules.cubeOf(this.#cubes.among(instance)) : undefined
    if (flown) return this.#things.includes(flown) ? { thing: flown, at: hit.point } : null
    // A little farther: the side of a thing is on the edge of its cells.
    const { x, z } = ray.ray.direction.clone().multiplyScalar(0.001).add(hit.point)
    const thing = thingOn(this.#shown, Math.floor(x / CELL), Math.floor(z / CELL))
    return thing && this.#things.includes(thing) ? { thing, at: hit.point } : null
  }

  #put(): void {
    const all = this.#aimed ? [...this.#things, this.#aimed] : this.#things
    this.#printers = all.filter(({ kind }) => kind === 'printer')
    for (const mesh of this.#own) mesh.count = 0
    for (const thing of all) {
      if (thing.kind === 'capsule') continue
      turnedAs(thing, this.#matrix)
      for (const mesh of thing.kind === 'printer' ? [this.printers, this.lights] : [this.reserves]) mesh.setMatrixAt(mesh.count++, this.#matrix)
    }
    this.heads.count = this.#printers.length
    for (const mesh of this.#own) {
      mesh.visible = mesh.count > 0
      if (!mesh.visible) continue
      mesh.instanceMatrix.needsUpdate = true
      mesh.computeBoundingSphere()
    }
  }

  /** Puts the cubes in the printers and in the capsules on their cradle, and lights those that work. After others came or went, heads are at once where they would be. */
  #fill(others: boolean): void {
    this.#cubes.restart()
    this.#printers.forEach((thing, i) => {
      const there = this.#aboard(thing) ? oneAt(this.#holding, thing.at) : undefined
      const works = there?.state === 'works'
      this.#works[i] = works
      this.lights.setColorAt(i, works ? this.#on : this.#off)
      if (others) {
        this.#busy[i] = works ? 1 : 0
        this.#head(i)
      }
      if (!there) return
      turnedAs(thing, this.#matrix)
      there.inputs.forEach(({ of, cubes }, lane) => {
        for (const [along, below] of PLACES.slice(0, cubes)) if (of) this.#stack(of, along + 0.5, lane + 0.5, below)
      })
      there.output.forEach((of, i) => {
        const [along, below] = MADE[i] ?? [0, 0]
        this.#stack(of, THING_WIDE - 0.5 - along, 1.5, below)
      })
    })
    if (this.lights.instanceColor) this.lights.instanceColor.needsUpdate = true
    this.heads.instanceMatrix.needsUpdate = true
    this.#capsules.show((this.#aimed ? [...this.#things, this.#aimed] : this.#things).filter(({ kind }) => kind === 'capsule'), (thing) => this.#aboard(thing), this.#flying)
    this.#capsules.fill()
    this.#cubes.hold()
  }

  /** Whether a thing is on the deck, and not only in the plan drawn. */
  #aboard(thing: Thing): boolean {
    return this.#deck !== null && this.#deck.things.some((one) => sameThing(one, thing))
  }

  /** Puts a cube in the printer of the matrix, by its middle in cells. */
  #stack(of: string, x: number, z: number, below: number): void {
    this.#other.makeTranslation((x - HALF) * CELL, FLOOR + (below + 0.5) * CUBE, (z - HALF) * CELL).premultiply(this.#matrix)
    this.#cubes.put(this.#other, of)
  }

  #head(i: number): void {
    const thing = this.#printers[i]
    if (!thing) return
    // Each at its own moment, always the same.
    const turn = this.#time / SWEEP + (thing.at.x + thing.at.z) * 0.17
    const across = (REST + (((this.#busy[i] as number) * (1 - Math.cos(turn * 2 * Math.PI))) / 2) * TRAVEL) * CELL
    turnedAs(thing, this.#matrix)
    this.heads.setMatrixAt(i, this.#matrix.multiply(this.#other.makeTranslation(0, 0, across)))
  }
}

/** Puts something made around the middle of a printer that gives to the bow where a thing is, turned as it is. */
function turnedAs({ at, way }: Thing, matrix: Matrix4): Matrix4 {
  // Turned from x towards z, as the ways are: the other way round for Three.js.
  return matrix.makeRotationY((-QUARTERS[way] * Math.PI) / 2).setPosition((at.x + HALF) * CELL, 0, (at.z + HALF) * CELL)
}

/** Arrows on the floor for a printer about to be placed: into its inputs, and out of its output. */
export function frontsOf({ kind, at, way }: Thing): readonly Mark[] {
  if (kind !== 'printer') return []
  return [[-4, 1, -1, 2], [4, 1, 7, 2]].map(([x0 = 0, z0 = 0, x1 = 0, z1 = 0]): Mark => {
    const [one, other] = [turned(x0, z0, QUARTERS[way]), turned(x1, z1, QUARTERS[way])]
    const corner = (pick: (a: number, b: number) => number) => ({ x: at.x + pick(one[0], other[0]), z: at.z + pick(one[1], other[1]) })
    return { kind: 'arrow', from: corner(Math.min), to: corner(Math.max), way }
  })
}

/** Where a cell goes when a thing turns by quarters around its middle. */
const turned = (x: number, z: number, quarters: number): readonly [number, number] => (quarters === 0 ? [x, z] : turned(THING_WIDE - 1 - z, x, quarters - 1))

/** A box from a corner to another, in cells from the corner of the thing, and in tiles above the floor. */
function box(x0: number, z0: number, x1: number, z1: number, low: number, high: number): BufferGeometry {
  return new BoxGeometry((x1 - x0) * CELL, high - low, (z1 - z0) * CELL).translate(((x0 + x1) / 2 - HALF) * CELL, (low + high) / 2, ((z0 + z1) / 2 - HALF) * CELL)
}

/** A printer that gives towards x: four open lanes of two cells, then the body, with the lane of the output through it, and above
 * them the rail of the head. */
function printerBody(paint: Paint): BufferGeometry {
  const [shell, dark, trim, metal] = [paint('printer'), paint('printer-dark'), paint('printer-trim'), paint('robot-metal')]
  return merge([
    part(box(0, 0, 4, 4, BLOCK, FLOOR), dark, RUBBER),
    // The lanes, and a lip where cubes come in or out.
    ...[1, 2, 3].map((z) => part(box(0.06, z - 0.04, 2, z + 0.04, FLOOR, 0.28), metal, METAL)),
    ...[0.025, 3.975].map((z) => part(box(0.06, z - 0.025, 2, z + 0.025, FLOOR, 0.34), shell, SHELL)),
    ...[0, 1, 2, 3].map((lane) => part(box(0.02, lane + 0.12, 0.14, lane + 0.88, FLOOR, FLOOR + 0.025), trim, LACQUER)),
    part(box(3.86, 1.12, 3.98, 1.88, FLOOR, FLOOR + 0.025), trim, LACQUER),
    // The body, on both sides of the output, and the end of its lane.
    part(box(2, 0, FACE, 0.98, FLOOR, TOP), shell, SHELL),
    part(box(2, 2.02, FACE, 4, FLOOR, TOP), shell, SHELL),
    part(box(2, 0.98, 2.04, 2.02, FLOOR, TOP), dark, METAL),
    part(box(1.98, 0.2, 2, 3.8, 0.46, 0.56), dark, METAL),
    part(box(2.3, 2.9, 3.7, 3.7, TOP, TOP + 0.02), dark, METAL),
    part(box(2.3, 0.2, 3.7, 0.6, TOP, TOP + 0.02), dark, METAL),
    // The rail, on its two feet.
    ...[0.1, 3.7].map((z) => part(box(2.8, z, 3.2, z + 0.2, TOP, 0.73), metal, METAL)),
    part(box(2.92, 0.1, 3.08, 3.9, 0.69, 0.73), metal, METAL),
  ])
}

/** The head of a printer, around the middle of its rail. */
function printerHead(paint: Paint): BufferGeometry {
  const [dark, trim] = [paint('printer-dark'), paint('printer-trim')]
  return merge([
    part(box(2.6, 1.6, 3.4, 2.4, 0.65, THING - 0.02), dark, METAL),
    part(box(2.7, 1.7, 3.3, 2.3, THING - 0.02, THING), trim, LACQUER),
  ])
}

/** The lights of a printer, along both sides of its output and over the way out. */
function printerLights(): BufferGeometry {
  return merge([0.74, 2.06].flatMap((z) => [box(2.1, z, 3.86, z + 0.2, TOP, TOP + 0.012), box(FACE, z, 4, z + 0.2, 0.2, 0.56)]))
}

/** A dark frame around a faint light: what is inside is not seen. */
function reserveBody(paint: Paint): BufferGeometry {
  const [frame, light] = [paint('reserve'), paint('reserve-light')]
  const [low, high] = [BLOCK, 0.5]
  const posts = [0.06, 3.5].flatMap((x) => [0.06, 3.5].map((z) => part(box(x, z, x + 0.44, z + 0.44, low, high), frame, METAL)))
  const beams = [low, high].flatMap((at) => [0.06, 3.5].flatMap((along) => [
    part(box(0.5, along, 3.5, along + 0.44, at, at + 0.09), frame, METAL),
    part(box(along, 0.5, along + 0.44, 3.5, at, at + 0.09), frame, METAL),
  ]))
  const caps = [0.06, 3.5].flatMap((x) => [0.06, 3.5].map((z) => part(box(x, z, x + 0.44, z + 0.44, high, high + 0.09), frame, METAL)))
  return merge([...posts, ...beams, ...caps, part(box(0.8, 0.8, 3.2, 3.2, low, 0.4), light, [LIGHT[0], LIGHT[1], 0.4])])
}
