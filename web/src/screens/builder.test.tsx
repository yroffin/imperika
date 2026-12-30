import { readFileSync } from 'node:fs'
import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { type Draft, type Gesture, type Paint, type SeenRefusal, type Strip, type ThingKind, ZONES } from '../api/contract'
import type { Drafted } from '../api/draft'
import type { Live } from '../api/live'
import { Builder } from './Builder'
import { buttonsOf } from './buttons.test.data'
import { Game } from './Game'
import { clearing, EMPTY_HAND, type InHand, type Tab, TABS, taken, TOOLS, toolOf, turnedTo } from './tools'

const world = vi.hoisted(() => ({ live: null as unknown }))
vi.mock('../api/live', () => ({ useLive: () => world.live }))
vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, tryStrokes: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))
vi.mock('../render/view', () => ({ View: class {} }))

const change: Strip = { x: 1, z: 1, long: 4, as: 'common' }
const stroke: Gesture = { stroke: { as: 'common', from: { x: 1, z: 1 }, to: { x: 4, z: 1 } }, mark: null, rub: null, thing: null }
const draft = (more: Partial<Draft> = {}): Draft => ({
  target: { width: 0, depth: 0, rows: [], things: [] }, changes: [change], refusal: null, marks: [], unchanged: false,
  areas: [{ place: 'dormitory', squareMetres: 6 }, { place: 'common', squareMetres: 146.25 }, { place: 'corridor', squareMetres: 152 }], ...more,
})
function page(more: Partial<Drafted> = {}, connected = true, hand: InHand = taken(EMPTY_HAND, 'common'), low = false) {
  const drafted: Drafted = { strokes: [stroke], answer: draft(), missed: null, known: true, ordering: false, failed: false, ...more }
  const nothing = () => {}
  return renderToStaticMarkup(<Builder drafted={drafted} hand={hand} connected={connected} low={low} onHand={nothing} onTurn={nothing} onUndo={nothing} onDrop={nothing} onOrder={nothing} onClose={nothing} />)
}
/** The buttons of the page, with whether each may be pressed. */
const buttons = (html: string) => new Map(buttonsOf(html))
const may = (html: string, name: string) => buttons(html).get(name)

/** The hand once a tab was opened, with its first tool or another one. */
const inTab = (tab: Tab, tool?: InHand['last'][Tab]) => (tool ? taken(turnedTo(EMPTY_HAND, tab), tool) : turnedTo(EMPTY_HAND, tab))
const ends = ['Lancer les travaux', 'Annuler', 'Abandonner']
const starts = ['Zones', 'Murs et portes', 'Équipements', 'Peinture', 'Fermer']

it.each([
  ['zones', ['Dortoir|6 m²', 'Serre', 'Infirmerie', 'Moteurs', 'Salle commune|146 m²', 'Prison'], 'Effacer|152 m²'],
  ['walls', ['Mur|Glisser une ligne', 'Porte|2 m'], 'Effacer|152 m²'],
  ['things', ['Réserve|2 × 2 m', 'Imprimante|2 × 2 m', 'Capsule|2 × 2 m'], 'Effacer|152 m²'],
  ['paint', ['Flèche|1 × 2 m', 'Ligne|1 m ou plus', 'Passage piéton|1 × 1 m ou plus', 'Atterrissage|6 × 6 m'], 'Gommer'],
] as const)('has these buttons in the tab of %s, each tool with what it has, and its first one in hand', (tab, cards, clears) => {
  const html = page({}, true, inTab(tab))
  expect([...buttons(html).keys()]).toEqual([...starts, ...cards, clears, 'Tourner|T', ...ends])
  expect(/role="tab" aria-selected="true"[^>]*>([^<]+)/.exec(html)?.[1]).toBe(TABS.find((one) => one.tab === tab)?.name)
  expect(html.match(/aria-selected="true"/g)).toHaveLength(1)
  expect(html.match(/aria-pressed="true"/g)).toHaveLength(1)
  expect(/aria-pressed="true"[^>]*>.*?<strong>([^<]+)/.exec(html)?.[1]).toBe(cards[0].split('|')[0])
  expect(html.match(/tabindex="0"/gi)).toHaveLength(1) // one stop for the keyboard: the arrows go to the others
  expect(html.split('class="body"')[1]?.match(/<img|<svg/g)?.length).toBe(cards.length + 2) // a picture for each
})
it('has all that can be drawn in its table, each once', () => {
  const [things, paints]: [Record<ThingKind, 0>, Record<Paint, 0>] = [{ reserve: 0, printer: 0, capsule: 0 }, { arrow: 0, line: 0, walkway: 0, landing: 0 }]
  expect(TOOLS.map(({ tool }) => tool).sort()).toEqual([...ZONES.filter((zone) => zone !== 'corridor'), 'wall', 'door', ...Object.keys(things), ...Object.keys(paints)].sort())
})
it('finds the last tool of a tab again, its first one at first, and never clears by itself', () => {
  let hand = EMPTY_HAND
  const go = (to: (hand: InHand) => InHand) => toolOf(hand = to(hand))
  expect(toolOf(hand)).toBe('dormitory')
  expect(go((hand) => taken(hand, 'brig'))).toBe('brig')
  expect(go((hand) => turnedTo(hand, 'paint'))).toBe('arrow')
  expect(go((hand) => taken(hand, 'landing'))).toBe('landing')
  expect(go(clearing)).toBe('rub') // only the marks
  expect(go((hand) => turnedTo(hand, 'zones'))).toBe('brig')
  expect(go(clearing)).toBe('corridor')
  expect(go((hand) => turnedTo(hand, 'walls'))).toBe('wall')
  expect(go(clearing)).toBe('corridor')
  expect(go((hand) => turnedTo(hand, 'paint'))).toBe('landing')
  expect(go((hand) => turnedTo(hand, 'things'))).toBe('reserve')
})
it('shows that one clears, with no card in hand', () => {
  for (const [tab, name] of [['things', 'Effacer'], ['paint', 'Gommer']] as const) {
    const html = page({}, true, clearing(inTab(tab)))
    expect(html.match(/aria-pressed="true"/g)).toHaveLength(1)
    expect(html).toMatch(new RegExp(`aria-pressed="true"[^>]*><svg.*?</svg><span class="tells">${name}`))
  }
  expect(page()).toContain('title="Couloir : 152 m²"')
})
it('counts the marks in their tab, orders them alone, and turns an arrow and a printer only', () => {
  const mark = { kind: 'landing', from: { x: 0, z: 0 }, to: { x: 11, z: 11 }, way: '' } as const
  const html = page({ answer: draft({ marks: [mark, mark], changes: [] }) }, true, inTab('paint'))
  expect(html).toContain('>2 marques sur 500<')
  expect(html).not.toContain('sur 32')
  expect(html).toContain('</strong> 1 trait</p>') // no cell changes
  expect(may(html, 'Lancer les travaux')).toBe(true) // only the marks change
  const hands = [inTab('paint'), inTab('things', 'printer'), inTab('things'), inTab('paint', 'line'), clearing(inTab('paint')), inTab('zones')]
  expect(hands.map((hand) => may(page({}, true, hand), 'Tourner|T'))).toEqual([true, true, false, false, false, false])
})
it('counts the things in their tab, and says why they are refused', () => {
  const thing = { kind: 'printer', at: { x: 4, z: 4 }, way: 'bow' } as const
  const refusal: SeenRefusal = { why: 'no_reserve', room: null, least: 0, strips: [] }
  const answer = draft({ target: { width: 0, depth: 0, rows: [], things: [thing] }, refusal })
  const html = page({ answer }, true, inTab('things', 'printer'))
  expect(html).toContain('>1 équipement sur 32<')
  expect(page({ answer })).not.toMatch(/sur (32|500)/) // the zones count nothing
  expect(html).toContain('<p role="status">Une imprimante ou une capsule a besoin d’une réserve à bord.</p>')
  expect(may(html, 'Lancer les travaux')).toBe(false)
})
it('tells the draft in one line, over the buttons or beside the tabs of a low window, and never twice', () => {
  const line = '<strong>Brouillon</strong> 1 trait, 4 cellules à changer</p>'
  for (const low of [false, true]) {
    const html = page({}, true, EMPTY_HAND, low)
    expect(html.split(line)).toHaveLength(2)
    expect(html.indexOf(line) < html.indexOf('</header>')).toBe(low)
  }
  expect(page({ strokes: [] })).toContain('aucun trait')
})
it('helps while there is nothing to say, in a low window until one has drawn', () => {
  const helps = (html: string) => html.includes('Glisser : dessiner.')
  expect([page(), page({}, true, EMPTY_HAND, true), page({ strokes: [] }, true, EMPTY_HAND, true)].map(helps)).toEqual([true, false, true])
  expect(helps(page({ failed: true }))).toBe(false)
})
it('has pictures of 60 KB in all at most', () => {
  const sizes = ['reserve', 'printer', 'capsule'].map((name) => readFileSync(new URL(`pictures/${name}.jpg`, import.meta.url)).length)
  expect(sizes.reduce((sum, size) => sum + size)).toBeLessThan(60_000)
})
it('orders only what is known, changes something and may be built, with the link', () => {
  const order = (html: string) => may(html, 'Lancer les travaux')
  expect(order(page())).toBe(true)
  expect([page({ known: false }), page({ answer: null }), page({ answer: draft({ changes: [], unchanged: true }) }), page({ ordering: true }), page({}, false)].map(order)).toEqual([false, false, false, false, false])
  expect(page({ answer: draft({ changes: [], unchanged: true }) })).toContain('<p role="status">Le brouillon ne change rien.</p>')
  expect(page({ strokes: [], answer: draft({ changes: [], unchanged: true }) })).toContain('<p role="status"></p>')
})
it('says why a draft is refused, and lets it be undone', () => {
  const refusal: SeenRefusal = { why: 'too_small', room: 'dormitory', least: 9, strips: [] }
  const html = page({ answer: draft({ refusal }) })
  expect(html).toContain('<p role="status">Trop petit : le dortoir a 6 m², il en faut 9.</p>')
  expect([may(html, 'Lancer les travaux'), may(html, 'Annuler'), may(html, 'Abandonner')]).toEqual([false, true, true])
})
it('says why a door did not fit, and still orders the rest', () => {
  const missed: SeenRefusal = { why: 'no_door', room: null, least: 0, strips: [] }
  const html = page({ missed })
  expect(html).toContain('<p role="status">Une porte se pose sur 2 m de mur droit, ou dans une ouverture de 2 m au plus, avec du sol des deux côtés.</p>')
  expect(may(html, 'Lancer les travaux')).toBe(true)
  const both = page({ missed, answer: draft({ refusal: { why: 'cut_off', room: null, least: 0, strips: [] } }) })
  expect(both).toContain('des deux côtés. On ne peut pas aller partout')
  expect(may(both, 'Lancer les travaux')).toBe(false)
})
it('has nothing to undo without a stroke, nor while an order leaves', () => {
  for (const html of [page({ strokes: [] }), page({ ordering: true })]) expect([may(html, 'Annuler'), may(html, 'Abandonner')]).toEqual([false, false])
})
it('draws no more past a hundred strokes, but still undoes and orders', () => {
  const html = page({ strokes: Array.from({ length: 100 }, () => stroke) })
  expect(html).toContain('100 traits au plus : lancez les travaux, ou annulez-en.')
  expect([may(html, 'Serre'), may(html, 'Effacer|152 m²'), may(html, 'Annuler'), may(html, 'Lancer les travaux')]).toEqual([false, false, true, true])
  expect(page()).not.toContain('traits au plus')
})
it('says when the order did not leave', () => {
  expect(page({ failed: true })).toContain('<p role="alert">L’ordre n’est pas parti. Réessayez.</p>')
})

const live: Live = {
  seen: {
    tick: 1, time: { day: 1, hour: 0, minute: 0 }, vigil: { guards: true, lifted: false, left: null, strength: 1 }, watched: true, system: 'hd110067', voyage: { planet: 'b', left: null },
    jump: { can: 'ready', wait: 0, to: null, open: [] }, course: { stop: 0, next: null, open: [], held: false, departs: 60, recall: 0, leaving: 'ready', wait: 0, speed: 'cruise', speeds: [] }, works: null,
  },
  deck: null, target: null, marks: [], painted: [], systems: [], speeds: [], sky: null, crew: [], printers: [], capsules: [], stock: [], lore: null, study: null, decisions: [], connected: true,
}
const game = (finger: boolean, more: Partial<Live> = {}) => {
  world.live = { ...live, ...more }
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: finger && query === '(pointer: coarse)' }))
  return renderToStaticMarkup(<Game me={{ email: 'p@example.com', admin: false }} version="dev" onRefused={() => {}} />)
}
beforeEach(() => { world.live = null })
afterEach(() => { vi.unstubAllGlobals() })

it.each(['Cap|C', 'Stock|S', 'Technologies|G'])('offers %s in the bar to all, with the link', (which) => {
  expect(may(game(false), which)).toBe(true)
  expect(may(game(true), which.split('|')[0] ?? '')).toBe(true) // a finger has no key
  expect(may(game(true, { connected: false }), which.split('|')[0] ?? '')).toBeUndefined()
})
it('offers the builder in the bar, but not to a finger', () => {
  expect([may(game(false), 'Construire|B'), may(game(true), 'Construire')]).toEqual([true, undefined])
})
