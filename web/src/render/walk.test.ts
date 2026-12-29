import { expect, it } from 'vitest'
import type { Cell, SeenPerson } from '../api/contract'
import { Walk } from './walk'

const cell = (x: number, z: number): Cell => ({ x, z })
const person = (at: Cell, walked: Cell[] = []): SeenPerson => ({
  who: { name: '', robot: 1 }, doing: walked.length > 0 ? 'walks' : 'stays', room: 'engines', site: null, thing: null, load: null, place: 'corridor', since: { day: 1, hour: 0, minute: 0 }, at, walked, needs: null,
})
const corner = [cell(1, 0), cell(2, 0), cell(2, 1), cell(2, 2)]

it('goes through each cell in one second, also around a corner', () => {
  const walk = new Walk(person(cell(0, 0)))
  walk.follow(person(cell(2, 2), corner))
  const passed: Cell[] = []
  for (let image = 0; image < 60; image++) {
    const before = { x: walk.x, z: walk.z }
    walk.advance(1 / 60)
    expect(Math.abs(walk.x - before.x) + Math.abs(walk.z - before.z)).toBeLessThan(0.1) // no jump
    expect(walk.z === 0 || Math.abs(walk.x - 2) < 1e-6).toBe(true) // the corner is not cut
    if (walk.cell !== passed.at(-1)) passed.push(walk.cell)
  }
  expect(passed).toEqual([cell(0, 0), ...corner])
  walk.advance(5)
  expect([walk.x, walk.z]).toEqual([2, 2]) // and stays there without news
})

it('does not jump when the news come early', () => {
  const walk = new Walk(person(cell(0, 0)))
  walk.follow(person(cell(2, 2), corner))
  walk.advance(0.875)
  expect([walk.x, walk.z]).toEqual([2, 1.5])
  walk.follow(person(cell(2, 4), [cell(2, 3), cell(2, 4)]))
  expect([walk.x, walk.z]).toEqual([2, 1.5])
  walk.advance(1)
  expect([walk.x, walk.z]).toEqual([2, 4])
})

it('is put in place when ticks were missed', () => {
  for (const news of [person(cell(9, 9)), person(cell(9, 9), [cell(9, 8), cell(9, 9)])]) {
    const walk = new Walk(person(cell(0, 0)))
    walk.follow(person(cell(2, 2), corner))
    walk.advance(0.3)
    walk.follow(news)
    expect([walk.x, walk.z]).toEqual([9, 9])
    walk.advance(1)
    expect([walk.x, walk.z]).toEqual([9, 9])
  }
})

it('faces the way it goes, turns smoothly by the shortest side, and keeps facing it', () => {
  const walk = new Walk(person(cell(0, 0)))
  expect(walk.heading).toBe(0)
  walk.follow(person(cell(-1, -1), [cell(-1, 0), cell(-1, -1)])) // towards -x, then -z
  const seen: number[] = []
  for (let image = 0; image < 120; image++) {
    const before = walk.heading
    walk.advance(1 / 60)
    seen.push(walk.heading)
    expect(Math.abs(walk.heading - before)).toBeLessThan(0.5)
  }
  expect(Math.min(...seen)).toBeCloseTo(-Math.PI)
  expect(Math.max(...seen)).toBeLessThan(0) // never by the other side
  expect(Math.cos(walk.heading)).toBeCloseTo(-1)
  walk.follow(person(cell(0, -1), [cell(0, -1)])) // from -z to +x
  walk.advance(0.01)
  expect(walk.facing).toBeCloseTo(Math.PI / 2)
  expect(walk.heading).toBeLessThan(-Math.PI) // still by the shortest side
})
it('makes two steps every 1.40 m, and none when standing', () => {
  const walk = new Walk(person(cell(0, 0)))
  walk.advance(1)
  expect(walk.pace).toBe(0)
  walk.follow(person(cell(4, 0), [cell(1, 0), cell(2, 0), cell(3, 0), cell(4, 0)]))
  walk.advance(0.35) // 1.4 cells, 70 cm
  expect(walk.stride).toBeCloseTo(Math.PI)
  for (let image = 0; image < 30; image++) walk.advance(1 / 60)
  expect(walk.pace).toBeGreaterThan(0.95)
  for (let image = 0; image < 60; image++) walk.advance(1 / 60)
  expect(walk.pace).toBe(0)
})

it('waits in place at its moment, without turning', () => {
  const walk = new Walk(person(cell(0, 0)))
  walk.follow(person(cell(2, 0), [cell(1, 0), cell(1, 0), cell(1, 0), cell(2, 0)]))
  walk.advance(0.25)
  for (let quarter = 0; quarter < 2; quarter++) {
    expect([walk.x, walk.z]).toEqual([1, 0])
    walk.advance(0.25)
  }
  expect([walk.x, walk.z]).toEqual([1, 0])
  expect(walk.facing).toBeCloseTo(Math.PI / 2)
  walk.advance(0.25)
  expect([walk.x, walk.z]).toEqual([2, 0])
})
it('never meets on the screen someone it went around', () => {
  const here = [cell(1, 0), cell(1, 1), cell(2, 1), cell(3, 1)]
  const there = [cell(3, 0), cell(2, 0), cell(1, 0), cell(0, 0)]
  const [one, other] = [new Walk(person(cell(0, 0))), new Walk(person(cell(4, 0)))]
  one.follow(person(cell(3, 1), here))
  other.follow(person(cell(0, 0), there))
  for (let image = 0; image < 60; image++) {
    one.advance(1 / 60)
    other.advance(1 / 60)
    expect(Math.hypot(one.x - other.x, one.z - other.z)).toBeGreaterThan(0.7)
  }
})

it.each(['works', 'carries'] as const)('turns towards the cell of who %s, once beside it', (active) => {
  const works = (doing: SeenPerson['doing'], walked: Cell[] = []): SeenPerson => ({ ...person(cell(1, 0), walked), doing, room: null, site: cell(1, 1) })
  const walk = new Walk(person(cell(0, 0)))
  walk.follow(works('walks', [cell(1, 0)]))
  walk.advance(0.1)
  expect(walk.facing).toBeCloseTo(Math.PI / 2) // the way they go
  walk.follow(works(active))
  for (let image = 0; image < 120; image++) walk.advance(1 / 60)
  expect([walk.facing, Math.abs(walk.heading) < 0.01]).toEqual([0, true])
  walk.follow({ ...works(active), site: cell(1, -1) }) // the next one, from the same place
  walk.advance(0.01)
  expect(walk.facing).toBeCloseTo(Math.PI)
  walk.follow({ ...person(cell(1, 0)), site: null })
  walk.advance(0.01)
  expect(walk.facing).toBeCloseTo(Math.PI) // they stay as they were
})
