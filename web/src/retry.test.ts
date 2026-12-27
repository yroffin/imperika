import { expect, it } from 'vitest'
import { waitAfter } from './retry'

it('waits twice as long after each failure, and 15 seconds at most', () => {
  expect([1, 2, 3, 4, 5, 6, 50].map(waitAfter)).toEqual([1000, 2000, 4000, 8000, 15_000, 15_000, 15_000])
})
