import { expect, it } from 'vitest'
import { THING_WIDE } from '../api/contract'
import { CELL } from './deck-mesh'
import { Flight, flown, LEAVES, type Position } from './flight'
import type { Box } from './framing'

const SHIP: Box = { low: [-0.8, -2.1, -0.8], high: [22.4, 1.3, 12.8] }
/** The top of the hull and of the walls, half a capsule, from its middle to a corner when it is turned, in tiles, and its lowest point. */
const TOP = 1.05
const [SIDE, LOW] = [(THING_WIDE * CELL) / 2, 0.15]
/** The planet beside the ark is right on the left, whatever the bow: 25 degrees under the floor as the ark comes, then level with it in orbit. */
const UNDER = (25 * Math.PI) / 180
const LEFT = -Math.PI / 2
const planet = (azimuth: number, under = UNDER) => ({ x: Math.cos(under) * Math.cos(azimuth), y: -Math.sin(under), z: Math.cos(under) * Math.sin(azimuth) })
const at = (seconds: number, x: number, z: number, to = planet(2)) => {
  const into: Position = { x: 0, y: 0, z: 0, turn: 0, size: 1 }
  flown(into, seconds, x, z, to, SHIP)
  return into
}
const AZIMUTHS = Array.from({ length: 24 }, (_, i) => (i * Math.PI) / 12)
const CRADLES = [[1.5, 1.5], [10, 6], [18.5, 10.5], [3, 9]] as const

it('leaves its cradle straight up, and is on it, as it was, at the beginning', () => {
  expect(at(0, 10, 6)).toEqual({ x: -0, y: 0, z: 0, turn: expect.closeTo(0), size: 1 })
})
it('never crosses the walls nor the hull, from anywhere to anywhere', () => {
  for (const azimuth of AZIMUTHS)
    for (const under of [UNDER, 0, 0.7, 1.5, 0.05, -0.5])
      for (const [x, z] of CRADLES)
        for (let seconds = 0; seconds <= LEAVES; seconds += 0.05) {
          const p = at(seconds, x, z, planet(azimuth, under))
          const aside = Math.hypot(p.x, p.z)
          const [half, cos, sin] = [SIDE * p.size, Math.abs(Math.cos(p.turn)), Math.abs(Math.sin(p.turn))]
          const wide = half * (cos + sin)
          if (p.y + LOW * p.size > TOP) continue
          // Its pad is floor: lower than the hull, it stays over it.
          if (aside < 0.8) {
            expect(aside + wide).toBeLessThan(SIDE + 4 * CELL)
            continue
          }
          const [cx, cz] = [x + p.x, z + p.z]
          const outside = cx - wide > SHIP.high[0] || cx + wide < SHIP.low[0] || cz - wide > SHIP.high[2] || cz + wide < SHIP.low[2]
          expect(outside, `${azimuth} ${under} ${x} ${z} at ${seconds}`).toBe(true)
        }
})
it.each([[LEFT, 0], [LEFT, UNDER], [-163 * Math.PI / 180, 0.7]])('goes without a jump, farther and farther, towards the planet, and smaller until it is gone: %f, %f', (around, under) => {
  const to = planet(around, under)
  let before = at(0, 10, 6, to)
  let step = 0
  for (let seconds = 0.05; seconds <= LEAVES; seconds += 0.05) {
    const now = at(seconds, 10, 6, to)
    const far = Math.hypot(now.x - before.x, now.y - before.y, now.z - before.z)
    expect(Math.abs(far - step)).toBeLessThan(0.12)
    expect(Math.abs(now.turn - before.turn)).toBeLessThan(0.1)
    expect(now.size).toBeLessThanOrEqual(before.size)
    before = now
    step = far
  }
  expect(before.size).toBeLessThan(0.05)
  const far = Math.hypot(before.x, before.y, before.z)
  expect(far).toBeGreaterThan(80)
  expect(far).toBeLessThan(170) // it is not cut by the far end of the view
  expect((before.x * to.x + before.y * to.y + before.z * to.z) / far).toBeGreaterThan(0.95)
})
it('turns the same way with the planet a hair on each side of the left, from one image to the next', () => {
  for (let seconds = 0; seconds <= LEAVES; seconds += 0.05) {
    const [ahead, right, behind] = [1e-6, 0, -1e-6].map((hair) => at(seconds, 10, 6, planet(LEFT + hair, hair))) as [Position, Position, Position]
    for (const one of [ahead, behind]) for (const what of ['x', 'y', 'z', 'turn', 'size'] as const) expect(one[what], `${what} at ${seconds}`).toBeCloseTo(right[what], 3)
  }
  // And a few degrees more or less only turn it by as much.
  for (let hair = -10; hair <= 10; hair++) expect(at(LEAVES, 10, 6, planet(LEFT + (hair * Math.PI) / 180)).turn).toBeCloseTo(Math.PI / 2 - (hair * Math.PI) / 180)
  expect(at(LEAVES, 10, 6, { x: 0, y: -0.4, z: -0.9 }).turn).toBeCloseTo(Math.PI / 2)
})
it('has its axis on its way, whatever that is', () => {
  for (const azimuth of AZIMUTHS) {
    const { turn } = at(LEAVES, 10, 6, planet(azimuth))
    expect(Math.abs(Math.cos(turn) * Math.cos(azimuth) - Math.sin(turn) * Math.sin(azimuth))).toBeCloseTo(1)
  }
})
it('never meets another one that left at the same time', () => {
  for (const azimuth of AZIMUTHS)
    for (let seconds = 0; seconds <= LEAVES; seconds += 0.1) {
      const [one, other] = [at(seconds, 5, 6, planet(azimuth)), at(seconds, 8, 6, planet(azimuth))]
      expect(Math.hypot(8 + other.x - 5 - one.x, other.z - one.z)).toBeCloseTo(3)
    }
})

/** Where one is shown at each half second, from the ticks the server says, one a second. */
const follow = (flight: Flight, ticks: readonly (number | null)[], slides: boolean) => ticks.flatMap((tick) => {
  flight.follow(tick, slides)
  return [0.5, 0.5].map((seconds) => {
    flight.advance(seconds)
    return flight.shown
  })
})
it('slides from tick to tick, out of sight and back, and comes down when it is called back', () => {
  const flight = new Flight()
  expect(follow(flight, [0, 1, 2, 3], true)).toEqual([0, 0, 0.5, 1, 1.5, 2, 2.5, 3])
  expect(follow(flight, [4, 3, 2, 1, null], true).filter((_, i) => i % 2)).toEqual([4, 3, 2, 1, 0])
  follow(flight, Array.from({ length: 60 }, (_, i) => i), true)
  expect(flight.shown).toBe(LEAVES)
  expect(follow(flight, [11, 10, 9, 8], true)).toEqual([10, 10, 10, 10, 9.5, 9, 8.5, 8])
})
it('is there or not at once when the page opens or misses ticks', () => {
  const flight = new Flight()
  flight.follow(4, false)
  expect(flight.shown).toBe(LEAVES)
  expect(new Set(follow(flight, [5, 6, 9, 10, 11], true))).toEqual(new Set([LEAVES])) // it does not appear in the middle of the sky
  flight.follow(3, false) // on its way back
  expect(follow(flight, [2, 1], true)).toEqual([10, 10, 10, 10])
  expect(follow(flight, [null], true)).toEqual([0, 0])
})
it('is there or not at once with reduced motion', () => {
  const flight = new Flight()
  expect(follow(flight, [null, 0, 1, 2], false)).toEqual([0, 0, 10, 10, 10, 10, 10, 10])
  expect(follow(flight, [1, null], false)).toEqual([10, 10, 0, 0])
})
