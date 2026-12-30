import { expect, it } from 'vitest'
import { type Body, nearest } from './pick'

const bodies: readonly Body[] = [
  { key: 'Anouk', foot: [100, 100], head: [100, 60], radius: 3, away: 20 },
  { key: '7', foot: [115, 100], head: [115, 80], radius: 3, away: 20 },
]

it('chooses the nearest body within reach', () => {
  expect(nearest(bodies, 103, 62, 12)).toBe('Anouk')
  expect(nearest(bodies, 110, 95, 12)).toBe('7')
  expect(nearest(bodies, 100, 40, 12)).toBeNull()
  expect(nearest([], 0, 0, 12)).toBeNull()
})
it('chooses the one in front when they are large and overlap', () => {
  const near: Body = { key: 'Hiro', foot: [130, 300], head: [130, 0], radius: 40, away: 3 }
  expect(nearest([...bodies, near], 114, 90, 12)).toBe('Hiro')
  expect(nearest([near, ...bodies], 114, 90, 12)).toBe('Hiro')
  expect(nearest([near], 165, 90, 12)).toBe('Hiro') // on the body, out of reach of its middle
})
