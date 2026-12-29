import { readFileSync } from 'node:fs'
import { Color, type InstancedBufferAttribute, Matrix4, Texture, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import { type Material, MOST_CUBES, MOST_THINGS, type SeenPerson, THING_WIDE } from '../api/contract'
import { CrewMesh } from './crew-mesh'
import { CUBE, cube, CubesMesh } from './cubes-mesh'
import { CELL } from './deck-mesh'
import { ROBOT } from './robot'

const MATERIALS = ['iron_ore', 'coal', 'steel', 'copper_ore', 'ice', 'lithium', 'plastic', 'battery', 'motor', 'drill'] as const
const COLOURS = MATERIALS.map((of) => `cube-${of}`)
vi.mock('./palette', () => ({ themeColour: () => new Color() }))
const made = (robots = 3) => new CubesMesh(new Texture(), (name) => new Color(COLOURS.indexOf(name), 0, 0), robots)
const at = (x: number) => new Matrix4().makeTranslation(x, 0, 0)
/** Where each cube is, and what it is made of. */
const seen = ({ mesh }: CubesMesh) => Array.from({ length: mesh.count }, (_, i) => [mesh.instanceMatrix.getComponent(i, 12), COLOURS[mesh.instanceColor?.getX(i) ?? -1]])
/** Which cubes the graphics card is given at the next image, and how often it was. */
const given = ({ mesh }: CubesMesh) => [mesh.instanceMatrix, mesh.instanceColor, mesh.geometry.getAttribute('finish') as InstancedBufferAttribute].map((attribute) =>
  attribute && [attribute.version, ...attribute.updateRanges.map(({ start, count }) => [start / attribute.itemSize, count / attribute.itemSize])])

it('is a cube of its true size in its cell, its sides turned outwards', () => {
  const shape = cube()
  const [position, normal, index] = [shape.getAttribute('position'), shape.getAttribute('normal'), shape.getIndex()]
  expect((index?.count ?? 0) / 3).toBe(44)
  for (let i = 0; i < position.count; i++) {
    const point = new Vector3().fromBufferAttribute(position, i)
    expect(Math.max(...point.toArray().map(Math.abs))).toBeCloseTo(CUBE / 2)
    expect(new Vector3().fromBufferAttribute(normal, i).dot(point)).toBeGreaterThan(0)
  }
  expect(CUBE).toBeLessThan(CELL)
  expect(CUBE).toBeGreaterThan(0.8 * CELL)
})
it('has room for the cubes of all the printers there may be, and for one on each robot', () => {
  expect(made(24).mesh.instanceMatrix.count).toBe(MOST_THINGS * (THING_WIDE + 1) * MOST_CUBES + 24)
})
it('puts those on robots again at each image, after those of the printers', () => {
  const cubes = made()
  cubes.restart()
  cubes.put(at(1), 'iron_ore')
  cubes.put(at(2), 'steel')
  cubes.hold()
  for (const x of [5, 6]) {
    cubes.begin()
    cubes.put(at(x), 'coal')
    cubes.end()
    expect(seen(cubes)).toEqual([[1, 'cube-iron_ore'], [2, 'cube-steel'], [x, 'cube-coal']])
  }
  cubes.restart()
  cubes.hold()
  cubes.begin()
  cubes.end()
  expect([cubes.mesh.count, cubes.mesh.visible]).toEqual([0, false]) // no draw call for nothing
})
it('gives the graphics card only what changed', () => {
  const cubes = made()
  const image = (robots: number) => {
    cubes.begin()
    for (let i = 0; i < robots; i++) cubes.put(at(10 + i), 'coal')
    cubes.end()
    return given(cubes)
  }
  cubes.restart()
  for (const x of [1, 2, 3]) cubes.put(at(x), 'steel')
  cubes.hold()
  expect(image(1)).toEqual([[1, [0, 4]], [1, [0, 4]], [1, [0, 4]]])
  expect(image(2)).toEqual([[2, [3, 2]], [2, [3, 2]], [2, [3, 2]]]) // those of the printers are there
  expect(image(0).map((each) => each?.[0])).toEqual([2, 2, 2])
  cubes.restart()
  cubes.put(at(4), 'steel')
  cubes.hold()
  expect(image(0)).toEqual([[3, [0, 1]], [3, [0, 1]], [3, [0, 1]]])
})
it('shines as what it is made of', () => {
  const cubes = made()
  const finish = MATERIALS.map((of: Material, i) => {
    cubes.put(at(i), of)
    return [0, 1, 2].map((k) => cubes.mesh.geometry.getAttribute('finish').getComponent(i, k))
  })
  expect(new Set(finish.map(String)).size).toBe(MATERIALS.length)
  for (const [, , glow] of finish) expect(glow).toBe(0)
})
it('has a colour of its own for each material', () => {
  const theme = readFileSync(new URL('../theme.css', import.meta.url), 'utf8')
  const colours = [...theme.matchAll(/--color-(cube-\S+): (\S+);/g)]
  expect(colours.map(([, name]) => name)).toEqual(COLOURS)
  expect(colours.map(([, , colour]) => colour)).toEqual(['#a63a2c', '#30333d', '#bccad8', '#c8743a', '#bfe9f5', '#d9b8e8', '#f0e27a', '#5fc46b', '#e07a3a', '#d94f70'])
})
it('is on top of the robot that carries it, and turns with it', () => {
  const cubes = made()
  const crew = new CrewMesh(new Texture(), cubes)
  const robot = (number: number, load: Material | null, x: number): SeenPerson =>
    ({ who: { name: '', robot: number }, doing: 'carries', room: null, site: { x: x + 1, z: 4 }, thing: 'printer', load, place: 'corridor', since: { day: 1, hour: 0, minute: 0 }, at: { x, z: 4 }, walked: [], needs: null })
  cubes.begin()
  crew.show([robot(1, null, 0), robot(2, 'steel', 6)], null, true, 10)
  cubes.end()
  expect(cubes.mesh.count).toBe(1)
  const matrix = new Matrix4()
  cubes.mesh.getMatrixAt(0, matrix)
  expect(new Vector3().setFromMatrixPosition(matrix).toArray().map((value) => Number(value.toFixed(6)))).toEqual([6.5 * CELL, ROBOT + CUBE / 2, 4.5 * CELL].map((value) => Number(value.toFixed(6))))
  const ahead = new Vector3(0, 0, 1).transformDirection(matrix)
  expect([ahead.x, ahead.z]).toEqual([expect.closeTo(1), expect.closeTo(0)]) // towards the printer
})
