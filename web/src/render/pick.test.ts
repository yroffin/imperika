import { expect, it } from 'vitest'
import { nearest } from './pick'

const bodies = [
  { key: 'Anouk', foot: [100, 100], head: [100, 60] },
  { key: '7', foot: [115, 100], head: [115, 80] },
] as const

it('chooses the nearest body within reach', () => {
  expect(nearest(bodies, 103, 62, 12)).toBe('Anouk')
  expect(nearest(bodies, 110, 95, 12)).toBe('7')
  expect(nearest(bodies, 100, 40, 12)).toBeNull()
  expect(nearest([], 0, 0, 12)).toBeNull()
})
