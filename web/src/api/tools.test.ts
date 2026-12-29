import { expect, it } from 'vitest'
import type { Mark } from './contract'
import { gestureOf, keptMarks, markOf, PLACES, sameMarks, shapeOf, turned, turns } from './tools'

const at = { x: 10, z: 20 }
const to = (wide: number, deep: number) => ({ x: at.x + wide - 1, z: at.z + deep - 1 })

it('gives each tool what it covers', () => {
  expect(PLACES.map((place) => shapeOf(place, 'bow'))).toEqual([...Array.from({ length: 6 }, () => 'rectangle'), 'line', 'cell', 'rectangle'])
  expect((['line', 'walkway', 'rub'] as const).map((tool) => shapeOf(tool, 'bow'))).toEqual(['line', 'rectangle', 'rectangle'])
  expect(shapeOf('landing', 'port')).toEqual({ wide: 12, deep: 12 })
  expect((['bow', 'starboard', 'stern', 'port'] as const).map((way) => shapeOf('arrow', way))).toEqual([{ wide: 4, deep: 2 }, { wide: 2, deep: 4 }, { wide: 4, deep: 2 }, { wide: 2, deep: 4 }])
})
it('turns an arrow by quarters, and comes back', () => {
  expect(turned('bow')).toBe('starboard')
  expect(turned(turned(turned(turned('bow'))))).toBe('bow')
})
it('places a thing whole, a printer with its way', () => {
  expect((['reserve', 'printer'] as const).map((tool) => shapeOf(tool, 'port'))).toEqual([{ wide: 4, deep: 4 }, { wide: 4, deep: 4 }])
  expect(gestureOf('reserve', 'port', at, to(4, 4))).toEqual({ stroke: null, mark: null, rub: null, thing: { kind: 'reserve', at, way: '' } })
  expect(gestureOf('printer', 'port', at, to(4, 4))?.thing).toEqual({ kind: 'printer', at, way: 'port' })
  expect((['printer', 'arrow', 'reserve', 'wall'] as const).map(turns)).toEqual([true, true, false, false])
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
