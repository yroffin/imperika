import { BoxGeometry, type BufferGeometry, DynamicDrawUsage, InstancedMesh, Matrix4, type MeshStandardMaterial, type Texture } from 'three'
import { type Deck, type Mark, MOST_THINGS, type Thing, THING_WIDE } from '../api/contract'
import { sameThings, wholeThings } from '../api/deck'
import { BLOCK, CELL } from './deck-mesh'
import { LACQUER, LIGHT, merge, METAL, type Paint, part, RUBBER, SHELL, shining } from './shine'

/** As high as a thing goes above the floor, in tiles. */
export const THING = 0.62
const QUARTERS = { '': 0, bow: 0, starboard: 1, stern: 2, port: 3 } as const
const HALF = THING_WIDE / 2

/** The things on the deck: a draw call for each kind. Only those that are whole: the others are blocks of the deck. The one a tool is
 * about to place is one more of its kind. */
export class ThingsMesh {
  readonly meshes: readonly [reserves: InstancedMesh<BufferGeometry, MeshStandardMaterial>, printers: InstancedMesh<BufferGeometry, MeshStandardMaterial>]
  readonly #kinds: Readonly<Record<Thing['kind'], InstancedMesh>>
  readonly #matrix = new Matrix4()
  #deck: Deck | null = null
  #things: readonly Thing[] = []
  #aimed: Thing | null = null

  constructor(around: Texture, paint: Paint) {
    const material = shining(around)
    const made = (geometry: BufferGeometry) => {
      const mesh = new InstancedMesh(geometry, material, MOST_THINGS + 1)
      mesh.instanceMatrix.setUsage(DynamicDrawUsage)
      mesh.count = 0
      mesh.visible = false
      return mesh
    }
    const [reserve, printer] = [made(reserveBody(paint)), made(printerBody(paint))]
    this.#kinds = { reserve, printer }
    this.meshes = [reserve, printer]
  }

  /** Shows the things of the deck. The same ones cost nothing, whatever the image. */
  show(deck: Deck): void {
    if (deck === this.#deck) return
    this.#deck = deck
    const things = wholeThings(deck)
    if (sameThings(things, this.#things)) return
    this.#things = things
    this.#put()
  }

  /** Shows the thing about to be placed, null for none. */
  aim(thing: Thing | null): void {
    if (thing === this.#aimed || (thing && this.#aimed && sameThings([thing], [this.#aimed]))) return
    this.#aimed = thing
    this.#put()
  }

  #put(): void {
    for (const mesh of this.meshes) mesh.count = 0
    for (const { kind, at, way } of this.#aimed ? [...this.#things, this.#aimed] : this.#things) {
      const mesh = this.#kinds[kind]
      // Turned from x towards z, as the ways are: the other way round for Three.js.
      this.#matrix.makeRotationY((-QUARTERS[way] * Math.PI) / 2).setPosition((at.x + HALF) * CELL, 0, (at.z + HALF) * CELL)
      mesh.setMatrixAt(mesh.count++, this.#matrix)
    }
    for (const mesh of this.meshes) {
      mesh.visible = mesh.count > 0
      if (!mesh.visible) continue
      mesh.instanceMatrix.needsUpdate = true
      mesh.computeBoundingSphere()
    }
  }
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

/** A printer that gives towards x: four open lanes of two cells, then the body, with the lane of the output through it. */
function printerBody(paint: Paint): BufferGeometry {
  const [shell, dark, trim, metal] = [paint('printer'), paint('printer-dark'), paint('printer-trim'), paint('robot-metal')]
  const [floor, side, top] = [BLOCK + 0.02, 0.3, 0.56]
  return merge([
    part(box(0.06, 0.06, 3.94, 3.94, BLOCK, floor), dark, RUBBER),
    ...[0.08, 1, 2, 3, 3.92].map((z) => part(box(0.08, z - 0.06, 2, z + 0.06, floor, side), z % 1 ? shell : metal, z % 1 ? SHELL : METAL)),
    ...[0, 1, 2, 3].map((lane) => part(box(0.08, lane + 0.14, 0.2, lane + 0.86, floor, floor + 0.03), trim, LACQUER)),
    // The body, on both sides of the output, and the bridge above it.
    part(box(2, 0.06, 3.94, 0.98, floor, top), shell, SHELL),
    part(box(2, 2.02, 3.94, 3.94, floor, top), shell, SHELL),
    part(box(2, 0.98, 2.5, 2.02, floor, top), shell, SHELL),
    part(box(1.9, 0.3, 2, 3.7, 0.34, 0.5), dark, METAL),
    part(box(2.3, 2.4, 3.6, 3.6, top, THING), dark, METAL),
    part(box(2.5, 0.98, 3.94, 2.02, floor, floor + 0.02), metal, METAL),
    part(box(3.94, 0.9, 3.98, 2.1, 0.46, 0.52), trim, LACQUER),
  ])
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
