import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { KnownLore, KnownSystem, Seen, SeenCourse, SeenJump } from '../api/contract'
import { lore, more } from '../api/lore.test.data'
import { systems as sample, wider } from '../api/systems.test.data'
import { Course } from './Course'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

/** Those of the tests, but for what they hold. */
const holds = (planet: string) => (planet === 'b' ? ['iron_ore'] : planet === 'c' ? ['coal'] : ['iron_ore', 'coal'])
const systems = sample.map((system) => ({ ...system, planets: system.planets.map((one) => ({ ...one, holds: holds(one.planet) })) }))
const page = (system: Seen['system'], jump: Partial<SeenJump>, course: Partial<SeenCourse> = {}, known: KnownLore = lore, all: readonly KnownSystem[] = systems) => {
  const held = Boolean(jump.to)
  const seen: Seen = {
    tick: 1, time: { day: 1, hour: 0, minute: 0 }, vigil: { guards: true, lifted: false, left: null, strength: 1 }, watched: true,
    system, voyage: system === null ? null : { planet: 'b', left: null }, jump: { can: 'ready', wait: 0, to: null, open: held ? [] : [system === 'hd110067' ? 'hd136352' : 'hd110067'], ...jump },
    course: { stop: 0, next: 'c', open: held ? [] : ['c'], held, departs: held ? null : 60, recall: 0, leaving: held ? 'jump' : 'ready', wait: 0, speed: 'cruise', speeds: [], ...course },
    works: null,
  }
  return renderToStaticMarkup(<Course seen={seen} systems={all} speeds={[]} lore={known} onLook={() => {}} onClose={() => {}} onRefused={() => {}} />)
}
/** The buttons of the page, with whether each may be pressed. */
const buttons = (html: string) => new Map([...html.matchAll(/<button([^>]*)>([^<]+)<\/button>/g)].map(([, how = '', text = '']) => [text, !how.includes('disabled')]))

it('offers the jump with what is known of the two systems, and does not confirm by itself', () => {
  const html = page('hd110067', {})
  expect(html).toContain('HD 136352 : 3 planètes, à 47,9 années-lumière du Soleil.')
  expect(html).toContain('Ici, HD 110067 : à 104,9 années-lumière du Soleil.')
  expect(buttons(html).get('Sauter')).toBe(true)
  expect(buttons(html).has('Confirmer le saut')).toBe(false)
})
it('lets one choose where to jump when the server has more than two systems, and shows any of their planets', () => {
  const choice = (html: string) => [...html.matchAll(/<button([^>]*)>([^<]+)<\/button>/g)].filter(([, , text]) => text === 'HD 136352' || text === 'Tertia').map(([, how = '', text]) => [text, how.includes('aria-pressed="true"')])
  const html = page('hd110067', { open: ['hd136352', 'tertia'] }, { open: ['c', 'far_one'] }, lore, wider)
  expect(choice(html)).toEqual([['HD 136352', true], ['Tertia', false]])
  expect(html).toContain('<strong>Lointaine</strong>')
  expect(html).toContain('background:#101112')
  expect(choice(page('hd110067', {}))).toEqual([]) // with two, there is nothing to choose
  expect(page('tertia', { open: ['hd110067', 'hd136352'] }, {}, lore, wider)).toContain('Ici, Tertia : à 65,2 années-lumière du Soleil.')
})
/** What a planet has, by its letter. */
const held = (html: string, planet: string) => [...(html.split(`HD 110067 ${planet}</strong>`)[1]?.split('</li>')[0] ?? '').matchAll(/background:(#\w+)"><\/span>([^<]+)/g)].map(([, colour, name]) => [colour, name])

it('tells what can be gathered on each planet, with the colours of the materials', () => {
  const html = page('hd110067', {})
  expect(['b', 'c', 'g'].map((planet) => held(html, planet))).toEqual([[['#a63a2c', 'Minerai de fer']], [['#30333d', 'Charbon']], [['#a63a2c', 'Minerai de fer'], ['#30333d', 'Charbon']]])
})
it('says how long the capsules need before one leaves or jumps, and that the ark waits', () => {
  const [leave, jump] = ['Partir maintenant rappelle les capsules : elles seront revenues dans 42 s.', 'Sauter rappelle les capsules : elles seront revenues dans 42 s.']
  const html = page('hd110067', {}, { recall: 42 })
  expect(html.indexOf(leave)).toBeLessThan(html.indexOf('>Partir maintenant<'))
  expect(html.indexOf(jump)).toBeLessThan(html.indexOf('>Sauter<'))
  expect(Math.min(html.indexOf(leave), html.indexOf(jump))).toBeGreaterThan(0)
  expect(page('hd110067', {})).not.toContain('capsules')
  const waits = page('hd110067', {}, { recall: 42, leaving: 'recalling', wait: 42 })
  expect(waits).toContain('L’arche partira dans 42 s, quand les capsules seront revenues.')
  expect(waits).not.toContain(leave)
  expect([buttons(waits).get('Partir maintenant'), buttons(waits).get('Annuler le choix')]).toEqual([false, true])
})
it('says why a jump is not possible', () => {
  const html = page('hd136352', { can: 'engines_rest', wait: 61 })
  expect(buttons(html).get('Sauter')).toBe(false)
  expect(html).toContain('les moteurs seront prêts dans 1 min 01.')
})
it('may be called off while it is prepared, and holds the rest', () => {
  const html = page('hd110067', { can: 'preparing', wait: 12, to: 'hd136352' })
  const all = buttons(html)
  expect([all.get('Annuler le saut'), all.has('Sauter'), all.get('Partir maintenant'), all.get('Annuler le choix')]).toEqual([true, false, false, false])
  expect(html).toContain('Saut vers HD 136352 dans 12 s')
  expect(html).toContain('Le cap et la vitesse attendent la fin du saut.')
})
it('shows no planet, nothing to look at and nothing to call off during the jump', () => {
  const html = page(null, { can: 'jumping', wait: 12, to: 'hd136352' })
  expect(html).not.toContain('<li')
  expect([...buttons(html).keys()]).toEqual(['Fermer'])
  expect(html).toContain('arrivée dans 12 s')
})
it('shows the Sun from where it is seen, and says why from elsewhere', () => {
  expect(buttons(page('hd136352', {})).get('Voir le Soleil')).toBe(true)
  const html = page('hd110067', {})
  expect(buttons(html).get('Voir le Soleil')).toBe(false)
  expect(html).toContain('trop pâle pour être vu d’ici')
})
it('tells the forgotten worlds, whether they were searched, and lets one read the message again', () => {
  const read = 'Lire le message'
  const before = page('hd110067', {})
  expect(before.split('Monde oublié').length).toBe(2) // one line of six
  expect(before.split('HD 110067 d</strong>')[1]?.split('</li>')[0]).toContain('Monde oublié, à fouiller')
  expect(before).not.toMatch(/plasti/i)
  expect(buttons(before).has(read)).toBe(false)
  const after = page('hd110067', {}, {}, more)
  expect(after.split('HD 110067 d</strong>')[1]?.split('</li>')[0]).toContain('Monde oublié, déjà fouillé')
  expect(buttons(after).get(read)).toBe(true)
  // The planet of the same letter in the other system is another world.
  expect(page('hd136352', {}, {}, more)).toContain('Monde oublié, à fouiller')
})
