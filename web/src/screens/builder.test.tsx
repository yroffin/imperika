import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Draft, Gesture, SeenRefusal, Strip } from '../api/contract'
import type { Drafted } from '../api/draft'
import type { Live } from '../api/live'
import type { Tool } from '../api/tools'
import { t } from '../i18n'
import { Builder } from './Builder'
import { Game } from './Game'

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
function page(more: Partial<Drafted> = {}, connected = true, tool: Tool = 'common') {
  const drafted: Drafted = { strokes: [stroke], answer: draft(), missed: null, known: true, ordering: false, failed: false, ...more }
  const nothing = () => {}
  return renderToStaticMarkup(<Builder drafted={drafted} tool={tool} connected={connected} onTool={nothing} onTurn={nothing} onUndo={nothing} onDrop={nothing} onOrder={nothing} onClose={nothing} />)
}
/** The buttons of the page, with whether each may be pressed. */
const buttons = (html: string) => new Map([...html.matchAll(/<button([^>]*)>(.*?)<\/button>/g)].map(([, how = '', inside = '']) => [inside.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, ''), !how.includes('disabled')]))
const may = (html: string, name: string) => buttons(html).get(name)

it('shows each tool with what it has, and the one chosen', () => {
  const html = page()
  expect([...buttons(html).keys()]).toEqual(['Fermer', 'Dortoir|6 m²', 'Serre', 'Infirmerie', 'Moteurs', 'Salle commune|146 m²', 'Prison', 'Mur', 'Porte', 'Effacer|Couloir : 152 m²', 'Réserve|2 × 2 m', 'Imprimante|2 × 2 m', 'Capsule|2 × 2 m', 'Flèche|1 × 2 m', 'Ligne|1 m ou plus', 'Passage piéton|1 × 1 m ou plus', 'Atterrissage|6 × 6 m', 'Gommer', 'Tourner (T)', 'Lancer les travaux', 'Annuler le dernier trait', 'Abandonner le brouillon'])
  expect(html.match(/aria-pressed="true"[^>]*>.*?Salle commune/)).not.toBeNull()
  expect(html.match(/aria-pressed="true"/g)).toHaveLength(1)
})
it('paints and rubs out, counts the marks, and turns an arrow and a printer only', () => {
  const mark = { kind: 'landing', from: { x: 0, z: 0 }, to: { x: 11, z: 11 }, way: '' } as const
  const html = page({ answer: draft({ marks: [mark, mark], changes: [] }) }, true, 'arrow')
  expect(html).toMatch(/Peinture au sol<span[^>]*>2 marques sur 500</)
  expect(html.match(/aria-pressed="true"[^>]*>.*?Flèche/)).not.toBeNull()
  expect(may(html, 'Lancer les travaux')).toBe(true) // only the marks change
  expect((['arrow', 'printer', 'reserve', 'line', 'rub', 'common'] as const).map((tool) => may(page({}, true, tool), 'Tourner (T)'))).toEqual([true, true, false, false, false, false])
})
it('counts the things, and says why they are refused', () => {
  const thing = { kind: 'printer', at: { x: 4, z: 4 }, way: 'bow' } as const
  const refusal: SeenRefusal = { why: 'no_reserve', room: null, least: 0, strips: [] }
  const html = page({ answer: draft({ target: { width: 0, depth: 0, rows: [], things: [thing] }, refusal }) }, true, 'printer')
  expect(html).toMatch(/Équipements<span[^>]*>1 équipement sur 32</)
  expect(html).toContain('<p role="status">Une imprimante ou une capsule a besoin d’une réserve à bord.</p>')
  expect(may(html, 'Lancer les travaux')).toBe(false)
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
  expect([may(html, 'Lancer les travaux'), may(html, 'Annuler le dernier trait'), may(html, 'Abandonner le brouillon')]).toEqual([false, true, true])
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
  for (const html of [page({ strokes: [] }), page({ ordering: true })]) expect([may(html, 'Annuler le dernier trait'), may(html, 'Abandonner le brouillon')]).toEqual([false, false])
})
it('draws no more past a hundred strokes, but still undoes and orders', () => {
  const html = page({ strokes: Array.from({ length: 100 }, () => stroke) })
  expect(html).toContain('100 traits au plus : lancez les travaux, ou annulez-en.')
  expect([may(html, 'Serre'), may(html, 'Effacer|Couloir : 152 m²'), may(html, 'Annuler le dernier trait'), may(html, 'Lancer les travaux')]).toEqual([false, false, true, true])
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
  deck: null, target: null, marks: [], painted: [], systems: [], speeds: [], sky: null, crew: [], printers: [], capsules: [], stock: [], lore: null, study: null, connected: true,
}
const game = (finger: boolean, more: Partial<Live> = {}) => {
  world.live = { ...live, ...more }
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: finger && query === '(pointer: coarse)' }))
  return renderToStaticMarkup(<Game me={{ email: 'p@example.com', admin: false }} version="dev" onRefused={() => {}} />)
}
beforeEach(() => { world.live = null })
afterEach(() => { vi.unstubAllGlobals() })

it.each(['Stock', 'Technologies'])('offers %s in the top panel to all, with the link', (which) => {
  expect([game(false), game(true)].map((html) => may(html, which))).toEqual([true, true])
  expect(may(game(true, { connected: false }), which)).toBeUndefined()
})
it('offers the builder in the top panel, but not to a finger', () => {
  const [mouse, finger] = [game(false), game(true)]
  expect([may(mouse, t.builder.open), mouse.includes('B : aménager. S : stock. G : technologies.')]).toEqual([true, true])
  expect([may(finger, t.builder.open), finger.includes('B : aménager'), /S : stock|G : technologies/.test(finger)]).toEqual([undefined, false, false]) // nor any key
})
