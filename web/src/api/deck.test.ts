import { expect, it } from 'vitest'
import type { Deck, Thing } from './contract'
import { differs, kept, rebuilt, same, wholeThings } from './deck'

const deck: Deck = { width: 5, depth: 3, rows: ['HHHHH', 'HDD.H', 'HHHHH'], things: [] }

it('joins what was built to the deck', () => {
  const after = rebuilt(deck, [{ x: 1, z: 1, long: 2, as: 'corridor' }, { x: 3, z: 1, long: 1, as: 'common' }], null)
  expect(after).toEqual({ ...deck, rows: ['HHHHH', 'H..CH', 'HHHHH'] })
  expect(deck.rows[1]).toBe('HDD.H') // the one of before is left as it was
})
it('is the same deck when nothing was built', () => {
  expect(rebuilt(deck, [], null)).toBe(deck)
})
it('keeps the plan it has when a welcome brings the same one again', () => {
  expect(kept(deck, { ...deck, rows: [...deck.rows] })).toBe(deck)
  const other = { ...deck, rows: ['HHHHH', 'HDDDH', 'HHHHH'] }
  expect([kept(deck, other), kept(null, other)]).toEqual([other, other])
})

const printer: Thing = { kind: 'printer', at: { x: 1, z: 1 }, way: 'bow' }
const wide = (things: readonly Thing[], ...rows: string[]): Deck => ({ width: 7, depth: 6, rows: ['HHHHHHH', ...rows, 'HHHHHHH'], things })
const whole = wide([printer], 'HTTTT.H', 'HTTTT.H', 'HTTTT.H', 'HTTTT.H')

it('follows the things as they come and go', () => {
  const begun = wide([printer], 'HTTTT.H', 'HTTTT.H', 'HTT.T.H', 'HTTTT.H')
  expect([wholeThings(whole), wholeThings(begun)]).toEqual([[printer], []]) // not one yet
  expect(rebuilt(begun, [{ x: 3, z: 3, long: 1, as: 'thing' }], null)).toEqual(whole)
  const bare = wide([], 'H.TTT.H', 'HTTTT.H', 'HTTTT.H', 'HTTTT.H')
  expect(rebuilt(bare, [{ x: 1, z: 1, long: 1, as: 'thing' }], [printer])).toEqual(whole)
  expect(rebuilt(whole, [], []).things).toEqual([])
})
it('tells a thing from another in the same place', () => {
  const turned = { ...whole, things: [{ ...printer, way: 'port' } as const] }
  expect([same(whole, turned), differs(whole, turned, 1, 1), differs(whole, turned, 5, 1)]).toEqual([false, true, false])
  expect([same(whole, structuredClone(whole)), differs(whole, structuredClone(whole), 1, 1)]).toEqual([true, false])
  expect(kept(whole, turned)).toBe(turned)
})
