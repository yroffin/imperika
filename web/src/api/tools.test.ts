import { expect, it } from 'vitest'
import { type Mark, ZONES } from './contract'
import { berthAt, berths, gestureOf, keptMarks, markOf, sameMarks, shapeOf, turned, turns } from './tools'

const at = { x: 10, z: 20 }
const to = (wide: number, deep: number) => ({ x: at.x + wide - 1, z: at.z + deep - 1 })

it('gives each tool what it covers', () => {
  expect(([...ZONES.filter((zone) => zone !== 'corridor'), 'wall', 'door', 'corridor'] as const).map((place) => shapeOf(place, 'bow'))).toEqual([...Array.from({ length: 6 }, () => 'rectangle'), 'line', 'cell', 'rectangle'])
  expect((['line', 'walkway', 'rub'] as const).map((tool) => shapeOf(tool, 'bow'))).toEqual(['line', 'rectangle', 'rectangle'])
  expect(shapeOf('landing', 'port')).toEqual({ wide: 12, deep: 12 })
  expect((['bow', 'starboard', 'stern', 'port'] as const).map((way) => shapeOf('arrow', way))).toEqual([{ wide: 4, deep: 2 }, { wide: 2, deep: 4 }, { wide: 4, deep: 2 }, { wide: 2, deep: 4 }])
})
it('turns an arrow by quarters, and comes back', () => {
  expect(turned('bow')).toBe('starboard')
  expect(turned(turned(turned(turned('bow'))))).toBe('bow')
})
it('places a thing whole, a printer with its way', () => {
  expect((['reserve', 'printer', 'capsule'] as const).map((tool) => shapeOf(tool, 'port'))).toEqual([{ wide: 4, deep: 4 }, { wide: 4, deep: 4 }, { wide: 4, deep: 4 }])
  expect(gestureOf('reserve', 'port', at, to(4, 4))).toEqual({ stroke: null, mark: null, rub: null, thing: { kind: 'reserve', at, way: '' } })
  expect(gestureOf('printer', 'port', at, to(4, 4))?.thing).toEqual({ kind: 'printer', at, way: 'port' })
  expect((['printer', 'arrow', 'reserve', 'capsule', 'wall'] as const).map(turns)).toEqual([true, true, false, false, false])
  expect(gestureOf('capsule', 'port', at, to(4, 4))?.thing).toEqual({ kind: 'capsule', at, way: '' })
})
it('finds the middle of the landing pads that have no capsule, and the one under the pointer', () => {
  const pad = (x: number, z: number): Mark => ({ kind: 'landing', from: { x, z }, to: { x: x + 11, z: z + 11 }, way: '' })
  const marks: Mark[] = [pad(0, 0), pad(20, 10), pad(28, 10), { kind: 'line', from: at, to: to(3, 1), way: '' }]
  const all = berths('capsule', [{ kind: 'capsule', at: { x: 4, z: 4 }, way: '' }, { kind: 'reserve', at: { x: 40, z: 4 }, way: '' }], marks)
  expect(all).toEqual([{ x: 24, z: 14 }, { x: 32, z: 14 }])
  expect([berths('reserve', [], marks), berths('landing', [], marks)]).toEqual([[], []])
  const under = (x: number, z: number) => berthAt(all, { x, z })
  expect([under(20, 10), under(27, 21), under(39, 21)]).toEqual([all[0], all[0], all[1]])
  expect(under(29, 12)).toBe(all[1]) // on both: the one on top
  expect([under(19, 10), under(40, 21), under(24, 22), under(24, 9)]).toEqual([undefined, undefined, undefined, undefined])
})
it('draws one thing at a time, and nothing for a line or a walkway too short', () => {
  expect(gestureOf('wall', 'bow', at, to(3, 1))).toEqual({ stroke: { as: 'wall', from: at, to: to(3, 1) }, mark: null, rub: null, thing: null })
  expect(gestureOf('rub', 'bow', at, at)).toEqual({ stroke: null, mark: null, rub: { from: at, to: at }, thing: null })
  expect(gestureOf('arrow', 'stern', at, to(4, 2))).toEqual({ stroke: null, mark: { kind: 'arrow', from: at, to: to(4, 2), way: 'stern' }, rub: null, thing: null })
  expect(markOf('line', 'stern', at, to(1, 2))?.way).toBe('') // only an arrow has one
  expect([gestureOf('line', 'bow', at, at), gestureOf('walkway', 'bow', at, to(8, 1)), markOf('common', 'bow', at, at)]).toEqual([null, null, null])
  expect(gestureOf('walkway', 'bow', at, to(2, 2))?.mark?.kind).toBe('walkway')
})
it('keeps the list there was when nothing changes', () => {
  const list: readonly Mark[] = [{ kind: 'line', from: at, to: to(3, 1), way: '' }, { kind: 'arrow', from: at, to: to(4, 2), way: 'bow' }]
  const copy = structuredClone(list)
  expect(keptMarks(list, copy)).toBe(list)
  expect(sameMarks(list, [...copy].reverse())).toBe(false)
  expect(sameMarks(list, copy.slice(1))).toBe(false)
  expect(sameMarks(list, copy.map((mark) => (mark.way ? { ...mark, way: 'stern' } : mark)))).toBe(false)
})
