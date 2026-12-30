import { Color, Mesh, MeshBasicMaterial, Raycaster, Vector3 } from 'three'
import { expect, it } from 'vitest'
import type { Deck } from '../api/contract'
import { hullGeometry, outline } from './hull'

/** A plan like the one of the ship: 80 by 48 cells, its corners cut in steps. */
const rows = Array.from({ length: 48 }, (_, z) => {
  const cut = Math.max(0, 10 - Math.min(z, 47 - z))
  return ' '.repeat(cut) + '#'.repeat(80 - 2 * cut) + ' '.repeat(cut)
})
const deck: Deck = { width: 80, depth: 48, rows, things: [] }
const around = outline(deck)
const hull = hullGeometry(deck, () => new Color(1, 1, 1))
const [position, normal, finish] = ['position', 'normal', 'finish'].map((name) => hull.getAttribute(name)) as [ReturnType<typeof hull.getAttribute>, ReturnType<typeof hull.getAttribute>, ReturnType<typeof hull.getAttribute>]
const points = Array.from({ length: position.count }, (_, i) => new Vector3().fromBufferAttribute(position, i))

it('goes around every cell, without the steps', () => {
  expect(around).toHaveLength(8)
  around.forEach((a, i) => {
    const b = around[(i + 1) % around.length] ?? a
    rows.forEach((row, z) => {
      for (const x of [row.indexOf('#'), row.lastIndexOf('#') + 1])
        for (const low of [z, z + 1]) expect((b.x - a.x) * (low / 4 - a.z) - (b.z - a.z) * (x / 4 - a.x)).toBeGreaterThan(-1e-6)
    })
  })
})
it('leaves the inside in sight, and stays within the Vigil', () => {
  for (const { x, y, z } of points) {
    // Above the floor, it is over the two cells of the outer wall at most.
    if (y > 0) expect(around.some((a, i) => {
      const b = around[(i + 1) % around.length] ?? a
      return ((b.x - a.x) * (z - a.z) - (b.z - a.z) * (x - a.x)) / Math.hypot(b.x - a.x, b.z - a.z) < 0.5
    })).toBe(true)
    expect(((x - 10) / (20 * 0.66)) ** 2 + (y / 5) ** 2 + ((z - 6) / (12 * 0.72)) ** 2).toBeLessThan(1)
  }
})
it('has a prow at the end of the larger x, and is the same on both sides', () => {
  expect(Math.max(...points.map(({ x }) => x)) - 20).toBeGreaterThan(2)
  expect(-Math.min(...points.map(({ x }) => x))).toBeLessThan(1)
  expect(Math.max(...points.map(({ z }) => z)) - 12).toBeCloseTo(-Math.min(...points.map(({ z }) => z)))
})
it('faces outwards everywhere, in few triangles', () => {
  expect(points.length / 3).toBeLessThan(10_000)
  for (let i = 0; i < points.length; i += 3) {
    const [a, b, c] = points.slice(i, i + 3) as [Vector3, Vector3, Vector3]
    const face = b.clone().sub(a).cross(c.clone().sub(a)).normalize()
    expect(face.dot(new Vector3().fromBufferAttribute(normal, i))).toBeGreaterThan(0.5)
    // The belt, seen from the middle of the ship.
    if (a.y < 0.7 && a.y > -0.3) expect(face.dot(new Vector3(a.x - 10, 0, a.z - 6))).toBeGreaterThan(0)
  }
})
it('is closed under the deck: from below, one sees nothing of the inside', () => {
  const mesh = new Mesh(hull, new MeshBasicMaterial()) // one side only, as it is drawn
  const ray = new Raycaster()
  // Straight below, on the side and from under the prow: to the floor, the heads of the crew and the top of the walls.
  const eyes = [[10, -30, 6], [10, -4, -30], [60, -2.5, 6], [-30, -20, 40], [30, -0.5, 20]].map(([x, y, z]) => new Vector3(x, y, z))
  for (const eye of eyes)
    for (let x = 1; x < 20; x += 1.5) for (let z = 1; z < 12; z += 1.25) for (const y of [0, 0.85, 0.9]) {
      if (Math.abs(x - 10) + Math.abs(z - 6) > 13) continue // the corners cut
      const target = new Vector3(x, y, z)
      ray.set(eye, target.clone().sub(eye).normalize())
      const [first] = ray.intersectObject(mesh)
      expect(first && first.distance < eye.distanceTo(target), `${eye.toArray()} to ${target.toArray()}`).toBe(true)
    }
}, 20_000)
it('has metal and lights', () => {
  const [metal, glow] = [1, 2].map((axis) => points.filter((_, i) => finish.getComponent(i, axis) > 0.7).length) as [number, number]
  expect(metal).toBeGreaterThan(points.length / 3)
  expect(glow).toBeGreaterThan(50)
})
