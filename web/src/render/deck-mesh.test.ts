import { Color, type InstancedMesh, Matrix4, Vector3 } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Deck } from '../api/contract'
import { DeckMesh } from './deck-mesh'

/** Each name has a colour of its own. */
const names = vi.hoisted(() => [] as string[])
vi.mock('./palette', () => ({
  themeColour: (name: string) => {
    if (!names.includes(name)) names.push(name)
    return new Color(names.indexOf(name), 0, 0)
  },
}))

const plan = (...rows: string[]): Deck => ({ width: rows[0]?.length ?? 0, depth: rows.length, rows, things: [] })
const deck = plan(' HHH', '#D+#')

function boxes(mesh: InstancedMesh) {
  const matrix = new Matrix4()
  const colour = new Color()
  return Array.from({ length: mesh.count }, (_, i) => {
    mesh.getMatrixAt(i, matrix)
    mesh.getColorAt(i, colour)
    const middle = new Vector3().setFromMatrixPosition(matrix)
    const size = new Vector3().setFromMatrixScale(matrix)
    return { x: middle.x, z: middle.z, wide: size.x, top: middle.y + size.y / 2, colour: names[colour.r] }
  })
}
/** What the graphics card is still to be given. */
const written = (mesh: InstancedMesh) => [mesh.instanceMatrix, mesh.instanceColor].map((attribute) => ({ version: attribute?.version, ranges: attribute?.updateRanges.map(({ start }) => start) }))

beforeEach(() => { names.length = 0 })

it('draws one box per cell, void excepted, walls and hull above the floor', () => {
  const all = boxes(new DeckMesh(deck).boxes)
  expect(all).toHaveLength(7)
  expect(all[0]).toMatchObject({ x: 0.375, z: 0.125, wide: 0.25 }) // a quarter of a tile
  expect(all.map(({ colour }) => colour)).toEqual(['wall', 'wall', 'wall', 'wall', 'dormitory', 'door', 'wall']) // the hull is seen as a wall
  expect(new Set(all.filter(({ top }) => top > 0.5).map(({ top }) => top)).size).toBe(1)
  expect(all.filter(({ top }) => top > 0.5)).toHaveLength(5)
  for (const { top } of all.filter(({ top }) => top <= 0.5)) expect(top).toBeCloseTo(0)
})

it('draws lines on the floors only, stronger every tile', () => {
  const lengths = (row: string) => new DeckMesh(plan(row)).lines.map((lines) => lines.geometry.getAttribute('position').count / 2)
  expect(lengths('#H')).toEqual([0, 0])
  expect(lengths('.....')).toEqual([3, 7]) // five strong ones along the edge of a tile, and two across
})

it('changes in place, and writes only the cells that changed', () => {
  const mesh = new DeckMesh(plan('HHHHH', 'HDD.H'))
  const [all, geometries, before] = [mesh.boxes, mesh.lines.map(({ geometry }) => geometry), written(mesh.boxes)]
  mesh.build(plan('HHHHH', 'HDC.H'))
  expect(mesh.boxes).toBe(all)
  expect(boxes(all).map(({ colour }) => colour).slice(5)).toEqual(['wall', 'dormitory', 'common', 'corridor', 'wall'])
  expect(written(all)).toEqual([before[0], { version: (before[1]?.version ?? 0) + 1, ranges: [7 * 3] }]) // the floor stays as high
  expect(mesh.lines.map(({ geometry }) => geometry)).toEqual(geometries)
})

it('does nothing for the same deck, nor for the same plan in a new welcome', () => {
  const mesh = new DeckMesh(deck)
  const before = written(mesh.boxes)
  mesh.build(deck)
  mesh.build(plan(...deck.rows))
  expect(written(mesh.boxes)).toEqual(before)
})

it('makes the lines again when a wall comes or goes, and gives the old ones back', () => {
  const mesh = new DeckMesh(plan('H...H'))
  const gone = mesh.lines.map(({ geometry }) => {
    const disposed = vi.fn()
    geometry.addEventListener('dispose', disposed)
    return disposed
  })
  mesh.build(plan('H.#.H'))
  expect(boxes(mesh.boxes).filter(({ top }) => top > 0.5)).toHaveLength(3)
  for (const disposed of gone) expect(disposed).toHaveBeenCalledOnce()
  const fresh = new DeckMesh(plan('H.#.H'))
  expect(mesh.lines.map(({ geometry }) => geometry.getAttribute('position').array)).toEqual(fresh.lines.map(({ geometry }) => geometry.getAttribute('position').array))
  expect(boxes(mesh.boxes)).toEqual(boxes(fresh.boxes))
})

it('puts a low block under each cell of a thing, and no line', () => {
  const before = plan('HHH', 'H.H', 'HHH')
  const mesh = new DeckMesh(before)
  const lines = () => mesh.lines.reduce((sum, { geometry }) => sum + geometry.getAttribute('position').count, 0)
  expect([boxes(mesh.boxes)[4]?.top, lines()]).toEqual([0, 4])
  mesh.build(plan('HHH', 'HTH', 'HHH'))
  expect(boxes(mesh.boxes)[4]).toMatchObject({ colour: 'thing' })
  expect(boxes(mesh.boxes)[4]?.top).toBeCloseTo(0.12)
  expect(lines()).toBe(0)
})
