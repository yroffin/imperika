import { Color, type InstancedMesh, Matrix4, Raycaster, Texture, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import { type Deck, MOST_THINGS, type SeenCapsule, type SeenPrinter, type Thing } from '../api/contract'
import { MATERIALS } from '../api/lore.test.data'
import type { Outside } from './capsules-mesh'
import { CUBE, CubesMesh } from './cubes-mesh'
import { BLOCK, CELL, DeckMesh, WALL } from './deck-mesh'
import { frontsOf, THING, ThingsMesh } from './things-mesh'

/** Each name has a colour of its own. */
const names = vi.hoisted(() => [] as string[])
const paint = vi.hoisted(() => (name: string) => {
  if (!names.includes(name)) names.push(name)
  return new Color(names.indexOf(name), 0, 0)
})
vi.mock('./palette', () => ({ themeColour: paint }))

const deckOf = (things: readonly Thing[], hole = false, wall = -1): Deck => {
  const rows = Array.from({ length: 48 }, (_, z) => Array.from({ length: 80 }, (): string => (z === wall ? '#' : '.')))
  for (const { at } of things) for (let i = 0; i < 16; i++) (rows[at.z + (i >> 2)] ?? [])[at.x + (i % 4)] = 'T'
  if (hole && things[0]) (rows[things[0].at.z] ?? [])[things[0].at.x] = '.'
  return { width: 80, depth: 48, rows: rows.map((row) => row.join('')), things }
}
const reserve: Thing = { kind: 'reserve', at: { x: 4, z: 8 }, way: '' }
const printer = (way: Thing['way'], x = 20, z = 8): Thing => ({ kind: 'printer', at: { x, z }, way })
const NONE = { of: null, cubes: 0 }
/** What the server says of a printer. */
const holding = (more: Partial<SeenPrinter> = {}, x = 20, z = 8): SeenPrinter =>
  ({ at: { x, z }, recipe: 'steel', held: false, studies: false, trial: false, technology: null, inputs: [{ of: 'iron_ore', cubes: 4 }, { of: 'coal', cubes: 1 }, NONE, NONE], output: ['steel', 'steel'], state: 'full', lacks: null, left: null, ...more })
const NOBODY: readonly SeenCapsule[] = []
const OUTSIDE: Outside = { planet: new Vector3(-0.73, -0.64, -0.22), ship: { low: [-1, -2, -1], high: [22, 1.3, 13] } }
const made = () => {
  const cubes = new CubesMesh(new Texture(), 0)
  cubes.know(MATERIALS)
  const mesh = new ThingsMesh(new Texture(), paint, cubes)
  /** Shows things that are on the deck. */
  const show = (things: readonly Thing[], ...printers: SeenPrinter[]) => {
    const deck = deckOf(things)
    mesh.show(deck, deck, printers, NOBODY)
  }
  return { mesh, cubes, show, reserves: mesh.reserves, printers: mesh.printers }
}
/** Where a point of the shape goes, in cells. */
function put(mesh: InstancedMesh, x: number, z: number, index = 0) {
  const matrix = new Matrix4()
  mesh.getMatrixAt(index, matrix)
  const at = new Vector3(x * CELL, 0, z * CELL).applyMatrix4(matrix)
  return [Math.round((at.x / CELL) * 100) / 100, Math.round((at.z / CELL) * 100) / 100]
}
/** Each cube: what it is made of, its cell from a corner, and whether it is on the floor of its lane or on another one. */
const seen = ({ mesh }: CubesMesh, { x, z } = { x: 20, z: 8 }) => Array.from({ length: mesh.count }, (_, i) => {
  const [across = 0, along = 0] = put(mesh, 0, 0, i)
  return [MATERIALS.find(({ color }) => Math.abs(new Color(color).r - (mesh.instanceColor?.getX(i) ?? -1)) < 1e-6)?.id, Math.floor(across) - x, Math.floor(along) - z, Math.round((mesh.instanceMatrix.getComponent(i, 13) - BLOCK) / CUBE - 0.5)]
})
const lit = ({ lights }: ThingsMesh, index = 0) => names[lights.instanceColor?.getX(index) ?? -1] === 'printer-light'
/** How far a head is from the middle of a printer that gives to the bow, across it, in cells. */
const across = ({ heads }: ThingsMesh, { x, z } = { x: 20, z: 8 }) => {
  const [along = 0, side = 0] = put(heads, 0, 0)
  expect(along).toBe(x + 2)
  return side - z - 2
}

it('stays inside its cells, and under the squares of the builder', () => {
  const { mesh } = made()
  for (const { geometry } of mesh.meshes) {
    geometry.computeBoundingBox()
    const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
    for (const side of [-min.x, -min.z, max.x, max.z]) expect(side).toBeLessThanOrEqual(2 * CELL + 1e-6)
    expect(max.y).toBeLessThanOrEqual(THING + 1e-6)
    expect(min.y).toBeGreaterThan(0)
  }
})
it('shows only what is whole, one draw call for each part, and none without a thing', () => {
  const { mesh, show, reserves, printers } = made()
  const calls = () => mesh.meshes.filter(({ visible }) => visible).length
  show([])
  expect(calls()).toBe(0)
  const hole = deckOf([reserve], true)
  mesh.show(hole, hole, [], NOBODY)
  expect(calls()).toBe(0)
  show([reserve, printer('bow'), printer('port', 40)])
  expect([reserves.count, printers.count, mesh.heads.count, mesh.lights.count, calls()]).toEqual([1, 2, 2, 2, 4]) // and the cubes: five
  expect(put(reserves, 0, 0)).toEqual([6, 10]) // the middle of its cells
})
it('writes nothing when nothing changed, and only the cubes when a printer took one', () => {
  const { mesh, cubes, show, reserves } = made()
  const things = [reserve, printer('bow')]
  const [deck, printers] = [deckOf(things), [holding()]]
  mesh.show(deck, deck, printers, NOBODY)
  const { version } = reserves.instanceMatrix
  const put = vi.spyOn(cubes, 'put')
  mesh.show(deck, deck, printers, NOBODY)
  expect(put).not.toHaveBeenCalled()
  mesh.show(deck, deck, [holding({ output: [] })], NOBODY)
  expect(put).toHaveBeenCalledTimes(5)
  show(things.map((thing) => ({ ...thing })), holding()) // the deck changed elsewhere
  expect(put).toHaveBeenCalledTimes(12)
  expect(reserves.instanceMatrix.version).toBe(version)
})
it.each([['bow', [24, 10]], ['starboard', [22, 12]], ['stern', [20, 10]], ['port', [22, 8]]] as const)('turns a printer: to %s', (way, side) => {
  const { mesh, show, printers } = made()
  show([printer(way)])
  for (const one of [printers, mesh.lights]) expect(put(one, 2, 0)).toEqual(side) // where it gives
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
  const { mesh, show, printers } = made()
  show(Array.from({ length: MOST_THINGS }, (_, i) => printer('bow', 5 * (i % 8), 5 * (i >> 3))))
  mesh.aim(printer('stern', 50, 30))
  expect(printers.count).toBe(MOST_THINGS + 1)
  expect(put(printers, 0, 0, MOST_THINGS)).toEqual([52, 32])
  mesh.aim(null)
  expect(printers.count).toBe(MOST_THINGS)
  expect(frontsOf(reserve)).toEqual([])
})

// The cells of a printer from its corner: those of its lanes nearest to the body, and the one where it gives.
it.each([
  ['bow', [[1, 0], [1, 1]], [0, 0], [3, 1], [2, 1]],
  ['starboard', [[3, 1], [2, 1]], [3, 0], [2, 3], [2, 2]],
  ['stern', [[2, 3], [2, 2]], [3, 3], [0, 2], [1, 2]],
  ['port', [[0, 2], [1, 2]], [0, 3], [1, 0], [1, 1]],
] as const)('shows the cubes where they are, two by two, in a printer that gives to %s', (way, [iron, coal], outer, out, next) => {
  const { cubes, show } = made()
  show([reserve, printer(way)], holding())
  expect(seen(cubes)).toEqual([
    ['iron_ore', ...iron, 0], ['iron_ore', ...outer, 0], ['iron_ore', ...iron, 1], ['iron_ore', ...outer, 1],
    ['coal', ...coal, 0], ['steel', ...out, 0], ['steel', ...next, 0],
  ])
})
it('leaves no two cubes in the same place, nor one out of its printer, all printers full', () => {
  const { cubes, show } = made()
  const all = Array.from({ length: MOST_THINGS }, (_, i) => printer((['bow', 'starboard', 'stern', 'port'] as const)[i % 4] ?? 'bow', 5 * (i % 8), 5 * (i >> 3)))
  const four = Array.from({ length: 4 }, () => ({ of: 'coal', cubes: 4 }) as const)
  show(all, ...all.map(({ at }) => holding({ inputs: four, output: ['steel', 'steel', 'steel', 'steel'] }, at.x, at.z)))
  expect(cubes.mesh.count).toBe(640)
  expect(new Set(seen(cubes).map(([, ...at]) => String(at))).size).toBe(640)
  all.forEach((_, i) => {
    for (const [, x = 0, z = 0] of seen(cubes, all[i]?.at).slice(20 * i, 20 * i + 20)) expect([x, z].every((cell) => Number(cell) >= 0 && Number(cell) < 4)).toBe(true)
  })
})
it('lights a printer at work and moves its head, which goes back to rest once it stops', () => {
  const { mesh, show } = made()
  show([printer('bow')], holding())
  const rest = across(mesh)
  const { version } = mesh.heads.instanceMatrix
  mesh.advance(1, true, 1, OUTSIDE)
  expect([lit(mesh), across(mesh), mesh.heads.instanceMatrix.version]).toEqual([false, rest, version]) // still: nothing is written
  show([printer('bow')], holding({ state: 'works', left: 20 }))
  const way: number[] = []
  for (let i = 0; i < 400; i++) {
    mesh.advance(1 / 60, true, 1, OUTSIDE)
    way.push(across(mesh))
  }
  expect(lit(mesh)).toBe(true)
  expect(Math.max(...way) - Math.min(...way)).toBeGreaterThan(2)
  for (let i = 1; i < way.length; i++) expect(Math.abs((way[i] ?? 0) - (way[i - 1] ?? 0))).toBeLessThan(0.1) // no jump
  for (const at of way) expect(Math.abs(at)).toBeLessThanOrEqual(1.2)
  show([printer('bow')], holding())
  expect(lit(mesh)).toBe(false)
  for (let i = 0; i < 180; i++) mesh.advance(1 / 60, true, 1, OUTSIDE)
  const last = mesh.heads.instanceMatrix.version
  mesh.advance(1 / 60, true, 1, OUTSIDE)
  expect([across(mesh), mesh.heads.instanceMatrix.version]).toEqual([rest, last]) // there for good
})
it('tells work by the light alone with reduced motion', () => {
  const { mesh, show } = made()
  show([printer('bow')], holding())
  const rest = across(mesh)
  show([printer('bow')], holding({ state: 'works', left: 20 }))
  const { version } = mesh.heads.instanceMatrix
  for (let i = 0; i < 60; i++) mesh.advance(1 / 60, false, 1, OUTSIDE)
  expect([across(mesh), lit(mesh), mesh.heads.instanceMatrix.version]).toEqual([rest, true, version])
})
it('shows cubes and work only in the printers that are on the deck too, while a plan is drawn', () => {
  const { mesh, cubes } = made()
  const deck = deckOf([printer('bow'), printer('bow', 40)])
  const printers = [holding({ state: 'works', left: 3 }), holding({ state: 'works', left: 3 }, 40)]
  const plan = (...things: Thing[]) => {
    mesh.show(deckOf(things), deck, printers, NOBODY)
    return [cubes.mesh.count, ...things.map((_, i) => lit(mesh, i))]
  }
  expect(plan(printer('bow'), printer('bow', 40))).toEqual([14, true, true])
  expect(plan(printer('bow'), printer('port', 40))).toEqual([7, true, false]) // only turned: it is to be made again
  expect(plan(printer('bow', 40))).toEqual([7, true])
  mesh.aim(printer('bow', 60))
  expect([cubes.mesh.count, lit(mesh, 0), lit(mesh, 1)]).toEqual([7, true, false])
})

/** What a line of sight meets, from a cell as high as the walls, or higher, down to the floor of another. */
function looks(deck: Deck, from: readonly [x: number, z: number], to: readonly [x: number, z: number], height = 3) {
  const { mesh, cubes } = made()
  mesh.show(deck, deck, [holding()], NOBODY)
  cubes.begin()
  cubes.end()
  const eye = new Vector3((from[0] + 0.5) * CELL, height, (from[1] + 0.5) * CELL)
  const foot = new Vector3((to[0] + 0.5) * CELL, 0, (to[1] + 0.5) * CELL)
  const { boxes } = new DeckMesh(deck)
  boxes.updateMatrixWorld()
  return mesh.under(new Raycaster(eye, foot.sub(eye).normalize()), boxes)
}
it('knows the thing right under the pointer, its cubes and its open lanes too', () => {
  const things = [reserve, printer('bow')]
  const deck = deckOf(things)
  expect(looks(deck, [6, 10], [6, 10])?.thing).toBe(things[0])
  for (const cell of [[23, 8], [20, 8], [20, 11], [21, 9]] as const) expect(looks(deck, cell, cell)?.thing).toBe(things[1]) // its body, a cube, a lane, another cube
  expect(looks(deck, [20, 8], [20, 8])?.at.y).toBeCloseTo(BLOCK + 0.02 + 2 * CUBE)
  for (const cell of [[19, 9], [24, 9], [12, 9]] as const) expect(looks(deck, cell, cell)).toBeNull()
})
it('is hidden by a wall, and by nothing else', () => {
  const things = [printer('bow')]
  const low = WALL + 0.01
  expect(looks(deckOf(things), [22, 20], [22, 10], low)?.thing).toBe(things[0])
  expect(looks(deckOf(things, false, 13), [22, 20], [22, 10], low)).toBeNull()
})
it('is not there to be clicked until it is whole', () => {
  const deck = deckOf([printer('bow')], true)
  expect(looks(deck, [22, 9], [22, 9])).toBeNull()
})
