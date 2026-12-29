import type { Cell, Deck } from '../api/contract'
import type { Shape } from '../api/tools'
import { CELL, high, placeOf, WALL } from './deck-mesh'
import { floorAt, type Framing, type Pointer } from './framing'

// What the pointer shows on the deck (ADR 0029). Plain numbers, tested without WebGL.

/** The cell seen under the pointer: the first wall its line meets, or the floor. It may be beside the deck. Null in the
 * sky and from below. Straight above the ends of the ship, the top of a wall is seen beside its foot. */
export function cellAt(deck: Deck, framing: Framing, aspect: number, pointer: Pointer): Cell | null {
  const [top, floor] = [floorAt(framing, aspect, pointer, WALL), floorAt(framing, aspect, pointer)]
  if (!top || !floor) return null
  // From cell to cell, along the floor under the line, from where the line is as high as the walls.
  const [fromX, fromZ, toX, toZ] = [top.x / CELL, top.z / CELL, floor.x / CELL, floor.z / CELL]
  const [last, wayX, wayZ] = [{ x: Math.floor(toX), z: Math.floor(toZ) }, Math.sign(toX - fromX), Math.sign(toZ - fromZ)]
  const [longX, longZ] = [Math.abs(toX - fromX), Math.abs(toZ - fromZ)]
  let [x, z] = [Math.floor(fromX), Math.floor(fromZ)]
  // How much of the way is done at the next edge across each axis.
  let nextX = longX ? (wayX > 0 ? x + 1 - fromX : fromX - x) / longX : Infinity
  let nextZ = longZ ? (wayZ > 0 ? z + 1 - fromZ : fromZ - z) / longZ : Infinity
  while (x !== last.x || z !== last.z) {
    if (high(placeOf(deck.rows[z]?.[x]))) return { x, z }
    if (Math.min(nextX, nextZ) > 1) break // rounding
    if (nextX < nextZ) {
      x += wayX
      nextX += 1 / longX
    } else {
      z += wayZ
      nextZ += 1 / longZ
    }
  }
  return last
}

/** The cells of a stroke from its first cell to the one under the pointer. A line starts at the first, and goes along the longer
 * of the two sides. A single cell is the one under the pointer, and a block of a given size is around it, whole on the deck. */
export function stroked(shape: Shape, deck: Deck, first: Cell, last: Cell): readonly [from: Cell, to: Cell] | null {
  if (shape === 'rectangle') return rectangle(deck, first, last)
  if (shape === 'cell') return rectangle(deck, last, last)
  if (shape !== 'line') {
    if (!rectangle(deck, last, last)) return null
    const start = (at: number, long: number, most: number) => Math.max(0, Math.min(most - long, at - Math.floor(long / 2)))
    const from = { x: start(last.x, shape.wide, deck.width), z: start(last.z, shape.deep, deck.depth) }
    return [from, { x: from.x + shape.wide - 1, z: from.z + shape.deep - 1 }]
  }
  const along = Math.abs(last.x - first.x) >= Math.abs(last.z - first.z)
  return rectangle(deck, first, along ? { x: last.x, z: first.z } : { x: first.x, z: last.z })
}

/** The cells from one to another, both included, cut at the edges of the deck: the first corner, then the last. Null when they are all beside it. */
export function rectangle(deck: Deck, one: Cell, other: Cell): readonly [from: Cell, to: Cell] | null {
  const from = { x: Math.max(0, Math.min(one.x, other.x)), z: Math.max(0, Math.min(one.z, other.z)) }
  const to = { x: Math.min(deck.width - 1, Math.max(one.x, other.x)), z: Math.min(deck.depth - 1, Math.max(one.z, other.z)) }
  return from.x > to.x || from.z > to.z ? null : [from, to]
}
