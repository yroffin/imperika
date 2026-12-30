import { Color, type InstancedMesh, Matrix4, Scene, Vector3 } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Deck } from '../api/contract'
import { CELL } from './deck-mesh'
import { type Plan, PlanMesh } from './plan-mesh'

/** Each name has a colour of its own. */
const names = vi.hoisted(() => [] as string[])
vi.mock('./palette', () => ({
  themeColour: (name: string) => {
    if (!names.includes(name)) names.push(name)
    return new Color(names.indexOf(name), 0, 0)
  },
}))
beforeEach(() => { names.length = 0 })

const deckOf = (...rows: string[]): Deck => ({ width: rows[0]?.length ?? 0, depth: rows.length, rows, things: [] })
const deck = deckOf(' HHHHH', ' H...H', ' HHHHH')
const planOf = (target: Deck, more: Partial<Plan> = {}): Plan => ({ target, changes: [], refused: [], shape: 'rectangle', tool: 'common', way: 'bow', berths: [], marks: [], ...more })

/** What a mesh lights: its colour, by cell. */
function lit(mesh: InstancedMesh | undefined): Record<string, string | undefined> {
  const [matrix, colour, at] = [new Matrix4(), new Color(), new Vector3()]
  return Object.fromEntries(Array.from({ length: mesh?.count ?? 0 }, (_, i) => {
    mesh?.getMatrixAt(i, matrix)
    mesh?.getColorAt(i, colour)
    at.setFromMatrixPosition(matrix)
    return [`${Math.floor(at.x / CELL)},${Math.floor(at.z / CELL)}`, names[colour.r]]
  }))
}
function open(target: Deck, more?: Partial<Plan>) {
  const scene = new Scene()
  const mesh = new PlanMesh(scene, 17)
  mesh.show(deck, planOf(target, more))
  const [marks, aimed] = scene.children as InstancedMesh[]
  return { scene, mesh, marks, aimed }
}

it('lights where a capsule may stand, each cell once, under what is refused or aimed at', () => {
  const large = deckOf('........', '........', '........', '........', '........')
  const scene = new Scene()
  const mesh = new PlanMesh(scene, 40)
  const plan = planOf(large, { tool: 'capsule', shape: { wide: 4, deep: 4 }, berths: [{ x: 0, z: 0 }, { x: 2, z: 0 }], refused: [{ x: 5, z: 0, long: 1, as: 'thing' }] })
  mesh.show(large, plan)
  const aimed = scene.children[1] as InstancedMesh
  expect(aimed.count).toBe(24)
  const seen = lit(aimed)
  expect([seen['0,0'], seen['5,3'], seen['5,0'], seen['6,0'], seen['0,4']]).toEqual(['aimed', 'aimed', 'refused', undefined, undefined])
  mesh.show(large, { ...plan, berths: [] })
  expect(aimed.count).toBe(1) // another tool
})
it('puts nothing in the scene until the builder opens, two meshes then, and gives them back', () => {
  const scene = new Scene()
  const mesh = new PlanMesh(scene, 17)
  mesh.show(deck, null)
  mesh.aim(null)
  expect(scene.children).toHaveLength(0)
  mesh.show(deck, planOf(deck))
  mesh.aim([{ x: 2, z: 1 }, { x: 3, z: 1 }])
  mesh.show(deck, planOf(deckOf(' HHHHH', ' HC..H', ' HHHHH')))
  expect(scene.children).toHaveLength(2)
  const given: string[] = []
  for (const child of scene.children as InstancedMesh[]) {
    child.addEventListener('dispose', () => given.push('mesh'))
    child.geometry.addEventListener('dispose', () => given.push('geometry'))
    for (const material of [child.material].flat()) material.addEventListener('dispose', () => given.push('material'))
  }
  mesh.show(deck, null)
  expect(scene.children).toHaveLength(0)
  expect(given.sort()).toEqual(['geometry', 'geometry', 'material', 'material', 'mesh', 'mesh'])
  mesh.show(deck, planOf(deck)) // what was aimed at is forgotten
  expect(scene.children.map((child) => (child as InstancedMesh).count)).toEqual([0, 0])
})

it('marks what is ordered and not there yet, and what is only drawn, until it is built', () => {
  const target = deckOf(' HHHHH', ' HCP.H', ' HHHHH')
  const { mesh, marks } = open(target, { changes: [{ x: 3, z: 1, long: 1, as: 'brig' }] })
  expect(lit(marks)).toEqual({ '2,1': 'ordered', '3,1': 'drafted' })
  const ordered = planOf(target)
  mesh.show(deck, ordered)
  expect(lit(marks)).toEqual({ '2,1': 'ordered', '3,1': 'ordered' })
  mesh.show(deckOf(' HHHHH', ' HC..H', ' HHHHH'), ordered)
  expect(lit(marks)).toEqual({ '3,1': 'ordered' })
  mesh.show(target, ordered)
  expect(lit(marks)).toEqual({})
})

it('also marks what a draft takes back from the target, already as it was on the deck', () => {
  const { marks } = open(deck, { changes: [{ x: 2, z: 1, long: 2, as: 'corridor' }] })
  expect(lit(marks)).toEqual({ '2,1': 'drafted', '3,1': 'drafted' })
})

it('lights the cells aimed at, walls included, over those of a refusal, and nothing on void', () => {
  const { mesh, aimed } = open(deck, { refused: [{ x: 2, z: 1, long: 3, as: 'corridor' }] })
  expect(lit(aimed)).toEqual({ '2,1': 'refused', '3,1': 'refused', '4,1': 'refused' })
  mesh.aim([{ x: 0, z: 0 }, { x: 2, z: 1 }])
  expect(lit(aimed)).toEqual({ '1,0': 'aimed', '2,0': 'aimed', '1,1': 'aimed', '2,1': 'aimed', '3,1': 'refused', '4,1': 'refused' })
  const [matrix, at] = [new Matrix4(), new Vector3()]
  const heights = Array.from({ length: 6 }, (_, i) => { aimed?.getMatrixAt(i, matrix); return at.setFromMatrixPosition(matrix).y > 0.5 })
  expect(heights.filter(Boolean)).toHaveLength(3) // on top of the hull
  mesh.aim(null)
  expect(Object.values(lit(aimed))).toEqual(['refused', 'refused', 'refused'])
})

it('writes nothing for the same plan, the same deck nor the same cells', () => {
  const { mesh, marks, aimed } = open(deck)
  const [plan, versions] = [planOf(deckOf(' HHHHH', ' HC..H', ' HHHHH')), () => [marks, aimed].map((one) => one?.instanceMatrix.version)]
  mesh.show(deck, plan)
  mesh.aim([{ x: 2, z: 1 }, { x: 3, z: 1 }])
  const before = versions()
  mesh.show(deck, plan)
  mesh.aim([{ x: 2, z: 1 }, { x: 3, z: 1 }])
  expect(versions()).toEqual(before)
})

it('marks the walls to come on their top, and those to go on the floor', () => {
  const walled = deckOf(' HHHHH', ' H.#.H', ' HHHHH')
  const scene = new Scene()
  const mesh = new PlanMesh(scene, 17)
  mesh.show(walled, planOf(deckOf(' HHHHH', ' H#.+H', ' HHHHH')))
  const marks = scene.children[0] as InstancedMesh
  const [matrix, at] = [new Matrix4(), new Vector3()]
  const heights = Array.from({ length: marks.count }, (_, i) => { marks.getMatrixAt(i, matrix); return [Math.floor(at.setFromMatrixPosition(matrix).x / CELL), at.y > 0.5] })
  expect(heights).toEqual([[2, true], [3, false], [4, false]])
})

it('marks the cells of a thing only turned, on top of it', () => {
  const thing = { kind: 'printer', at: { x: 1, z: 1 }, way: 'bow' } as const
  const rows = ['HHHHHH', ...Array.from({ length: 4 }, () => 'HTTTTH'), 'HHHHHH']
  const [built, turned]: Deck[] = [{ width: 6, depth: 6, rows, things: [thing] }, { width: 6, depth: 6, rows, things: [{ ...thing, way: 'port' }] }]
  if (!built || !turned) throw new Error('two decks')
  const scene = new Scene()
  const mesh = new PlanMesh(scene, 36)
  mesh.show(built, planOf(built))
  const marks = scene.children[0] as InstancedMesh
  expect(marks.count).toBe(0)
  mesh.show(built, planOf(turned))
  expect(marks.count).toBe(16)
  const matrix = new Matrix4()
  marks.getMatrixAt(0, matrix)
  expect(new Vector3().setFromMatrixPosition(matrix).y).toBeGreaterThan(0.6)
})
