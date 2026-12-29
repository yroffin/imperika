import { Color, type InstancedMesh, Matrix4, Texture, Vector3 } from 'three'
import { expect, it } from 'vitest'
import { type Deck, MOST_THINGS, type Thing } from '../api/contract'
import { CELL } from './deck-mesh'
import { frontsOf, THING, ThingsMesh } from './things-mesh'

const deckOf = (things: readonly Thing[], hole = false): Deck => {
  const rows = Array.from({ length: 48 }, () => Array.from({ length: 80 }, () => '.'))
  for (const { at } of things) for (let i = 0; i < 16; i++) (rows[at.z + (i >> 2)] ?? [])[at.x + (i % 4)] = 'T'
  if (hole && things[0]) (rows[things[0].at.z] ?? [])[things[0].at.x] = '.'
  return { width: 80, depth: 48, rows: rows.map((row) => row.join('')), things }
}
const reserve: Thing = { kind: 'reserve', at: { x: 4, z: 8 }, way: '' }
const printer = (way: Thing['way'], x = 20, z = 8): Thing => ({ kind: 'printer', at: { x, z }, way })
const made = () => {
  const mesh = new ThingsMesh(new Texture(), () => new Color(1, 1, 1))
  const [reserves, printers] = mesh.meshes
  return { mesh, reserves, printers }
}
/** Where a point of the shape goes, in cells. */
function put(mesh: InstancedMesh, x: number, z: number, index = 0) {
  const matrix = new Matrix4()
  mesh.getMatrixAt(index, matrix)
  const at = new Vector3(x * CELL, 0, z * CELL).applyMatrix4(matrix)
  return [Math.round((at.x / CELL) * 100) / 100, Math.round((at.z / CELL) * 100) / 100]
}

it('stays inside its cells, and under the squares of the builder', () => {
  for (const { geometry } of made().mesh.meshes) {
    geometry.computeBoundingBox()
    const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
    for (const side of [-min.x, -min.z, max.x, max.z]) expect(side).toBeLessThanOrEqual(2 * CELL)
    expect(max.y).toBeLessThanOrEqual(THING + 1e-6)
    expect(min.y).toBeGreaterThan(0)
  }
})
it('shows only what is whole, one draw call for each kind, and none without a thing', () => {
  const { mesh, reserves, printers } = made()
  mesh.show(deckOf([]))
  expect([reserves.visible, printers.visible]).toEqual([false, false])
  mesh.show(deckOf([reserve], true))
  expect(reserves.visible).toBe(false)
  mesh.show(deckOf([reserve, printer('bow'), printer('port', 40)]))
  expect([reserves.count, printers.count, mesh.meshes.length]).toEqual([1, 2, 2])
  expect(put(reserves, 0, 0)).toEqual([6, 10]) // the middle of its cells
})
it('writes nothing when the deck changes elsewhere', () => {
  const { mesh, reserves } = made()
  mesh.show(deckOf([reserve]))
  const { version } = reserves.instanceMatrix
  mesh.show(deckOf([{ ...reserve }]))
  expect(reserves.instanceMatrix.version).toBe(version)
})
it.each([['bow', [24, 10]], ['starboard', [22, 12]], ['stern', [20, 10]], ['port', [22, 8]]] as const)('turns a printer: to %s', (way, side) => {
  const { mesh, printers } = made()
  mesh.show(deckOf([printer(way)]))
  expect(put(printers, 2, 0)).toEqual(side) // where it gives
  const [into, out] = frontsOf(printer(way))
  const beyond = (mark: typeof into, sign: number) => {
    const [dx, dz] = [side[0] - 22, side[1] - 10]
    const middle = [((mark?.from.x ?? 0) + (mark?.to.x ?? 0) + 1) / 2 - 22, ((mark?.from.z ?? 0) + (mark?.to.z ?? 0) + 1) / 2 - 10]
    return ((middle[0] ?? 0) * dx + (middle[1] ?? 0) * dz) * sign
  }
  expect([beyond(into, -1), beyond(out, 1)]).toEqual([8, 8]) // two cells before the inputs, two after the output
  expect([into?.way, out?.way]).toEqual([way, way])
})
it('adds the one about to be placed, also when the deck is full', () => {
  const { mesh, printers } = made()
  mesh.show(deckOf(Array.from({ length: MOST_THINGS }, (_, i) => printer('bow', 5 * (i % 8), 5 * (i >> 3)))))
  mesh.aim(printer('stern', 50, 30))
  expect(printers.count).toBe(MOST_THINGS + 1)
  expect(put(printers, 0, 0, MOST_THINGS)).toEqual([52, 32])
  mesh.aim(null)
  expect(printers.count).toBe(MOST_THINGS)
  expect(frontsOf(reserve)).toEqual([])
})
