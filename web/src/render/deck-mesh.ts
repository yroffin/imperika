import { BoxGeometry, BufferGeometry, type Color, Float32BufferAttribute, InstancedMesh, LineBasicMaterial, LineSegments, Matrix4, MeshLambertMaterial } from 'three'
import { CELLS_PER_TILE, type Deck, type Place, SIGNS } from '../api/contract'
import { themeColour } from './palette'

const FLOOR = 0.2
/** Low walls: the inside must stay in sight. */
export const WALL = 0.9
/** A cell, in tiles: the unit of the view. */
export const CELL = 1 / CELLS_PER_TILE
/** Just above the floor, or both would flicker. */
const LIFT = 0.01

export const placeOf = (sign: string | undefined): Place => SIGNS[sign ?? ' '] ?? 'void'
/** What stands above the floor. The hull is seen as a wall: its metal is outside. */
export const high = (place: Place) => place === 'wall' || place === 'hull'
/** The low block under a thing, all there is of it until it is whole. */
export const BLOCK = 0.12
const heightOf = (place: Place) => (high(place) ? WALL : place === 'thing' ? BLOCK : 0)

/** The deck: one box per cell, void excepted, all in one draw call (ADR 0015), and the lines of its floors. It is changed in
 * place, as it is built: void stays void, and the number of boxes too. */
export class DeckMesh {
  readonly boxes: InstancedMesh
  /** Thin between two cells, stronger every tile. */
  readonly lines: readonly LineSegments[]
  #deck: Deck
  /** The box of each cell, row by row, or -1. */
  readonly #slots: Int32Array
  readonly #matrix = new Matrix4()
  readonly #colours = new Map<Place, Color>()

  constructor(deck: Deck) {
    this.#deck = deck
    this.#slots = new Int32Array(deck.width * deck.depth).fill(-1)
    let count = 0
    each(deck, (x, z, place) => {
      if (place !== 'void') this.#slots[z * deck.width + x] = count++
    })
    this.boxes = new InstancedMesh(new BoxGeometry(1, 1, 1), new MeshLambertMaterial(), count)
    each(deck, (x, z, place) => {
      const slot = this.#slots[z * deck.width + x] ?? -1
      if (slot < 0) return
      this.#raise(slot, x, z, place)
      this.#paint(slot, place)
    })
    const [thin, strong] = floorLines(deck)
    this.lines = [segments(thin, 0.12), segments(strong, 0.4)]
  }

  /** Shows the deck as it is now. The same one costs nothing, whatever the image: only what differs is written. */
  build(deck: Deck): void {
    if (deck === this.#deck) return
    const before = this.#deck
    this.#deck = deck
    let raised = false
    each(deck, (x, z, place) => {
      const was = placeOf(before.rows[z]?.[x])
      const slot = this.#slots[z * deck.width + x] ?? -1
      if (place === was || slot < 0) return
      this.#paint(slot, place)
      this.boxes.instanceColor?.addUpdateRange(slot * 3, 3)
      if (this.boxes.instanceColor) this.boxes.instanceColor.needsUpdate = true
      if (heightOf(place) === heightOf(was)) return
      raised = true
      this.#raise(slot, x, z, place)
      this.boxes.instanceMatrix.addUpdateRange(slot * 16, 16)
      this.boxes.instanceMatrix.needsUpdate = true
    })
    if (!raised) return
    this.boxes.computeBoundingSphere()
    floorLines(deck).forEach((positions, i) => {
      const lines = this.lines[i]
      if (!lines) return
      lines.geometry.dispose()
      lines.geometry = geometryOf(positions)
    })
  }

  #raise(slot: number, x: number, z: number, place: Place): void {
    const above = heightOf(place)
    // The top of a floor is at height 0.
    this.#matrix.makeScale(CELL, FLOOR + above, CELL).setPosition((x + 0.5) * CELL, (above - FLOOR) / 2, (z + 0.5) * CELL)
    this.boxes.setMatrixAt(slot, this.#matrix)
  }

  #paint(slot: number, place: Place): void {
    const colour = this.#colours.get(place) ?? themeColour(place === 'hull' ? 'wall' : place)
    this.#colours.set(place, colour)
    this.boxes.setColorAt(slot, colour)
  }
}

function each(deck: Deck, use: (x: number, z: number, place: Place) => void): void {
  deck.rows.forEach((row, z) => {
    for (let x = 0; x < row.length; x++) use(x, z, placeOf(row[x]))
  })
}

/** Where the lines go, on the floors only: the thin ones, then the strong ones. */
function floorLines(deck: Deck): readonly [number[], number[]] {
  const thin: number[] = []
  const strong: number[] = []
  each(deck, (x, z, place) => {
    if (place === 'void' || heightOf(place) > 0) return
    const [left, top] = [x * CELL, z * CELL]
    ;(x % CELLS_PER_TILE ? thin : strong).push(left, LIFT, top, left, LIFT, top + CELL)
    ;(z % CELLS_PER_TILE ? thin : strong).push(left, LIFT, top, left + CELL, LIFT, top)
  })
  return [thin, strong]
}

const geometryOf = (positions: number[]) => new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3))

function segments(positions: number[], opacity: number): LineSegments {
  return new LineSegments(geometryOf(positions), new LineBasicMaterial({ color: themeColour('grid'), transparent: true, opacity, depthWrite: false }))
}
