import { expect, it } from 'vitest'
import { type Direction, MOST_PLANETS, type SeenSky } from '../api/contract'
import { Drift, NUMBERS, RESTS } from './drift'

const direction = (angle: number): Direction => ({ x: Math.cos(angle), y: 0, z: Math.sin(angle) })
const sky = (bow: number, bound: number, at: number): SeenSky => ({
  system: 'hd110067', bow, bound, star: { at: direction(at), radius: 0.02, far: 0.1 },
  planets: (['b', 'c', 'd', 'e', 'f', 'g'] as const).map((planet, i) => ({ planet, body: { at: direction(at + i), radius: 0.01 * i, far: 0.2 }, light: direction(i) })),
})
const angleOf = (drift: Drift, body: number) => Math.atan2(drift.shown[body * NUMBERS + 2] ?? NaN, drift.shown[body * NUMBERS] ?? NaN)

it('puts all in place at first, then slides from one tick to the next', () => {
  const drift = new Drift()
  drift.follow(10, sky(0, 1, 0), false)
  expect([drift.bow, angleOf(drift, 0)]).toEqual([0, 0])
  drift.follow(11, sky(0.2, 1, 0.1), false)
  expect(drift.bow).toBe(0)
  drift.advance(0.5)
  expect(drift.bow).toBeCloseTo(0.1)
  expect(angleOf(drift, 0)).toBeCloseTo(0.05)
  expect(angleOf(drift, 2)).toBeCloseTo(1.05)
  drift.advance(3) // it never goes farther than what the server said
  expect(drift.bow).toBeCloseTo(0.2)
  expect(angleOf(drift, 0)).toBeCloseTo(0.1)
})
it('turns the short way', () => {
  const drift = new Drift()
  drift.follow(1, sky(3.1, 3.1, 0), false)
  drift.follow(2, sky(-3.1, -3.1, 0), false)
  drift.advance(0.5)
  expect(drift.bow).toBeCloseTo(Math.PI)
})
it('puts all in place after missed ticks', () => {
  const drift = new Drift()
  drift.follow(1, sky(0, 0, 0), false)
  drift.follow(9, sky(1, 1, 0.5), false)
  expect([drift.bow, angleOf(drift, 0)]).toEqual([1, expect.closeTo(0.5)])
})
it('puts all in place in another system, even at the next tick', () => {
  const drift = new Drift()
  expect(drift.system).toBeNull()
  drift.follow(1, sky(0, 0, 0), false)
  const other = sky(1, 1, 0.5)
  drift.follow(2, { ...other, system: 'hd136352', planets: other.planets.slice(0, 3) }, false)
  expect([drift.system, drift.bow, angleOf(drift, 0)]).toEqual(['hd136352', 1, expect.closeTo(0.5)])
})
it('has room for as many planets as a system may have', () => {
  const drift = new Drift()
  drift.follow(1, { ...sky(0, 0, 0), planets: Array.from({ length: MOST_PLANETS }, (_, i) => ({ planet: `p${i}`, body: { at: direction(i / 10), radius: 0.01, far: 0.2 }, light: direction(0) })) }, false)
  expect(angleOf(drift, MOST_PLANETS)).toBeCloseTo((MOST_PLANETS - 1) / 10)
})
it('turns at once with reduced motion', () => {
  const drift = new Drift()
  drift.follow(1, sky(0, 0, 0), true)
  drift.follow(2, sky(0.01, 2, 0.1), true)
  expect([drift.bow, angleOf(drift, 0)]).toEqual([2, expect.closeTo(0.1)])
})
it('beside a planet with reduced motion, puts all in place once per minute, bow and bodies together', () => {
  const drift = new Drift()
  const around = (tick: number) => { drift.follow(tick, sky(-tick / 100, -tick / 100, tick / 100), true, true); drift.advance(1); return [drift.bow, angleOf(drift, 0)] }
  const at = (tick: number) => [expect.closeTo(-tick / 100), expect.closeTo(tick / 100)]
  expect(around(7)).toEqual(at(7)) // the page opens
  for (let tick = 8; tick < 7 + RESTS; tick++) expect(around(tick)).toEqual(at(7))
  expect(RESTS).toBe(60) // a tick is a second
  for (let tick = 67; tick < 127; tick++) expect(around(tick)).toEqual(at(67))
  expect(around(127)).toEqual(at(127))
  for (const tick of [129, 132, 170, 186]) expect(around(tick)).toEqual(at(127)) // a slow page misses some ticks
  expect(around(188)).toEqual(at(188))
  expect(around(300)).toEqual(at(300)) // it comes back
  expect(around(3)).toEqual(at(3)) // from another world
})
it('puts all in place at once at an arrival and at a departure with reduced motion', () => {
  const drift = new Drift()
  const goes = (tick: number, beside: boolean, bow = tick / 100, bound = bow) => { drift.follow(tick, sky(bow, bound, tick / 100), true, beside); return [drift.bow, angleOf(drift, 0)] }
  const at = (tick: number, bow = tick / 100) => [expect.closeTo(bow), expect.closeTo(tick / 100)]
  for (const tick of [1, 2, 3]) expect(goes(tick, false)).toEqual(at(tick)) // on the way, at each tick
  expect(goes(4, true)).toEqual(at(4))
  expect(goes(5, true)).toEqual(at(4))
  expect(goes(6, false, 0.06, 1)).toEqual(at(6, 1)) // and the bow at the end of its turn
  expect(goes(7, false, 0.1, 1)).toEqual(at(7, 1))
})
it('slides around a planet without reduced motion, and stops at once when it is asked for', () => {
  const drift = new Drift()
  for (let tick = 0; tick < 5; tick++) {
    drift.follow(tick, sky(tick / 100, tick / 100, 0), false, true)
    drift.advance(0.5)
  }
  expect(drift.bow).toBeCloseTo(0.035)
  drift.advance(0.5)
  for (let tick = 5; tick < 20; tick++) {
    drift.follow(tick, sky(tick / 100, tick / 100, 0), true, true)
    drift.advance(1)
  }
  expect(drift.bow).toBeCloseTo(0.04)
})
it('keeps the same numbers for ever', () => {
  const drift = new Drift()
  const { shown } = drift
  for (let tick = 0; tick < 5; tick++) {
    drift.follow(tick, sky(0, 0, tick / 10), false)
    drift.advance(0.4)
  }
  expect(drift.shown).toBe(shown)
})
