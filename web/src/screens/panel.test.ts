import { expect, it } from 'vitest'
import type { SeenPrinter, Thing } from '../api/contract'
import { clicked, type Panel, pressed } from './panel'

const reserve: Thing = { kind: 'reserve', at: { x: 4, z: 8 }, way: '' }
const printer: Thing = { kind: 'printer', at: { x: 20, z: 8 }, way: 'bow' }
const known: SeenPrinter[] = [{ at: { x: 20, z: 8 }, recipe: null, held: false, inputs: [], output: [], state: 'none', lacks: null, left: null }]
const someone: Panel = { chosen: 'robot 7' }
const one: Panel = { printer: { x: 20, z: 8 } }

it.each([['nothing', null], ['the course', 'course'], ['the stock', 'stock'], ['someone', someone], ['a printer', one]] as const)('opens what is clicked in place of %s', (_, panel) => {
  expect(clicked(panel, 'Anouk', known)).toEqual({ chosen: 'Anouk' })
  expect(clicked(panel, reserve, known)).toBe('stock') // the same as the one of the button
  expect(clicked(panel, printer, known)).toEqual(one)
})
it('closes someone or a printer when nothing is clicked, not what a button opened', () => {
  expect([someone, one, 'course', 'stock', null].map((panel) => clicked(panel as Panel, null, known))).toEqual([null, null, 'course', 'stock', null])
})
it('opens nothing for a printer that cannot be used yet', () => {
  expect(clicked(null, printer, [])).toBeNull()
  expect(clicked(someone, printer, [])).toBeNull()
})
it('opens and closes the stock with S, also in place of the builder, and the builder with B', () => {
  expect([null, 'course', 'builder', someone, one, 'stock'].map((panel) => pressed(panel as Panel, 's', false))).toEqual(['stock', 'stock', 'stock', 'stock', 'stock', null])
  expect(pressed('stock', 'S', true)).toBeNull() // with capitals too, and whatever the pointer
  expect([null, 'stock', 'builder'].map((panel) => pressed(panel as Panel, 'b', false))).toEqual(['builder', 'builder', null])
  expect(pressed('stock', 'b', true)).toBe('stock') // one does not draw with a finger
})
it('closes any panel with Escape, and none with another key', () => {
  for (const panel of ['course', 'builder', 'stock', someone, one, null] as Panel[]) {
    expect(pressed(panel, 'Escape', false)).toBeNull()
    expect(pressed(panel, 'v', false)).toBe(panel)
  }
})
