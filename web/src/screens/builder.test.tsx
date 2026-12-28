import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Draft, SeenRefusal, Strip, Stroke } from '../api/contract'
import type { Drafted } from '../api/draft'
import type { Live } from '../api/live'
import { t } from '../i18n'
import { Builder } from './Builder'
import { Game } from './Game'

const world = vi.hoisted(() => ({ live: null as unknown }))
vi.mock('../api/live', () => ({ useLive: () => world.live }))
vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, tryStrokes: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))
vi.mock('../render/view', () => ({ View: class {} }))

const change: Strip = { x: 1, z: 1, long: 4, as: 'common' }
const stroke: Stroke = { as: 'common', from: { x: 1, z: 1 }, to: { x: 4, z: 1 } }
const draft = (more: Partial<Draft> = {}): Draft => ({
  target: { width: 0, depth: 0, rows: [] }, changes: [change], refusal: null,
  areas: [{ place: 'dormitory', squareMetres: 6 }, { place: 'common', squareMetres: 146.25 }, { place: 'corridor', squareMetres: 152 }], ...more,
})
function page(more: Partial<Drafted> = {}, connected = true) {
  const drafted: Drafted = { strokes: [stroke], answer: draft(), missed: null, known: true, ordering: false, failed: false, ...more }
  const nothing = () => {}
  return renderToStaticMarkup(<Builder drafted={drafted} tool="common" connected={connected} onTool={nothing} onUndo={nothing} onDrop={nothing} onOrder={nothing} onClose={nothing} />)
}
/** The buttons of the page, with whether each may be pressed. */
const buttons = (html: string) => new Map([...html.matchAll(/<button([^>]*)>(.*?)<\/button>/g)].map(([, how = '', inside = '']) => [inside.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, ''), !how.includes('disabled')]))
const may = (html: string, name: string) => buttons(html).get(name)

it('shows each tool with what it has, and the one chosen', () => {
  const html = page()
  expect([...buttons(html).keys()]).toEqual(['Fermer', 'Dortoir|6 m²', 'Serre', 'Infirmerie', 'Machines', 'Salle commune|146 m²', 'Prison', 'Mur', 'Porte', 'Effacer|Couloir : 152 m²', 'Lancer les travaux', 'Annuler le dernier trait', 'Abandonner le brouillon'])
  expect(html.match(/aria-pressed="true"[^>]*>.*?Salle commune/)).not.toBeNull()
  expect(html.match(/aria-pressed="true"/g)).toHaveLength(1)
})
it('orders only what is known, changes something and may be built, with the link', () => {
  const order = (html: string) => may(html, 'Lancer les travaux')
  expect(order(page())).toBe(true)
  expect([page({ known: false }), page({ answer: null }), page({ answer: draft({ changes: [] }) }), page({ ordering: true }), page({}, false)].map(order)).toEqual([false, false, false, false, false])
  expect(page({ answer: draft({ changes: [] }) })).toContain('<p role="status">Le brouillon ne change rien.</p>')
  expect(page({ strokes: [], answer: draft({ changes: [] }) })).toContain('<p role="status"></p>')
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
    jump: { can: 'ready', wait: 0, to: null, open: [] }, course: { stop: 0, next: null, open: [], held: false, departs: 60, leaving: 'ready', wait: 0, speed: 'cruise', speeds: [] }, works: null,
  },
  deck: null, target: null, systems: [], speeds: [], sky: null, crew: [], connected: true,
}
const game = (finger: boolean) => {
  world.live = live
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: finger && query === '(pointer: coarse)' }))
  return renderToStaticMarkup(<Game me={{ email: 'p@example.com', admin: false }} version="dev" onRefused={() => {}} />)
}
beforeEach(() => { world.live = null })
afterEach(() => { vi.unstubAllGlobals() })

it('offers the builder in the top panel, but not to a finger', () => {
  const [mouse, finger] = [game(false), game(true)]
  expect([may(mouse, t.builder.open), mouse.includes('B : aménager')]).toEqual([true, true])
  expect([may(finger, t.builder.open), finger.includes('B : aménager')]).toEqual([undefined, false])
})
