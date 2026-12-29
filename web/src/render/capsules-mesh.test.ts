import { Color, type InstancedMesh, Matrix4, Raycaster, Texture, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import { type Deck, MOST_THINGS, type SeenCapsule, type SeenPrinter, type Thing } from '../api/contract'
import { MATERIALS } from '../api/lore.test.data'
import { type Outside, STACK } from './capsules-mesh'
import { CUBE, CubesMesh, MOST_LADEN } from './cubes-mesh'
import { BLOCK, CELL, DeckMesh } from './deck-mesh'
import { THING, ThingsMesh } from './things-mesh'

const names = vi.hoisted(() => [] as string[])
const paint = vi.hoisted(() => (name: string) => {
  if (!names.includes(name)) names.push(name)
  return new Color(names.indexOf(name), 0, 0)
})
vi.mock('./palette', () => ({ themeColour: paint }))

const deckOf = (things: readonly Thing[]): Deck => {
  const rows = Array.from({ length: 48 }, () => Array.from({ length: 80 }, () => '.'))
  for (const { at } of things) for (let i = 0; i < 16; i++) (rows[at.z + (i >> 2)] ?? [])[at.x + (i % 4)] = 'T'
  return { width: 80, depth: 48, rows: rows.map((row) => row.join('')), things }
}
const cradle = (x = 20, z = 8): Thing => ({ kind: 'capsule', at: { x, z }, way: '' })
const capsule = (more: Partial<SeenCapsule> = {}, x = 20, z = 8): SeenCapsule =>
  ({ at: { x, z }, state: 'ready', stopped: false, held: false, search: 'none', searching: false, planet: null, left: null, flight: null, material: null, cubes: 0, hold: 16, ...more })
const away = (flight: number, more: Partial<SeenCapsule> = {}, x?: number) => capsule({ state: 'goes', planet: 'b', left: 200, flight, material: 'coal', ...more }, x)
const OUTSIDE: Outside = { planet: new Vector3(-0.73, -0.64, -0.22), ship: { low: [-1, -2, -1], high: [22, 1.3, 13] } }

const NONE: readonly SeenPrinter[] = []
function made(things: readonly Thing[] = [cradle()]) {
  const cubes = new CubesMesh(new Texture(), 0)
  cubes.know(MATERIALS)
  const mesh = new ThingsMesh(new Texture(), paint, cubes)
  const [cradles, pods] = mesh.meshes.slice(-2) as [InstancedMesh, InstancedMesh]
  const deck = deckOf(things)
  let known: readonly SeenCapsule[] = []
  /** Some images of a tick, with its news. */
  const tick = (number: number, capsules = known, moves = true, images = 4, plan = deck) => {
    known = capsules
    for (let i = 0; i < images; i++) {
      mesh.show(plan, deck, NONE, capsules)
      mesh.advance(1 / images, moves, number, OUTSIDE)
      cubes.begin()
      mesh.carry(OUTSIDE)
      cubes.end()
    }
  }
  return { mesh, cubes, cradles, pods, deck, tick }
}
const place = (mesh: InstancedMesh, index = 0) => {
  const matrix = new Matrix4()
  mesh.getMatrixAt(index, matrix)
  return new Vector3().setFromMatrixPosition(matrix)
}
/** Each cube: its cell from the corner of its cradle, and how many are under it. */
const stacked = ({ mesh }: CubesMesh) => Array.from({ length: mesh.count }, (_, i) => {
  const { x, y, z } = place(mesh, i)
  return [Math.floor(x / CELL) - 20, Math.floor(z / CELL) - 8, Math.round((y - 0.2) / CUBE - 0.5)]
})

it('stays inside its cells, and under the squares of the builder, whichever way it stands', () => {
  const { cradles, pods } = made()
  for (const { geometry } of [cradles, pods]) {
    geometry.computeBoundingBox()
    const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
    for (const side of [-min.x, -min.z, max.x, max.z]) expect(side).toBeLessThanOrEqual(2 * CELL + 1e-6)
    expect(max.y).toBeLessThanOrEqual(THING)
    expect(min.y).toBeGreaterThanOrEqual(BLOCK - 1e-6)
  }
})
it('takes two draw calls, whatever their number, and none without', () => {
  const calls = ({ meshes }: ThingsMesh) => meshes.filter(({ visible }) => visible).length
  const none = made([])
  none.tick(1)
  expect(calls(none.mesh)).toBe(0)
  const things = Array.from({ length: MOST_THINGS }, (_, i) => cradle(5 * (i % 8), 5 * (i >> 3)))
  const all = made(things)
  all.tick(1, things.map(({ at }) => capsule({}, at.x, at.z)))
  expect([calls(all.mesh), all.cradles.count, all.pods.count]).toEqual([2, 32, 32])
  all.mesh.aim(cradle(60, 30))
  all.tick(2)
  expect([all.cradles.count, all.pods.count]).toEqual([33, 33])
})
it('shows its cubes, two sides of four by two, those on top going first', () => {
  const { cubes, tick } = made()
  tick(1, [capsule({ state: 'unloads', material: 'coal', cubes: 16 })])
  const all = stacked(cubes)
  expect(all).toHaveLength(16)
  expect(new Set(all.map(String)).size).toBe(16)
  for (const [x = -1, z, below] of all) expect([x >= 0 && x < 4, z === 0 || z === 3, below === 0 || below === 1]).toEqual([true, true, true])
  tick(2, [capsule({ state: 'unloads', material: 'coal', cubes: 9 })])
  expect(stacked(cubes)).toEqual(all.slice(0, 9))
  expect(all.slice(0, 8).every(([, , below]) => below === 0)).toBe(true)
  expect(cubes.mesh.instanceColor?.getX(0)).toBeCloseTo(new Color('#30333d').r)
})
it('has room for a larger hold, one more on each of its places, and shows no more than that', () => {
  const { cubes, tick } = made()
  const full = capsule({ state: 'unloads', material: 'coal', cubes: 24, hold: 24 })
  tick(1, [full])
  const all = stacked(cubes)
  expect([all.length, new Set(all.map(String)).size, MOST_LADEN]).toEqual([24, 24, 24])
  expect([0, 1, 2].map((layer) => all.filter(([, , below]) => below === layer).length)).toEqual([8, 8, 8])
  expect(Math.max(...Array.from({ length: 24 }, (_, i) => place(cubes.mesh, i).y + CUBE / 2))).toBeCloseTo(STACK)
  tick(2, [{ ...full, cubes: 40, hold: 40 }])
  expect(cubes.mesh.count).toBe(24)
})
it('leaves its cradle and comes back with its cubes, and writes nothing once it is there or gone', () => {
  const { cubes, cradles, pods, tick } = made()
  tick(1, [capsule()])
  const home = place(pods)
  expect([home.x, home.z]).toEqual([22 * CELL, 10 * CELL])
  tick(2, [away(0)])
  for (let i = 1; i <= 5; i++) tick(2 + i, [away(i)])
  expect(pods.count).toBe(1)
  expect(place(pods).distanceTo(home)).toBeGreaterThan(4)
  expect([cubes.mesh.count, cradles.count]).toEqual([0, 1])
  for (let i = 6; i <= 12; i++) tick(2 + i, [away(i)])
  expect([pods.count, pods.visible, cradles.visible]).toEqual([0, false, true]) // the empty cradle
  const { version } = pods.instanceMatrix
  const back = (flight: number) => away(flight, { state: 'comes_back', left: flight, cubes: 16 })
  tick(15, [back(12)], true, 1)
  tick(15, undefined, true, 3)
  expect(cubes.mesh.count).toBe(0) // out of sight
  expect(pods.instanceMatrix.version).toBeLessThanOrEqual(version + 1)
  for (let i = 11; i >= 4; i--) tick(27 - i, [back(i)])
  expect([pods.count, cubes.mesh.count]).toEqual([1, 16])
  expect(place(cubes.mesh).distanceTo(place(pods))).toBeLessThan(1)
  for (let i = 3; i >= 1; i--) tick(27 - i, [back(i)])
  tick(27, [capsule({ state: 'unloads', material: 'coal', cubes: 16 })])
  expect(place(pods).distanceTo(home)).toBe(0)
  expect(stacked(cubes)).toHaveLength(16)
  const last = [pods.instanceMatrix.version, cubes.mesh.instanceMatrix.version]
  tick(28)
  tick(29)
  expect(cubes.mesh.instanceMatrix.version).toBe(last[1])
  expect(pods.instanceMatrix.version - (last[0] ?? 0)).toBeLessThanOrEqual(2) // once a tick at most, and not at each image
})
it('is there or not at once when the page opens, and with reduced motion', () => {
  for (const moves of [true, false]) {
    const { pods, tick } = made()
    tick(9, [away(3)], moves)
    expect(pods.count).toBe(0)
    tick(10, [capsule()], moves)
    expect(pods.count).toBe(1)
    tick(11, [away(0)], moves)
    tick(12, [away(1)], moves)
    expect(pods.count).toBe(moves ? 1 : 0)
    expect(place(pods).y > 0).toBe(moves)
  }
})
it('goes on in the builder, but one that is only drawn stays, empty', () => {
  const { cubes, pods, cradles, deck, tick } = made([cradle(), cradle(40)])
  const all = [capsule({ state: 'unloads', material: 'coal', cubes: 3 }), away(30, {}, 40)]
  tick(1, all, true, 1)
  expect([cradles.count, pods.count, cubes.mesh.count]).toEqual([2, 1, 3])
  tick(2, all, true, 1, { ...deckOf([...deck.things, cradle(60)]) })
  expect([cradles.count, pods.count, cubes.mesh.count]).toEqual([3, 2, 3])
})
it('is chosen by its cradle, by its capsule, also in the air, and by its cubes', () => {
  const { mesh, cubes, pods, deck, tick } = made()
  const { boxes } = new DeckMesh(deck)
  boxes.updateMatrixWorld()
  const down = (at: Vector3) => mesh.under(new Raycaster(new Vector3(at.x, 30, at.z), new Vector3(0, -1, 0)), boxes)?.thing
  tick(1, [capsule()])
  const home = place(pods)
  expect(down(home)).toBe(deck.things[0])
  tick(2, [away(0)])
  for (let i = 1; i <= 5; i++) tick(2 + i, [away(i, { cubes: 16 })])
  expect(place(pods).distanceTo(home)).toBeGreaterThan(4)
  expect(down(place(pods))).toBe(deck.things[0])
  expect(down(place(cubes.mesh, 8))).toBe(deck.things[0])
  expect(down(home)).toBe(deck.things[0]) // the empty cradle
  expect(down(new Vector3(home.x + 1, 0, home.z + 1))).toBeUndefined()
})
