import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'
import type { SeenPerson } from './contract'
import { follow, SUITS, suitOf } from './crew'

const person = (name: string, robot: number, walking = false): SeenPerson => ({
  who: { name, robot }, doing: walking ? 'walks' : 'stays', room: 'engines', site: null, thing: null, load: null, place: 'engines', since: { day: 1, hour: 0, minute: 0 }, at: { x: robot, z: 0 }, walked: [], needs: null,
})

it('changes only those in the news, and keeps the order', () => {
  const crew = [person('Anouk', 0), person('', 1), person('', 2)]
  expect(follow(crew, [person('', 1, true)])).toEqual([crew[0], person('', 1, true), crew[2]])
  expect(follow(crew, [])).toBe(crew)
})
it('gives each human a suit of their own, and none to the robots', () => {
  const names = Array.from({ length: SUITS }, (_, i) => `human ${i}`)
  const crew = [person('', 1), ...names.map((name) => person(name, 0))]
  expect(names.map((name) => suitOf(crew, { name, robot: 0 }))).toEqual(names.map((_, i) => i + 1))
  expect(suitOf(crew, { name: '', robot: 1 })).toBeNull()
  const theme = readFileSync(`${import.meta.dirname}/../theme.css`, 'utf8')
  const colours = [...theme.matchAll(/--color-suit-(\d+): (\S+);/g)]
  expect(colours.map(([, number]) => Number(number))).toEqual(names.map((_, i) => i + 1))
  expect(new Set(colours.map(([, , colour]) => colour)).size).toBe(SUITS)
})
