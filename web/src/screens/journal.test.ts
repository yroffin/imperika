import { expect, it } from 'vitest'
import type { Told } from '../api/contract'
import { join, shown } from './journal'

const event = (seq: number): Told => ({ seq, time: { day: seq, hour: 0, minute: 0 }, kind: 'day_began', why: 'time', by: '', choice: null, who: null, planet: null, system: null, speed: null, cells: null, added: null, rubbed: null, at: null, recipe: null, material: null, cubes: null, software: null, technology: null, file: null })

it('joins the journal and the news without holes nor doubles', () => {
  expect(join([event(3), event(2)], [event(3), event(4)]).map((e) => e.seq)).toEqual([4, 3, 2])
  expect(join([event(3)], [event(2), event(1)]).map((e) => e.seq)).toEqual([3, 2, 1])
})
it('shows the choices only when asked for', () => {
  const choice: Told = { ...event(2), kind: 'room_chosen', choice: { who: { name: '', robot: 7 }, room: 'engines' } }
  const work: Told = { ...event(1), kind: 'work_taken', who: { name: '', robot: 7 } }
  const cube: Told = { ...work, seq: 0, kind: 'carrying_taken' }
  expect(shown([event(3), choice, work, cube], false)).toEqual([event(3)])
  expect(shown([event(3), choice, work, cube], true)).toEqual([event(3), choice, work, cube])
})
