import { readFileSync } from 'node:fs'
import { Color, type InstancedBufferAttribute, Matrix4, Texture, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import { MOST_THINGS, type SeenPerson } from '../api/contract'
import { MATERIALS as KNOWN, PLASTIC } from '../api/lore.test.data'
import { CrewMesh } from './crew-mesh'
import { CUBE, cube, CubesMesh, MOST_LADEN } from './cubes-mesh'
import { CELL } from './deck-mesh'
import { ROBOT } from './robot'

const MATERIALS = ['iron_ore', 'coal', 'steel', 'copper_ore', 'ice', 'lithium', 'plastic', 'battery', 'motor', 'drill'] as const
const ALL = [...KNOWN, PLASTIC, { id: 'battery', name: 'Batterie', color: '#5fc46b' }, { id: 'motor', name: 'Moteur', color: '#e07a3a' }, { id: 'drill', name: 'Perceuse', color: '#d94f70' }, { id: 'glass', name: 'Verre', color: '#a0d0c0' }]
vi.mock('./palette', () => ({ themeColour: () => new Color() }))
const made = (robots = 3) => {
  const cubes = new CubesMesh(new Texture(), robots)
  cubes.know(ALL)
  return cubes
}
const at = (x: number) => new Matrix4().makeTranslation(x, 0, 0)
/** Where each cube is, and what it is made of. */
const seen = ({ mesh }: CubesMesh) => Array.from({ length: mesh.count }, (_, i) => [mesh.instanceMatrix.getComponent(i, 12), ALL.find(({ color }) => Math.abs(new Color(color).r - (mesh.instanceColor?.getX(i) ?? -1)) < 1e-6)?.id])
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
it('has room for all the cubes of the largest things there may be, and for one on each robot', () => {
  expect(made(24).mesh.instanceMatrix.count).toBe(MOST_THINGS * MOST_LADEN + 24)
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
    expect(seen(cubes)).toEqual([[1, 'iron_ore'], [2, 'steel'], [x, 'coal']])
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
  const finish = MATERIALS.map((of, i) => {
    cubes.put(at(i), of)
    return [0, 1, 2].map((k) => cubes.mesh.geometry.getAttribute('finish').getComponent(i, k))
  })
  expect(new Set(finish.map(String)).size).toBe(MATERIALS.length)
  for (const [, , glow] of finish) expect(glow).toBe(0)
})
it('has the colours of the server, and none of its own', () => {
  expect(readFileSync(new URL('../theme.css', import.meta.url), 'utf8')).not.toContain('--color-cube')
  const cubes = made()
  cubes.put(at(1), 'glass') // one that no code knows
  cubes.hold()
  cubes.end()
  expect(seen(cubes)).toEqual([[1, 'glass']])
  expect(cubes.mesh.geometry.getAttribute('finish').getX(0)).toBeCloseTo(0.5)
  expect(cubes.know(ALL)).toBe(false) // the same list costs nothing
  expect(cubes.know(ALL.map((one) => ({ ...one, color: '#ff0000' })))).toBe(true) // the server started with another file
  cubes.restart()
  cubes.put(at(1), 'glass')
  expect(cubes.mesh.instanceColor?.getX(0)).toBe(1)
})
it('is on top of the robot that carries it, and turns with it', () => {
  const cubes = made()
  const crew = new CrewMesh(new Texture(), cubes)
  const robot = (number: number, load: string | null, x: number): SeenPerson =>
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
