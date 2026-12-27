import { expect, it } from 'vitest'
import type { Cell, SeenPerson } from '../api/contract'
import { Walk } from './walk'

const cell = (x: number, z: number): Cell => ({ x, z })
const person = (at: Cell, walked: Cell[] = []): SeenPerson => ({
  who: { name: '', robot: 1 }, walking: walked.length > 0, room: 'engines', place: 'corridor', since: { day: 1, hour: 0, minute: 0 }, at, walked,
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
