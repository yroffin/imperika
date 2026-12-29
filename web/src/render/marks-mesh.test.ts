import { Color } from 'three'
import { expect, it, vi } from 'vitest'
import type { Mark } from '../api/contract'
import { CELL } from './deck-mesh'
import { inset, MarksMesh } from './marks-mesh'

/** Each paint is a level of red. */
const names = ['paint-edge', 'paint-white', 'paint-yellow']
vi.mock('./palette', () => ({ themeColour: (name: string) => new Color(['paint-edge', 'paint-white', 'paint-yellow'].indexOf(name), 0, 0) }))

const mark = (kind: Mark['kind'], x: number, z: number, wide: number, deep: number, way: Mark['way'] = ''): Mark => ({ kind, from: { x, z }, to: { x: x + wide - 1, z: z + deep - 1 }, way })
const all = [mark('arrow', 4, 4, 4, 2, 'bow'), mark('line', 4, 10, 8, 1), mark('walkway', 20, 4, 9, 4), mark('landing', 30, 10, 12, 12)]

/** The colour seen at a point, in tiles: the one of the last triangle there. */
function seen(mesh: MarksMesh, x: number, z: number): string | null {
  const [at, colour, corners] = [mesh.mesh.geometry.getAttribute('position'), mesh.mesh.geometry.getAttribute('color'), mesh.mesh.geometry.getIndex()]
  let found: string | null = null
  for (let i = 0; i < (corners?.count ?? 0); i += 3) {
    const point = (n: number) => corners?.getX(i + (n % 3)) ?? 0
    const sides = [0, 1, 2].map((n) => {
      const [a, b] = [point(n), point(n + 1)]
      return (at.getX(b) - at.getX(a)) * (z - at.getZ(a)) - (at.getZ(b) - at.getZ(a)) * (x - at.getX(a))
    })
    if (sides.every((side) => side >= 0) || sides.every((side) => side <= 0)) found = names[colour.getX(point(0))] ?? null
  }
  return found
}
const shown = (...marks: Mark[]) => {
  const mesh = new MarksMesh()
  mesh.show(marks)
  return mesh
}

it.each(all)('paints a $kind flat, just above the floor, inside its cells', (one) => {
  const at = shown(one).mesh.geometry.getAttribute('position')
  expect(at.count).toBeGreaterThan(0)
  for (let i = 0; i < at.count; i++) {
    expect(at.getY(i)).toBeCloseTo(0.01)
    expect(at.getX(i)).toBeGreaterThanOrEqual(one.from.x * CELL - 1e-6)
    expect(at.getX(i)).toBeLessThanOrEqual((one.to.x + 1) * CELL + 1e-6)
    expect(at.getZ(i)).toBeGreaterThanOrEqual(one.from.z * CELL - 1e-6)
    expect(at.getZ(i)).toBeLessThanOrEqual((one.to.z + 1) * CELL + 1e-6)
  }
})
it('points an arrow along its way', () => {
  const [x, z] = [2, 2]
  const heads = { bow: [1, 0], starboard: [0, 1], stern: [-1, 0], port: [0, -1] } as const
  for (const way of ['bow', 'starboard', 'stern', 'port'] as const) {
    const [ahead, aside] = heads[way]
    const wide = aside === 0
    const mesh = shown(mark('arrow', x / CELL - (wide ? 2 : 1), z / CELL - (wide ? 1 : 2), wide ? 4 : 2, wide ? 2 : 4, way))
    // Wide where the head begins, narrow at the tail.
    const beside = (along: number, across: number) => seen(mesh, x + ahead * along - aside * across, z + aside * along + ahead * across)
    expect([beside(0.35, 0), beside(0.06, 0.13), beside(-0.3, 0.13)]).toEqual(['paint-white', 'paint-white', null])
  }
})
it('makes a line 12 cm wide, with a thin dark edge', () => {
  const mesh = shown(mark('line', 4, 10, 8, 1))
  const middle = 10.5 * CELL
  expect([0, 0.029, 0.04, 0.06].map((off) => seen(mesh, 2, middle + off))).toEqual(['paint-yellow', 'paint-yellow', 'paint-edge', null])
})
it('stripes a walkway one cell out of two, across its longer side', () => {
  const along = shown(mark('walkway', 20, 4, 5, 4))
  expect([0, 1, 2, 3, 4].map((cell) => seen(along, (20.5 + cell) * CELL, 5.1 * CELL))).toEqual(['paint-white', null, 'paint-white', null, 'paint-white'])
  const across = shown(mark('walkway', 20, 4, 3, 5))
  expect([0, 1, 2, 3, 4].map((cell) => seen(across, 21.1 * CELL, (4.5 + cell) * CELL))).toEqual(['paint-white', null, 'paint-white', null, 'paint-white'])
  const square = shown(mark('walkway', 20, 4, 2, 2))
  expect([seen(square, 20.5 * CELL, 5.5 * CELL), seen(square, 21.5 * CELL, 5.5 * CELL)]).toEqual(['paint-white', null])
})
it('draws a landing pad: a cross in a circle, and four corners', () => {
  const mesh = shown(mark('landing', 0, 0, 12, 12))
  expect([seen(mesh, 1.5, 1.5), seen(mesh, 1.5 + 1.08, 1.5), seen(mesh, 1.5 + 0.7, 1.5), seen(mesh, 0.08, 0.3), seen(mesh, 2.92, 2.7)]).toEqual(['paint-yellow', 'paint-yellow', null, 'paint-yellow', 'paint-yellow'])
})
it('puts the last one painted on top', () => {
  const [line, walkway] = [mark('line', 20, 5, 9, 1), mark('walkway', 20, 4, 9, 4)]
  const at = [20.5 * CELL, 5.5 * CELL] as const
  expect([seen(shown(line, walkway), ...at), seen(shown(walkway, line), ...at)]).toEqual(['paint-white', 'paint-yellow'])
})
it('is made again only when the marks change, and is one mesh whatever their number', () => {
  const mesh = shown(...all)
  const { geometry, material } = mesh.mesh
  expect(material.forceSinglePass).toBe(true) // or Three.js draws it twice
  const given = vi.fn()
  geometry.addEventListener('dispose', given)
  mesh.show(structuredClone(all))
  expect(mesh.mesh.geometry).toBe(geometry)
  mesh.show(all.slice(1))
  expect(mesh.mesh.geometry).not.toBe(geometry)
  expect(given).toHaveBeenCalledOnce()
  mesh.show([])
  expect(mesh.mesh.visible).toBe(false)
})
it('brings an outline inwards, whichever way it goes', () => {
  const square = [[0, 0], [1, 0], [1, 1], [0, 1]] as const
  const want = [[0.1, 0.1], [0.9, 0.1], [0.9, 0.9], [0.1, 0.9]]
  inset(square, 0.1).forEach((point, i) => point.forEach((value, axis) => expect(value).toBeCloseTo(want[i]?.[axis] ?? NaN)))
  inset([...square].reverse(), 0.1).forEach((point, i) => point.forEach((value, axis) => expect(value).toBeCloseTo([...want].reverse()[i]?.[axis] ?? NaN)))
})
