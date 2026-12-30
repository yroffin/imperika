import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Seen, SeenDecision, SeenPerson, SeenStock } from '../api/contract'
import type { Live } from '../api/live'
import { lore } from '../api/lore.test.data'
import { systems } from '../api/systems.test.data'
import { Band, fitting } from './Band'
import { Bar, Camera } from './Bar'
import { buttonsOf } from './buttons.test.data'
import { Game } from './Game'
import { Menu } from './Menu'
import { Person } from './Person'
import { Stock } from './Stock'

const world = vi.hoisted(() => ({ live: null as unknown }))
vi.mock('../api/live', () => ({ useLive: () => world.live }))
vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, tryStrokes: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))
vi.mock('../render/view', () => ({ View: class {} }))

const nothing = () => {}
const text = (html: string) => html.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, '')
const seen: Seen = {
  tick: 1, time: { day: 8, hour: 6, minute: 47 }, vigil: { guards: false, lifted: false, left: null, strength: 0 }, watched: true, system: 'hd110067', voyage: { planet: 'c', left: null },
  jump: { can: 'ready', wait: 0, to: null, open: [] }, course: { stop: 0, next: null, open: [], held: false, departs: 7140, recall: 0, leaving: 'ready', wait: 0, speed: 'cruise', speeds: [] }, works: null,
}
const line = (material: string, stock: number, printers = 0, capsules = 0, robots = 0): SeenStock => ({ material, stock, printers, capsules, robots, total: stock + printers + capsules + robots })
const stock = [line('iron_ore', 6, 5, 0, 1), line('coal', 9), line('steel', 18, 2, 0, 1), line('copper_ore', 0)]
const person: SeenPerson = { who: { name: 'Dario', robot: 0 }, doing: 'sleeps', room: null, site: null, thing: null, load: null, place: 'dormitory', since: { day: 8, hour: 5, minute: 3 }, at: { x: 0, z: 0 }, walked: [], needs: { hunger: 35, fatigue: 80, morale: 68 } }
const robot: SeenPerson = { ...person, who: { name: '', robot: 7 }, doing: 'walks', thing: 'printer', load: 'coal', place: 'corridor', needs: null }
const band = (more: Partial<Seen> = {}, { connected = true, small = false } = {}) => renderToStaticMarkup(
  <Band seen={{ ...seen, ...more }} systems={systems} stock={stock} lore={lore} crew={[person, robot, { ...robot, who: { name: '', robot: 8 } }]} connected={connected} small={small} course={false} menu={false} menuButton={nothing} onCourse={nothing} onStock={nothing} onMenu={nothing} />)

it('tells at the left the hour, the day, who holds the ark, and the works while there are some', () => {
  expect(text(band())).toMatch(/^06:47\| \|Jour 8\|L’arche est entre vos mains\|En orbite/)
  expect(text(band({ works: { left: 312, hands: 14 } }))).toContain('L’arche est entre vos mains|Travaux : 312 cellules, 14 au travail|')
})
it('tells in the middle where the ark is or goes, when, and what comes next, with the colour of the planet', () => {
  const voyage = (more: Partial<Seen>) => { const [, inside = ''] = /<button type="button" class="voyage[^>]*>(.*?)<\/button>/.exec(band(more)) ?? []; return [text(inside), /background:(#\w+)/.exec(inside)?.[1]] }
  const [system, other] = systems
  const colour = (planet: string) => system?.planets.find((one) => one.planet === planet)?.clouds.color
  expect(voyage({})).toEqual(['En orbite : HD 110067 c|Départ dans 1 h 59', colour('c')])
  expect(voyage({ course: { ...seen.course, next: 'd' } })).toEqual(['En orbite : HD 110067 c|Départ dans 1 h 59|Ensuite : HD 110067 d', colour('c')])
  expect(voyage({ voyage: { planet: 'e', left: 2832 }, course: { ...seen.course, next: 'd' } })).toEqual(['Vers HD 110067 e|Arrivée dans 47 min 12|Ensuite : HD 110067 d', colour('e')])
  expect(voyage({ jump: { can: 'preparing', wait: 28, to: 'hd136352', open: [] }, course: { ...seen.course, departs: null } })).toEqual(['En orbite : HD 110067 c|Saut vers HD 136352 dans 28 s', colour('c')])
  expect(voyage({ system: null, voyage: null, jump: { can: 'jumping', wait: 12, to: 'hd136352', open: [] }, course: { ...seen.course, departs: null } })).toEqual(['Saut vers HD 136352|Arrivée dans 12 s', other?.color])
})
it('tells at the right what is aboard and who, each with its name for a screen reader', () => {
  expect(buttonsOf(band()).slice(1).map(([name]) => name)).toEqual(['Minerai de fer : 12 cubes à bord', 'Charbon : 9 cubes à bord', 'Acier : 21 cubes à bord', 'Minerai de cuivre : 0 cube à bord', 'Menu'])
  expect(band()).toMatch(/aria-label="1 humain".*aria-label="2 robots"/)
  expect(text(band())).toMatch(/12\|Minerai de fer\|9\|Charbon\|21\|Acier\|0\|Minerai de cuivre\|1\|2$/)
  expect(buttonsOf(band({}, { small: true })).map(([name]) => name).filter((name) => name.includes('cube'))).toEqual([]) // the stock has them
})
it('keeps the hour, the crew and the menu without the link, and hides what may no longer be true', () => {
  const lost = band({ works: { left: 3, hands: 1 } }, { connected: false })
  expect(text(lost)).toMatch(/^06:47\| \|Jour 8\|12/)
  expect(buttonsOf(lost).at(-1)).toEqual(['Menu', true])
})
it('leaves out first the materials that are not aboard, then the last of the list', () => {
  const totals = (room: number) => { const { shown, left } = fitting(stock, room); return [shown.map(({ total }) => total), left] }
  expect(totals(Infinity)).toEqual([[12, 9, 21, 0], 0])
  expect(totals(200)).toEqual([[12, 9, 21, 0], 0]) // just enough
  expect(totals(199)).toEqual([[12, 9, 21], 1])
  expect(totals(194)).toEqual([[12, 21], 2]) // the coal goes, not the steel
  expect(totals(100)).toEqual([[21], 3])
  // The steel stays whatever the room, also with none aboard.
  for (const cubes of [21, 0]) for (const room of [150, 60, 10, 0]) expect(fitting([line('iron_ore', 6), line('steel', cubes), line('ice', 30)], room).shown.map(({ material }) => material), `${room}`).toContain('steel')
  expect(fitting([line('steel', 0), line('ice', 30)], 0)).toEqual({ shown: [line('steel', 0)], left: 1 })
  const many = [line('a', 0), line('b', 5), line('c', 0), line('d', 7)]
  expect([180, 179, 170].map((room) => fitting(many, room).shown.map(({ material }) => material).join(''))).toEqual(['abcd', 'abd', 'bd']) // the last one with none goes first
})

it('has its entries at the bottom, the open one told to all, with their keys but for a finger', () => {
  const bar = (open: 'stock' | null, finger = false) => renderToStaticMarkup(<Bar open={open} finger={finger} buttons={() => nothing} onOpen={nothing} />)
  expect(buttonsOf(bar(null))).toEqual([['Construire|B', true], ['Cap|C', true], ['Stock|S', true], ['Technologies|G', true]])
  expect(buttonsOf(bar(null, true))).toEqual([['Cap', true], ['Stock', true], ['Technologies', true]])
  expect(bar(null)).not.toContain('aria-expanded="true"')
  expect(bar('stock').match(/aria-expanded="true"[^>]*>.*?<strong>(\w+)/)?.[1]).toBe('Stock')
  expect(bar('stock').match(/aria-expanded="true"/g)).toHaveLength(1)
})
it('turns the view with four buttons, which a finger has too', () => {
  const camera = (finger: boolean) => renderToStaticMarkup(<Camera finger={finger} onDo={nothing} />)
  for (const finger of [false, true]) expect(buttonsOf(camera(finger)).map(([name]) => name)).toEqual(['Tourner à gauche', 'Tourner à droite', 'Vue de départ', 'Voir la planète'])
  expect([text(camera(false)), text(camera(true))]).toEqual(['A|E|R|V', ''])
})
it('has the name, the version and all the keys in the menu, and the page of an admin for them only', () => {
  const menu = (admin: boolean, finger = false) => renderToStaticMarkup(<Menu version="0.31.0" admin={admin} finger={finger} onClose={nothing} />)
  expect(text(menu(false))).toMatch(/^Imperika \|v0\.31\.0\|/)
  expect([menu(false), menu(true)].map((html) => html.includes('href="/admin"'))).toEqual([false, true])
  const keys = [...menu(false).matchAll(/<kbd>(.*?)<\/kbd><\/dt><dd>(.*?)<\/dd>/g)].map(([, key, does]) => `${key} ${does}`)
  expect(keys).toEqual(['B Construire', 'C Cap', 'S Stock', 'G Technologies', 'A Tourner à gauche', 'E Tourner à droite', 'R Vue de départ', 'V Voir la planète', 'T Construire : tourner la flèche ou l’imprimante', 'F Technologies : mettre l’arbre à plat', 'Échap Fermer, ou revenir à l’arche'])
  expect(menu(false, true)).not.toContain('<kbd>')
  // A finger has neither buttons nor a wheel.
  expect(menu(false)).toMatch(/<h3>Souris<.*Bouton droit.*Molette/)
  expect(text(menu(false, true))).toBe('Imperika |v0.31.0|Au doigt|Glisser|se déplacer|Toucher, vu du dessus|en savoir plus')
})
it('tells what someone does and where, then their needs, each with its number, and whether they are a human', () => {
  const html = renderToStaticMarkup(<Person person={person} load={null} suit={4} portrait={null} onClose={nothing} />)
  expect(text(html)).toBe('Dario|Dort, au dortoir|Faim|35|Fatigue|80|Moral|68|Humain, depuis le jour 8, 05:03')
  expect([...html.matchAll(/class="(hunger|fatigue|morale)" style="width:(\d+)%"/g)].map(([, need, wide]) => [need, wide])).toEqual([['hunger', '35'], ['fatigue', '80'], ['morale', '68']])
  expect(html).toContain('var(--color-suit-4)')
  expect(buttonsOf(html)).toEqual([['Fermer', true]])
  const other = renderToStaticMarkup(<Person person={robot} load="Charbon" suit={null} portrait={null} onClose={nothing} />)
  expect(text(other)).toBe('Robot 7|Transporte : charbon, dans le couloir, vers une imprimante|Robot, depuis le jour 8, 05:03')
  expect(other).not.toContain('gauge')
})
it('lists the stock with a bar cut in its parts, the longest for the material that has the most', () => {
  const html = renderToStaticMarkup(<Stock stock={stock} lore={lore} onClose={nothing} />)
  expect(text(html)).toBe('Stock|Minerai de fer|12|6 en réserve, 5 aux imprimantes, 1 en route|Charbon|9|9 en réserve|Acier|21|18 en réserve, 2 aux imprimantes, 1 en route|Minerai de cuivre|0|Rien à bord')
  expect([...html.matchAll(/class="parts"[^>]*width:([\d.]+)%/g)].map(([, wide]) => Math.round(Number(wide)))).toEqual([57, 43, 100])
  expect([...html.matchAll(/class="(stock|printers|capsules|robots)" style="flex-grow:(\d+)/g)].map(([, place, cubes]) => `${place} ${cubes}`)).toEqual(['stock 6', 'printers 5', 'robots 1', 'stock 9', 'stock 18', 'printers 2', 'robots 1'])
})

const live: Live = { seen, deck: null, target: null, marks: [], painted: [], systems, speeds: [], sky: null, crew: [person, robot], printers: [], capsules: [], stock, lore, study: null, decisions: [], connected: true }
const game = (more: Partial<Live> = {}, finger = false, small = false) => {
  world.live = { ...live, ...more }
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: (finger && query === '(pointer: coarse)') || (small && query.includes('max-width: 640px')) }))
  return renderToStaticMarkup(<Game me={{ email: 'p@example.com', admin: true }} version="dev" onRefused={nothing} />)
}
beforeEach(() => { world.live = null })
afterEach(() => { vi.unstubAllGlobals() })

it('puts all in the order of the screen: the band, the bar, then the buttons of the view', () => {
  expect(buttonsOf(game()).map(([name]) => name.split('|')[0])).toEqual([
    'En orbite : HD 110067 c', 'Minerai de fer : 12 cubes à bord', 'Charbon : 9 cubes à bord', 'Acier : 21 cubes à bord', 'Minerai de cuivre : 0 cube à bord', 'Menu',
    'Construire', 'Cap', 'Stock', 'Technologies', 'Tourner à gauche', 'Tourner à droite', 'Vue de départ', 'Voir la planète',
  ])
  expect(buttonsOf(game({}, true)).map(([name]) => name)).not.toContain('Construire')
})
it('has what is to be decided between the band and the bar, with the link, and as one button in a small window', () => {
  const decisions: SeenDecision[] = [{ kind: 'course', count: 1, at: null, zone: null, planet: null, technology: null }, { kind: 'recipe', count: 2, at: { x: 4, z: 8 }, zone: null, planet: null, technology: null }]
  const names = (more: Partial<Live>, small = false) => buttonsOf(game({ decisions, ...more }, false, small)).map(([name]) => name.split('|')[0])
  expect(names({}).slice(6, 9)).toEqual(['Choisir le prochain cap', '2 imprimantes sont sans recette', 'Construire'])
  expect(names({}, true).slice(1, 4)).toEqual(['Menu', 'À décider (2)', 'Construire'])
  expect(names({ connected: false })).toEqual(names({ connected: false, decisions: [] }))
  expect(names({ decisions: [] }, true)).toEqual(['En orbite : HD 110067 c', 'Menu', 'Construire', 'Cap', 'Stock', 'Technologies', 'Tourner à gauche', 'Tourner à droite', 'Vue de départ', 'Voir la planète'])
})
it('marks all that is over the view, and what is always at its top and at its bottom', () => {
  expect([...game().matchAll(/class="([\w-]+)[^"]*" data-over="edge"/g)].map(([, name]) => name)).toEqual(['band', 'voyage', 'bar'])
  expect(game()).toMatch(/class="camera" data-over=""/)
})
it('says under the band what goes wrong', () => {
  const said = (html: string) => /<p role="status"[^>]*>(.*?)<\/p>/.exec(html)?.[1]
  expect([said(game()), said(game({ connected: false })), said(game({ connected: false, seen: null }))]).toEqual(['', 'Liaison perdue. Nouvel essai…', 'Connexion à l’arche…'])
  expect(buttonsOf(game({ connected: false })).map(([name]) => name)).not.toContain('Stock|S') // as before, nothing is asked without the link
})
