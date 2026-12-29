import { expect, it } from 'vitest'
import type { SeenPrinter } from './contract'
import { followed, oneAt } from './corners'

const printer = (x: number, left: number | null = null): SeenPrinter => ({ at: { x, z: 5 }, recipe: 'steel', held: false, studies: false, trial: false, technology: null, inputs: [], output: [], state: left === null ? 'none' : 'works', lacks: null, left })

it('joins those that came or changed, and forgets those that went', () => {
  const all = [printer(1), printer(9), printer(20)]
  const after = followed(all, [printer(9, 30), printer(40)], [{ x: 20, z: 5 }])
  expect([1, 9, 20, 40].map((x) => oneAt(after, { x, z: 5 })?.left)).toEqual([null, 30, undefined, null])
  expect(after).toHaveLength(3)
  expect(oneAt(after, { x: 1, z: 6 })).toBeUndefined()
})
it('is the same list when nothing happened to them', () => {
  const all = [printer(1)]
  expect(followed(all, [], [])).toBe(all)
})
