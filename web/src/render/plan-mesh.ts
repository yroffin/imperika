import { type Color, DynamicDrawUsage, InstancedBufferAttribute, InstancedMesh, Matrix4, MeshBasicMaterial, PlaneGeometry, type Scene } from 'three'
import { type Cell, type Deck, type Mark, type Strip, THING_WIDE, type Way } from '../api/contract'
import { differs } from '../api/deck'
import type { Shape, Tool } from '../api/tools'
import { STACK } from './capsules-mesh'
import { CELL, high, placeOf, WALL } from './deck-mesh'
import { themeColour } from './palette'
import { THING } from './things-mesh'

/** Over a thing, and over the cubes that a capsule may have. */
const OVER = Math.max(THING, STACK)

/** What is drawn on the deck while the builder is open. The same object until something changes. */
export interface Plan {
  /** Shown instead of the deck. */
  readonly target: Deck
  /** What only the draft changes: nobody ordered it yet. */
  readonly changes: readonly Strip[]
  /** Where the draft is refused. */
  readonly refused: readonly Strip[]
  /** What a stroke draws, null when none may be drawn. */
  readonly shape: Shape | null
  /** The tool that draws it, and the way of an arrow or of a printer. */
  readonly tool: Tool
  readonly way: Way
  /** The corners where the tool may place a capsule: they are lit. */
  readonly berths: readonly Cell[]
  /** The marks on the plan, shown instead of those of the deck. */
  readonly marks: readonly Mark[]
}

/** Over the lines of the floor, the marks first. */
const LIFTS = { marks: 0.02, lit: 0.03 }
/** The mark of a cell is a square in its middle: the colour of the place stays seen around it. */
const SHARE = 0.4
const OPACITY = 0.55

/** What is lit on the deck while the builder is open: the marks of what is not there yet, then the cells aimed at, those of a
 * refusal and those where a capsule may stand. Two draw calls, and nothing in the scene once it is closed (ADR 0029). */
export class PlanMesh {
  readonly #scene: Scene
  /** The most cells there may be. */
  readonly #count: number
  #meshes: { readonly marks: Squares; readonly lit: Squares } | null = null
  #deck: Deck | null = null
  #plan: Plan | null = null
  /** The cells aimed at, from the first corner to the last. */
  #aimed: readonly [from: Cell, to: Cell] | null = null

  constructor(scene: Scene, count: number) {
    this.#scene = scene
    this.#count = count
  }

  /** Shows what the plan changes of the deck, or nothing once there is none. The same ones cost nothing, whatever the image. */
  show(deck: Deck, plan: Plan | null): void {
    if (plan === this.#plan && (deck === this.#deck || !plan)) return
    const lit = plan?.refused !== this.#plan?.refused || plan?.berths !== this.#plan?.berths
    this.#deck = deck
    this.#plan = plan
    if (!plan) return this.#close()
    if (!this.#meshes) {
      this.#meshes = { marks: new Squares(this.#count, SHARE, LIFTS.marks, 1), lit: new Squares(this.#count, 1, LIFTS.lit, OPACITY) }
      this.#scene.add(this.#meshes.marks.mesh, this.#meshes.lit.mesh)
    }
    this.#mark(this.#meshes.marks, deck, plan)
    if (lit) this.#light()
  }

  /** Lights the cells aimed at. */
  aim(aimed: readonly [from: Cell, to: Cell] | null): void {
    const [before, after] = [this.#aimed, aimed]
    if (before === after || (before && after && before.every((corner, i) => corner.x === after[i]?.x && corner.z === after[i]?.z))) return
    this.#aimed = aimed
    this.#light()
  }

  #mark(marks: Squares, deck: Deck, { target, changes }: Plan): void {
    const drafted = new Set<number>()
    marks.begin()
    for (const { x, z, long } of changes)
      for (let at = x; at < x + long; at++) {
        drafted.add(z * target.width + at)
        marks.put(at, z, target, 'drafted')
      }
    target.rows.forEach((row, z) => {
      const built = deck.rows[z]
      if (row === built && target.things.length === 0) return
      for (let x = 0; x < row.length; x++) if (differs(target, deck, x, z) && !drafted.has(z * target.width + x)) marks.put(x, z, target, 'ordered')
    })
    marks.end()
  }

  #light(): void {
    if (!this.#meshes || !this.#plan) return
    const { lit } = this.#meshes
    const { target, refused, berths } = this.#plan
    // Each cell once: pads may lie over each other.
    const done = new Set<number>()
    const put = (x: number, z: number, name: string) => {
      const cell = z * target.width + x
      if (done.has(cell)) return
      done.add(cell)
      lit.put(x, z, target, name)
    }
    lit.begin()
    const [from, to] = this.#aimed ?? [null, null]
    if (from && to) for (let z = from.z; z <= to.z; z++) for (let x = from.x; x <= to.x; x++) put(x, z, 'aimed')
    for (const { x, z, long } of refused) for (let at = x; at < x + long; at++) put(at, z, 'refused')
    for (const { x, z } of berths) for (let i = 0; i < THING_WIDE ** 2; i++) put(x + (i % THING_WIDE), z + Math.floor(i / THING_WIDE), 'aimed')
    lit.end()
  }

  #close(): void {
    this.#aimed = null
    if (!this.#meshes) return
    for (const squares of [this.#meshes.marks, this.#meshes.lit]) {
      this.#scene.remove(squares.mesh)
      squares.dispose()
    }
    this.#meshes = null
  }
}

/** Squares over some cells, each with its colour, in one draw call. */
class Squares {
  readonly mesh: InstancedMesh<PlaneGeometry, MeshBasicMaterial>
  readonly #share: number
  readonly #lift: number
  readonly #colours = new Map<string, Color>()
  readonly #matrix = new Matrix4()

  constructor(count: number, share: number, lift: number, opacity: number) {
    this.#share = share
    this.#lift = lift
    this.mesh = new InstancedMesh(new PlaneGeometry(1, 1).rotateX(-Math.PI / 2), new MeshBasicMaterial({ transparent: opacity < 1, opacity, depthWrite: opacity === 1 }), count)
    this.mesh.instanceColor = new InstancedBufferAttribute(new Float32Array(count * 3), 3)
    this.mesh.instanceMatrix.setUsage(DynamicDrawUsage)
    this.mesh.instanceColor.setUsage(DynamicDrawUsage)
    this.mesh.frustumCulled = false // they come and go: no sphere holds them
    this.mesh.renderOrder = 1 // over what else lets see through
    this.mesh.count = 0
  }

  begin(): void {
    this.mesh.count = 0
  }

  /** On top of what stands on the cell. Nothing is put on void. */
  put(x: number, z: number, deck: Deck, name: string): void {
    const place = placeOf(deck.rows[z]?.[x])
    if (place === 'void') return
    const side = CELL * this.#share
    const colour = this.#colours.get(name) ?? themeColour(name)
    this.#colours.set(name, colour)
    this.mesh.setMatrixAt(this.mesh.count, this.#matrix.makeScale(side, 1, side).setPosition((x + 0.5) * CELL, (high(place) ? WALL : place === 'thing' ? OVER : 0) + this.#lift, (z + 0.5) * CELL))
    this.mesh.setColorAt(this.mesh.count++, colour)
  }

  end(): void {
    const { instanceMatrix, instanceColor, count } = this.mesh
    for (const attribute of [instanceMatrix, instanceColor]) {
      if (!attribute || count === 0) continue
      attribute.clearUpdateRanges()
      attribute.addUpdateRange(0, count * attribute.itemSize)
      attribute.needsUpdate = true
    }
  }

  dispose(): void {
    this.mesh.geometry.dispose()
    this.mesh.material.dispose()
    this.mesh.dispose()
  }
}
