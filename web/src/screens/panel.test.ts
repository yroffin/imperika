import { expect, it } from 'vitest'
import type { SeenCapsule, SeenPrinter, Thing } from '../api/contract'
import { clicked, type Panel, pressed } from './panel'

const reserve: Thing = { kind: 'reserve', at: { x: 4, z: 8 }, way: '' }
const printer: Thing = { kind: 'printer', at: { x: 20, z: 8 }, way: 'bow' }
const known: SeenPrinter[] = [{ at: { x: 20, z: 8 }, recipe: null, held: false, studies: false, trial: false, technology: null, inputs: [], output: [], state: 'none', lacks: null, left: null }]
const capsule: Thing = { kind: 'capsule', at: { x: 40, z: 8 }, way: '' }
const away: SeenCapsule[] = [{ at: { x: 40, z: 8 }, state: 'loads', stopped: false, held: false, search: 'none', searching: false, planet: 'b', left: 90, flight: 90, material: 'coal', cubes: 4, hold: 16 }]
const someone: Panel = { chosen: 'robot 7' }
const one: Panel = { printer: { x: 20, z: 8 } }
const other: Panel = { capsule: { x: 40, z: 8 } }

it.each([['nothing', null], ['the course', 'course'], ['the stock', 'stock'], ['someone', someone], ['a printer', one], ['a capsule', other]] as const)('opens what is clicked in place of %s', (_, panel) => {
  expect(clicked(panel, 'Anouk', known, away)).toEqual({ chosen: 'Anouk' })
  expect(clicked(panel, reserve, known, away)).toBe('stock') // the same as the one of the button
  expect(clicked(panel, printer, known, away)).toEqual(one)
  expect(clicked(panel, capsule, known, away)).toEqual(other) // also while it is away: its cradle is there
})
it('closes someone or a thing when nothing is clicked, not what a button opened', () => {
  expect([someone, one, other, 'course', 'stock', null].map((panel) => clicked(panel as Panel, null, known, away))).toEqual([null, null, null, 'course', 'stock', null])
})
it('opens nothing for a printer or a capsule that cannot be used yet', () => {
  expect(clicked(null, printer, [], [])).toBeNull()
  expect(clicked(someone, printer, [], [])).toBeNull()
  expect(clicked(someone, capsule, known, [])).toBeNull()
})
it('opens and closes the stock with S, also in place of the builder, and the builder with B', () => {
  expect([null, 'course', 'builder', someone, one, 'stock'].map((panel) => pressed(panel as Panel, 's', false))).toEqual(['stock', 'stock', 'stock', 'stock', 'stock', null])
  expect(pressed('stock', 'S', true)).toBeNull() // with capitals too, and whatever the pointer
  expect([null, 'stock', 'builder'].map((panel) => pressed(panel as Panel, 'b', false))).toEqual(['builder', 'builder', null])
  expect(pressed('stock', 'b', true)).toBe('stock') // one does not draw with a finger
})
it('opens and closes the technologies with G, in place of any other', () => {
  expect([null, 'course', 'builder', 'stock', someone, one, 'technologies'].map((panel) => pressed(panel as Panel, 'g', false))).toEqual([...Array.from({ length: 6 }, () => 'technologies'), null])
  expect(pressed('technologies', 'G', true)).toBeNull()
  expect(clicked('technologies', null, known, away)).toBe('technologies') // a button opened it
  expect(clicked('technologies', printer, known, away)).toEqual(one)
})
it('closes any panel with Escape, and none with another key', () => {
  for (const panel of ['course', 'builder', 'stock', 'technologies', someone, one, other, null] as Panel[]) {
    expect(pressed(panel, 'Escape', false)).toBeNull()
    expect(pressed(panel, 'v', false)).toBe(panel)
  }
})
