import { expect, it } from 'vitest'
import type { SeenCapsule, SeenPrinter, Thing, Undecided } from '../api/contract'
import { ENTRIES, entriesFor, VIEWS } from './entries'
import { clicked, decided, listed, type Panel, pressed, toggled } from './panel'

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

it('has each entry once, with a key of its own that the view does not use', () => {
  expect(ENTRIES.map(({ opens, key }) => [opens, key])).toEqual([['builder', 'b'], ['course', 'c'], ['stock', 's'], ['technologies', 'g']])
  const keys = [...ENTRIES, ...VIEWS].map(({ key }) => key)
  expect(new Set([...keys, 't', 'f']).size).toBe(keys.length + 2)
  expect(entriesFor(true).map(({ opens }) => opens)).toEqual(['course', 'stock', 'technologies'])
})
it.each(ENTRIES.filter(({ opens }) => opens !== 'technologies').flatMap((entry) => [false, true].map((finger) => ({ ...entry, there: entry.finger || !finger, finger }))))('opens $opens with $key, in place of any other, and closes it with the same key: a finger, $finger', ({ opens, key: letter, there, finger }) => {
  const all: Panel[] = [null, 'course', 'builder', 'stock', 'technologies', 'menu', someone, one, other]
  for (const panel of all) for (const pressing of [letter, letter.toUpperCase()]) {
    expect(key(panel, pressing, finger)).toEqual({ panel: !there ? panel : panel === opens ? null : opens, tree: false })
    expect(inTree(panel, pressing, finger)).toEqual(there ? { panel: opens, tree: false } : { panel, tree: true }) // open, also when it was there before
  }
  // Its button does the same.
  for (const panel of all) {
    expect(toggled({ panel, tree: false }, opens, true)).toEqual({ panel: panel === opens ? null : opens, tree: false })
    expect(toggled({ panel, tree: true }, opens, true)).toEqual({ panel: opens, tree: false })
  }
})
it('goes from any entry to any other in one move', () => {
  for (const { opens: from } of ENTRIES) for (const { opens: to, key: letter } of ENTRIES) {
    if (from === to) continue
    const on = toggled({ panel: null, tree: false }, from, true)
    expect(toggled(on, to, true)).toEqual({ panel: to === 'technologies' ? (from === 'builder' ? null : from) : to, tree: to === 'technologies' })
    expect(pressed(on, letter, false, true)).toEqual(toggled(on, to, true))
  }
})
it('opens the menu by its button in place of any panel, and closes it', () => {
  for (const panel of [null, 'stock', someone] as Panel[]) for (const tree of [false, true]) expect(toggled({ panel, tree }, 'menu', true)).toEqual({ panel: 'menu', tree: false })
  expect(toggled({ panel: 'menu', tree: false }, 'menu', true).panel).toBeNull()
  expect(key('menu', 'g')).toEqual({ panel: null, tree: true }) // it does not wait behind the tree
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
it('does nothing in the tree with the keys that are not of an entry', () => {
  for (const waits of ['v', 't', 'a', 'f']) expect(inTree(someone, waits)).toEqual({ panel: someone, tree: true })
})
it('opens and closes the list with G where the tree cannot be shown', () => {
  expect([null, 'course', 'builder', 'stock', someone, one, 'technologies'].map((panel) => key(panel as Panel, 'g', false, false))).toEqual([...Array.from({ length: 6 }, () => ({ panel: 'technologies', tree: false })), { panel: null, tree: false }])
  expect(clicked('technologies', null, known, away)).toBe('technologies') // a button opened it
  expect(clicked('technologies', printer, known, away)).toEqual(one)
})
it('closes any panel with Escape, and none with another key', () => {
  for (const panel of ['course', 'builder', 'stock', 'technologies', 'menu', someone, one, other, null] as Panel[]) {
    expect(key(panel, 'Escape').panel).toBeNull()
    expect(key(panel, 'v').panel).toBe(panel)
  }
})
it('has what is to be decided with the ship alone, someone, a thing and the stock, and not with what needs its place', () => {
  expect([null, 'deciding', 'stock', someone, one, other].map((panel) => listed(panel as Panel))).toEqual(Array.from({ length: 6 }, () => true))
  expect(['builder', 'course', 'technologies', 'menu'].map((panel) => listed(panel as Panel))).toEqual([false, false, false, false])
})
it('opens from each line where its choice is made', () => {
  const at = { x: 20, z: 8 }
  const opens = (kind: Undecided, panel: Panel, trees = true) => decided({ panel, tree: false }, { kind, at: kind === 'search' || kind === 'recipe' ? at : null }, trees)
  for (const panel of [null, 'deciding', 'stock', someone, other] as Panel[]) {
    expect(opens('course', panel)).toEqual({ panel: 'course', tree: false })
    expect(opens('search', panel)).toEqual({ panel: { capsule: at }, tree: false })
    expect(opens('recipe', panel)).toEqual({ panel: { printer: at }, tree: false })
    for (const kind of ['goal', 'study'] as const) {
      expect(opens(kind, panel)).toEqual({ panel: panel === 'deciding' ? null : panel, tree: true })
      expect(opens(kind, panel, false)).toEqual({ panel: 'technologies', tree: false })
    }
  }
})
it('opens the list from its button in place of any panel, and closes it as the others', () => {
  for (const panel of [null, 'stock', someone, one] as Panel[]) expect(toggled({ panel, tree: false }, 'deciding', false).panel).toBe('deciding')
  expect(toggled({ panel: 'deciding', tree: false }, 'deciding', false).panel).toBeNull()
  expect(key('deciding', 'Escape').panel).toBeNull()
  expect(clicked('deciding', 'Anouk', known, away)).toEqual({ chosen: 'Anouk' })
})
