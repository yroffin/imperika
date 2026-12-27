import { BoxGeometry, BufferGeometry, Float32BufferAttribute, InstancedMesh, LineBasicMaterial, LineSegments, Matrix4, MeshLambertMaterial } from 'three'
import { CELLS_PER_TILE, type Deck, type Tile } from '../api/contract'
import { themeColour } from './palette'

const FLOOR = 0.2
/** Low walls: the inside must stay in sight. */
const WALL = 0.9

/** The whole deck in one draw call (ADR 0005): one box per tile, void excepted. */
export function deckMesh(deck: Deck): InstancedMesh {
  const placed: { x: number; z: number; tile: Tile }[] = []
  for (let z = 0; z < deck.depth; z++)
    for (let x = 0; x < deck.width; x++) {
      const tile = deck.tiles[z * deck.width + x]
      if (tile && tile !== 'void') placed.push({ x, z, tile })
    }
  const mesh = new InstancedMesh(new BoxGeometry(1, 1, 1), new MeshLambertMaterial(), placed.length)
  const matrix = new Matrix4()
  placed.forEach(({ x, z, tile }, index) => {
    const above = tile === 'wall' ? WALL : 0
    // The top of a floor is at height 0.
    matrix.makeScale(1, FLOOR + above, 1).setPosition(x + 0.5, (above - FLOOR) / 2, z + 0.5)
    mesh.setMatrixAt(index, matrix)
    mesh.setColorAt(index, themeColour(tile))
  })
  return mesh
}

/** The small cubes (ADR 0011), as lines on the floors: thin between two of them, stronger between two big ones. */
export function cellLines(deck: Deck): LineSegments[] {
  const small: number[] = []
  const big: number[] = []
  deck.tiles.forEach((tile, index) => {
    if (tile === 'void' || tile === 'wall') return
    const x = index % deck.width
    const z = Math.floor(index / deck.width)
    for (let i = 0; i < CELLS_PER_TILE; i++) {
      const at = i / CELLS_PER_TILE
      const lines = i === 0 ? big : small
      lines.push(x + at, LIFT, z, x + at, LIFT, z + 1, x, LIFT, z + at, x + 1, LIFT, z + at)
    }
  })
  return [segments(small, 0.12), segments(big, 0.4)]
}

/** Just above the floor, or both would flicker. */
const LIFT = 0.01

function segments(positions: number[], opacity: number): LineSegments {
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3))
  return new LineSegments(geometry, new LineBasicMaterial({ color: themeColour('grid'), transparent: true, opacity, depthWrite: false }))
}
