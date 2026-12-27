import { expect, it } from 'vitest'
import type { SeenPerson } from './contract'
import { follow } from './crew'

const person = (name: string, robot: number, walking = false): SeenPerson => ({
  who: { name, robot }, walking, room: 'engines', place: 'engines', since: { day: 1, hour: 0, minute: 0 }, at: { x: robot, z: 0 }, walked: [],
})

it('changes only those in the news, and keeps the order', () => {
  const crew = [person('Anouk', 0), person('', 1), person('', 2)]
  expect(follow(crew, [person('', 1, true)])).toEqual([crew[0], person('', 1, true), crew[2]])
  expect(follow(crew, [])).toBe(crew)
})
