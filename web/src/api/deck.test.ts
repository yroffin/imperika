import { expect, it } from 'vitest'
import type { Deck } from './contract'
import { rebuilt } from './deck'

const deck: Deck = { width: 5, depth: 3, rows: ['HHHHH', 'HDD.H', 'HHHHH'] }

it('joins what was built to the deck', () => {
  const after = rebuilt(deck, [{ x: 1, z: 1, long: 2, as: 'corridor' }, { x: 3, z: 1, long: 1, as: 'common' }])
  expect(after).toEqual({ ...deck, rows: ['HHHHH', 'H..CH', 'HHHHH'] })
  expect(deck.rows[1]).toBe('HDD.H') // the one of before is left as it was
})
it('is the same deck when nothing was built', () => {
  expect(rebuilt(deck, [])).toBe(deck)
})
