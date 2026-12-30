import { Color, Matrix4, PerspectiveCamera, Raycaster, Vector2, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import type { Cell, Deck } from '../api/contract'
import { cellAt, rectangle, stroked } from './aim'
import { aim } from './camera'
import { CELL, DeckMesh, WALL } from './deck-mesh'
import { floorAt, type Framing, frameAbove, HIGHEST, type Pointer, roomIn } from './framing'

vi.mock('./palette', () => ({ themeColour: () => new Color() }))

/** As large as the first deck, with its hull, a wall along it and others across, one near each end. */
const deck: Deck = {
  width: 80, depth: 48, things: [],
  rows: Array.from({ length: 48 }, (_, z) => Array.from({ length: 80 }, (_, x) => (x < 2 || x > 77 || z < 2 || z > 45 ? 'H' : x === 5 || x === 39 || x === 74 || z === 19 ? '#' : '.')).join('')),
}
const ASPECT = 1.6
const WINDOW = { width: 1600, height: 1000 }

function cameraOf(framing: Framing): PerspectiveCamera {
  const camera = new PerspectiveCamera()
  aim(camera, framing, ASPECT)
  camera.updateMatrixWorld()
  return camera
}
function seen(camera: PerspectiveCamera, x: number, y: number, z: number): Pointer {
  const { x: right, y: up } = new Vector3(x, y, z).project(camera)
  return { right, up }
}

it('aims at the top of a wall, which is seen beside its foot at both ends of the ship', () => {
  const above = frameAbove(20, 12, WINDOW, roomIn(WINDOW, []), 0)
  const camera = cameraOf(above)
  for (const cell of [{ x: 0, z: 24 }, { x: 5, z: 30 }, { x: 74, z: 30 }, { x: 79, z: 24 }]) {
    const pointer = seen(camera, (cell.x + 0.5) * CELL, WALL, (cell.z + 0.5) * CELL)
    expect(cellAt(deck, above, ASPECT, pointer)).toEqual(cell)
    expect(Math.floor((floorAt(above, ASPECT, pointer)?.x ?? 0) / CELL)).not.toBe(cell.x)
  }
  for (const cell of [{ x: 20, z: 24 }, { x: 60, z: 40 }])
    expect(cellAt(deck, above, ASPECT, seen(camera, (cell.x + 0.5) * CELL, 0, (cell.z + 0.5) * CELL))).toEqual(cell)
})

it('aims at the cell that is seen, from anywhere', () => {
  const { boxes } = new DeckMesh(deck)
  boxes.updateMatrixWorld()
  boxes.computeBoundingSphere()
  const [ray, matrix, middle] = [new Raycaster(), new Matrix4(), new Vector3()]
  let [state, checked, walls] = [1, 0, 0]
  const draw = (least: number, most: number) => least + ((state = (state * 48271) % 2147483647) / 2147483647) * (most - least)
  for (let i = 0; i < 900; i++) {
    const framing = { x: draw(-2, 22), z: draw(-2, 14), distance: draw(8, 60), azimuth: draw(0, 7), tilt: draw(0.15, HIGHEST) }
    const pointer = { right: draw(-1, 1), up: draw(-1, 1) }
    ray.setFromCamera(new Vector2(pointer.right, pointer.up), cameraOf(framing))
    const [hit] = ray.intersectObject(boxes)
    if (!hit || hit.point.y < -1e-6) continue // beside the deck, or on the side of its floor
    boxes.getMatrixAt(hit.instanceId ?? 0, matrix)
    middle.setFromMatrixPosition(matrix)
    expect(cellAt(deck, framing, ASPECT, pointer), JSON.stringify({ framing, pointer })).toEqual({ x: Math.floor(middle.x / CELL), z: Math.floor(middle.z / CELL) })
    checked++
    if (hit.point.y > 0.01) walls++
  }
  expect(checked).toBeGreaterThan(200)
  expect(walls).toBeGreaterThan(30)
})

it('aims at nothing in the sky, nor from below', () => {
  const low = { x: 10, z: 6, distance: 20, azimuth: 0, tilt: 0.1 }
  expect(cellAt(deck, low, ASPECT, { right: 0, up: 1 })).toBeNull()
  expect(cellAt(deck, { ...low, tilt: -0.5 }, ASPECT, { right: 0, up: 0 })).toBeNull()
})

it('makes a rectangle between two cells, whichever comes first, cut at the edges of the deck', () => {
  const made = (one: Cell, other: Cell) => rectangle(deck, one, other)
  const all = [{ x: 3, z: 4 }, { x: 9, z: 7 }] as const
  for (const [one, other] of [[{ x: 3, z: 4 }, { x: 9, z: 7 }], [{ x: 9, z: 7 }, { x: 3, z: 4 }], [{ x: 3, z: 7 }, { x: 9, z: 4 }], [{ x: 9, z: 4 }, { x: 3, z: 7 }]] as const)
    expect(made(one, other)).toEqual(all)
  expect(made({ x: 3, z: 4 }, { x: 3, z: 4 })).toEqual([{ x: 3, z: 4 }, { x: 3, z: 4 }])
  expect(made({ x: -5, z: 40 }, { x: 4, z: 60 })).toEqual([{ x: 0, z: 40 }, { x: 4, z: 47 }])
  expect(made({ x: 75, z: -9 }, { x: 99, z: 1 })).toEqual([{ x: 75, z: 0 }, { x: 79, z: 1 }])
  expect([made({ x: -5, z: 3 }, { x: -1, z: 9 }), made({ x: 3, z: 48 }, { x: 8, z: 50 })]).toEqual([null, null])
})

it('makes a line from the first cell, along the longer side, and a single cell where the pointer is', () => {
  const first = { x: 10, z: 20 }
  const line = (x: number, z: number) => stroked('line', deck, first, { x, z })
  expect(line(16, 23)).toEqual([first, { x: 16, z: 20 }])
  expect(line(4, 23)).toEqual([{ x: 4, z: 20 }, first])
  expect(line(13, 9)).toEqual([{ x: 10, z: 9 }, first])
  expect(line(10, 20)).toEqual([first, first])
  expect(line(12, 22)).toEqual([first, { x: 12, z: 20 }]) // as long both ways: along the ship
  expect(line(99, 20)).toEqual([first, { x: 79, z: 20 }])
  expect(stroked('line', deck, { x: 10, z: -3 }, { x: 40, z: 2 })).toBeNull() // all of it is beside the deck
  expect(stroked('cell', deck, first, { x: 12, z: 25 })).toEqual([{ x: 12, z: 25 }, { x: 12, z: 25 }])
  expect(stroked('cell', deck, first, { x: 80, z: 25 })).toBeNull()
  const arrow = { wide: 4, deep: 2 }
  expect(stroked(arrow, deck, first, { x: 12, z: 25 })).toEqual([{ x: 10, z: 24 }, { x: 13, z: 25 }])
  expect(stroked(arrow, deck, first, { x: 0, z: 47 })).toEqual([{ x: 0, z: 46 }, { x: 3, z: 47 }]) // always whole
  expect(stroked(arrow, deck, first, { x: 80, z: 25 })).toBeNull()
  expect(stroked('rectangle', deck, first, { x: 12, z: 5 })).toEqual([{ x: 10, z: 5 }, { x: 12, z: 20 }])
})
