import { expect, it } from 'vitest'
import type { SeenCapsule, SeenPrinter, Thing } from '../api/contract'
import { clicked, type Panel, pressed, toggled } from './panel'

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
/** What a key makes of a panel, over the ship. */
const key = (panel: Panel, key: string, finger = false, trees = true) => pressed({ panel, tree: false }, key, finger, trees)
/** The same from the tree, opened over that panel. */
const inTree = (panel: Panel, key: string, finger = false) => pressed({ panel, tree: true }, key, finger, true)

it('opens and closes the stock with S, also in place of the builder, and the builder with B', () => {
  expect([null, 'course', 'builder', someone, one, 'stock'].map((panel) => key(panel as Panel, 's').panel)).toEqual(['stock', 'stock', 'stock', 'stock', 'stock', null])
  expect(key('stock', 'S', true).panel).toBeNull() // with capitals too, and whatever the pointer
  expect([null, 'stock', 'builder'].map((panel) => key(panel as Panel, 'b').panel)).toEqual(['builder', 'builder', null])
  expect(key('stock', 'b', true).panel).toBe('stock') // one does not draw with a finger
})
it('opens the tree of the technologies with G, whole, and goes back to the ship as it was', () => {
  for (const panel of [null, 'course', 'stock', someone, one, other] as Panel[]) {
    expect(key(panel, 'g')).toEqual({ panel, tree: true })
    for (const back of ['g', 'G', 'Escape']) expect(inTree(panel, back)).toEqual({ panel, tree: false })
  }
  expect(key('builder', 'g')).toEqual({ panel: null, tree: true }) // G closes the builder, as the others do
  expect(key('technologies', 'g')).toEqual({ panel: null, tree: true }) // the list is another form of the tree
  expect(key(null, 'G', true).tree).toBe(true)
})
it('goes back from the tree to the ship with B and S, and opens there what they open', () => {
  for (const panel of [null, 'stock', someone] as Panel[]) {
    expect(inTree(panel, 's')).toEqual({ panel: 'stock', tree: false }) // open, also when it was there before
    expect(inTree(panel, 'b')).toEqual({ panel: 'builder', tree: false })
    expect(toggled({ panel, tree: true }, 'course', true)).toEqual({ panel: 'course', tree: false })
  }
  expect(inTree(null, 'b', true)).toEqual({ panel: null, tree: true })
  for (const waits of ['v', 't', 'a', 'f']) expect(inTree(someone, waits)).toEqual({ panel: someone, tree: true })
})
it('opens and closes the list with G where the tree cannot be shown', () => {
  expect([null, 'course', 'builder', 'stock', someone, one, 'technologies'].map((panel) => key(panel as Panel, 'g', false, false))).toEqual([...Array.from({ length: 6 }, () => ({ panel: 'technologies', tree: false })), { panel: null, tree: false }])
  expect(clicked('technologies', null, known, away)).toBe('technologies') // a button opened it
  expect(clicked('technologies', printer, known, away)).toEqual(one)
})
it('closes any panel with Escape, and none with another key', () => {
  for (const panel of ['course', 'builder', 'stock', 'technologies', someone, one, other, null] as Panel[]) {
    expect(key(panel, 'Escape').panel).toBeNull()
    expect(key(panel, 'v').panel).toBe(panel)
  }
})
