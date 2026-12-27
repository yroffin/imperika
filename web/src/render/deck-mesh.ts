import { BoxGeometry, BufferGeometry, Float32BufferAttribute, InstancedMesh, LineBasicMaterial, LineSegments, Matrix4, MeshLambertMaterial } from 'three'
import { CELLS_PER_TILE, type Deck, type Place, SIGNS } from '../api/contract'
import { themeColour } from './palette'

const FLOOR = 0.2
/** Low walls: the inside must stay in sight. */
const WALL = 0.9
/** A cell, in tiles: the unit of the view. */
const CELL = 1 / CELLS_PER_TILE

/** The cells of the deck, void excepted. */
function cells(deck: Deck): { x: number; z: number; place: Place }[] {
  return deck.rows.flatMap((row, z) =>
    Array.from(row, (sign, x) => ({ x, z, place: SIGNS[sign] ?? 'void' })).filter(({ place }) => place !== 'void'))
}

/** The whole deck in one draw call (ADR 0015): one box per cell, void excepted. */
export function deckMesh(deck: Deck): InstancedMesh {
  const placed = cells(deck)
  const mesh = new InstancedMesh(new BoxGeometry(1, 1, 1), new MeshLambertMaterial(), placed.length)
  const matrix = new Matrix4()
  placed.forEach(({ x, z, place }, index) => {
    const above = place === 'wall' ? WALL : 0
    // The top of a floor is at height 0.
    matrix.makeScale(CELL, FLOOR + above, CELL).setPosition((x + 0.5) * CELL, (above - FLOOR) / 2, (z + 0.5) * CELL)
    mesh.setMatrixAt(index, matrix)
    mesh.setColorAt(index, themeColour(place))
  })
  return mesh
}

/** The cells, as lines on the floors: thin between two of them, stronger every tile. */
export function cellLines(deck: Deck): LineSegments[] {
  const small: number[] = []
  const big: number[] = []
  for (const { x, z, place } of cells(deck)) {
    if (place === 'wall') continue
    const [left, top] = [x * CELL, z * CELL]
    ;(x % CELLS_PER_TILE ? small : big).push(left, LIFT, top, left, LIFT, top + CELL)
    ;(z % CELLS_PER_TILE ? small : big).push(left, LIFT, top, left + CELL, LIFT, top)
  }
  return [segments(small, 0.12), segments(big, 0.4)]
}

/** Just above the floor, or both would flicker. */
const LIFT = 0.01

function segments(positions: number[], opacity: number): LineSegments {
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3))
  return new LineSegments(geometry, new LineBasicMaterial({ color: themeColour('grid'), transparent: true, opacity, depthWrite: false }))
}
