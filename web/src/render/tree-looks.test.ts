import { expect, it } from 'vitest'
import { after, busy, idle, lore, more } from '../api/lore.test.data'
import { looksOf, spreads } from './tree-looks'

const { technologies } = lore

it('tells the states by their shapes: full, an outline, a ring that fills, or a point', () => {
  const [steel, unknown, tools, hold] = looksOf(technologies, busy)
  expect(steel).toMatchObject({ solid: 1, point: 0, ring: 0, flickers: false })
  expect(unknown).toMatchObject({ solid: 0, outline: 0, ring: 0, point: 1, flickers: true })
  expect(tools).toMatchObject({ solid: 0, outline: 1, ring: 1, filled: 3 / 16, runs: true })
  expect(hold).toMatchObject({ solid: 0, outline: 0, ring: 0, point: 1, flickers: false })
  expect(looksOf(technologies, idle)[2]).toMatchObject({ solid: 0, outline: 1, ring: 0, point: 0 }) // within reach, and not begun
  // No two states have the same shape.
  const shapes = [steel, unknown, tools, hold, looksOf(technologies, idle)[2]].map((look) => JSON.stringify([look?.solid, look?.outline, look?.ring, look?.point, look?.flickers]))
  expect(new Set(shapes).size).toBe(5)
})
it('keeps the ring while the study waits, still', () => {
  expect(looksOf(technologies, { ...busy, printers: 0 })[2]).toMatchObject({ ring: 1, filled: 3 / 16, runs: false })
  // Begun, then left for another goal, or for none.
  const left = { ...idle, printers: 2, progress: idle.progress.map((one, i) => (i === 2 ? { ...one, made: 8, left: 8 } : one)) }
  expect(looksOf(technologies, left)[2]).toMatchObject({ outline: 1, ring: 1, filled: 0.5, runs: false })
})
it('shows a software once it is found as the server tells it', () => {
  const progress = busy.progress.map((one, i) => (i === 1 ? { standing: 'known' as const, made: 0, left: 0 } : one))
  expect(looksOf(more.technologies, { ...busy, progress })[1]).toMatchObject({ solid: 1, flickers: false })
})
it('spreads the light of what becomes known to what it brings within reach', () => {
  expect(spreads(technologies, busy.progress, after.progress)).toEqual([[2, 3]]) // the tools bring the larger hold
  expect(spreads(technologies, busy.progress, busy.progress)).toEqual([])
  expect(spreads(technologies, after.progress, after.progress)).toEqual([]) // it was known already
  // Fast printing still waits for a software: nothing goes there.
  const steelOnly = busy.progress.map((one, i) => (i === 0 ? { ...one, standing: 'later' as const } : one))
  expect(spreads(technologies, steelOnly, busy.progress)).toEqual([])
})
