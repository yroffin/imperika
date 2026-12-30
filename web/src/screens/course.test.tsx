import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { KnownLore, KnownSystem, Seen, SeenCourse, SeenJump } from '../api/contract'
import { lore, more } from '../api/lore.test.data'
import { systems as sample, wider } from '../api/systems.test.data'
import { buttonsOf } from './buttons.test.data'
import { Course, Jump, Message } from './Course'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

/** Those of the tests, but for what they hold. */
const holds = (planet: string) => (planet === 'b' ? ['iron_ore'] : planet === 'c' ? ['coal'] : ['iron_ore', 'coal'])
const systems = sample.map((system) => ({ ...system, planets: system.planets.map((one) => ({ ...one, holds: holds(one.planet) })) }))
const nothing = () => {}
const seenOf = (system: Seen['system'], jump: Partial<SeenJump>, course: Partial<SeenCourse> = {}): Seen => {
  const held = Boolean(jump.to)
  return {
    tick: 1, time: { day: 1, hour: 0, minute: 0 }, vigil: { guards: true, lifted: false, left: null, strength: 1 }, watched: true,
    system, voyage: system === null ? null : { planet: 'b', left: null }, jump: { can: 'ready', wait: 0, to: null, open: held ? [] : [system === 'hd110067' ? 'hd136352' : 'hd110067'], ...jump },
    course: { stop: 0, next: 'c', open: held ? [] : ['c'], held, departs: held ? null : 60, recall: 0, leaving: held ? 'jump' : 'ready', wait: 0, speed: 'cruise', speeds: [], ...course },
    works: null,
  }
}
const page = (system: Seen['system'], jump: Partial<SeenJump>, course: Partial<SeenCourse> = {}, known: KnownLore = lore, all: readonly KnownSystem[] = systems) =>
  renderToStaticMarkup(<Course seen={seenOf(system, jump, course)} systems={all} speeds={[]} lore={known} onLook={nothing} onClose={nothing} onRefused={nothing} />)
/** The part of the jump, as its button puts it in place of the planets. */
const jumpPage = (system: Seen['system'], jump: Partial<SeenJump>, course: Partial<SeenCourse> = {}, all: readonly KnownSystem[] = systems) =>
  renderToStaticMarkup(<Jump seen={seenOf(system, jump, course)} systems={all} send={nothing}><button type="button">Revenir aux planètes</button></Jump>)
/** The buttons of the page, with whether each may be pressed. */
const buttons = (html: string) => new Map(buttonsOf(html))

it('offers the jump with what is known of the two systems, and does not confirm by itself', () => {
  const html = jumpPage('hd110067', {})
  expect(html).toContain('HD 136352 : 3 planètes, à 47,9 années-lumière du Soleil.')
  expect(html).toContain('Ici, HD 110067 : à 104,9 années-lumière du Soleil.')
  expect(buttons(html).get('Sauter')).toBe(true)
  expect(buttons(html).has('Confirmer le saut')).toBe(false)
  expect(buttons(html).get('Revenir aux planètes')).toBe(true)
})
it('has the planets first, with a button for the jump, and the jump first while there is one', () => {
  const html = page('hd110067', {})
  expect(html).toMatch(/aria-expanded="false">Préparer un saut vers HD 136352</)
  expect([html.match(/<li/g)?.length, buttons(html).has('Sauter')]).toEqual([6, false])
  expect(html).toContain('<h2>Système HD 110067</h2><span class="far">104,9 années-lumière du Soleil</span>')
  expect(buttons(page('hd110067', { open: ['hd136352', 'tertia'] }, {}, lore, wider)).get('Préparer un saut')).toBe(true)
  const prepared = page('hd110067', { can: 'preparing', wait: 12, to: 'hd136352' })
  expect(prepared).not.toContain('<li')
  expect(prepared).toMatch(/aria-expanded="true">Saut vers HD 136352 dans 12 s</)
  expect(buttons(prepared).get('Revenir aux planètes')).toBe(true)
})
it('puts the planets in a line, from the closest to the star, their sizes in proportion, and never too large', () => {
  const across = (html: string) => [...html.matchAll(/class="ball" style="background-color:#\w+;width:([\d.]+)px;height:([\d.]+)px"/g)].map(([, wide, high]) => { expect(high).toBe(wide); return Number(wide) })
  const sizes = systems[0]?.planets.map(({ size }) => size) ?? []
  expect(across(page('hd110067', {}))).toEqual(sizes.map((size) => expect.closeTo(19 * size, 3)))
  const giant = systems.map((system) => ({ ...system, planets: system.planets.map((one) => ({ ...one, size: one.planet === 'c' ? 11 : one.size })) }))
  const shown = across(page('hd110067', {}, {}, lore, giant))
  expect(Math.max(...shown)).toBeCloseTo(60)
  expect((shown[0] ?? 0) / (shown[1] ?? 1)).toBeCloseTo((sizes[0] ?? 0) / 11)
  expect([...page('hd110067', {}).matchAll(/>(\d)(?:re|e) depuis l’étoile/g)].map(([, rank]) => rank)).toEqual(['1', '2', '3', '4', '5', '6'])
})
it('tells the state of each planet in words, and the one chosen to a screen reader too', () => {
  const states = (html: string) => html.split('<li').slice(1).map((one) => [...one.matchAll(/class="state[^"]*">([^<]+)/g)].map(([, state]) => state).join(' / ') || (one.includes('>Planète<') ? 'Planète' : ''))
  expect(states(page('hd110067', {}))).toEqual(['L’arche est ici', 'Choisie', 'Monde oublié, à fouiller', 'Planète', 'Planète', 'Planète'])
  expect(states(page('hd110067', {}, { next: 'd', open: ['d'] }))[2]).toBe('Choisie / Monde oublié, à fouiller')
  expect(page('hd110067', {}).match(/class="planet" aria-pressed="true"/g)).toHaveLength(1)
  const under = { ...seenOf('hd110067', {}), voyage: { planet: 'e', left: 90 } }
  expect(states(renderToStaticMarkup(<Course seen={under} systems={systems} speeds={[]} lore={lore} onLook={nothing} onClose={nothing} onRefused={nothing} />))[3]).toBe('L’arche y va')
})
it('leaves for the planet chosen, by its name, and says why it cannot', () => {
  expect([buttons(page('hd110067', {})).get('Partir vers HD 110067 c'), buttons(page('hd110067', {})).get('Annuler le choix')]).toEqual([true, true])
  const none = page('hd110067', {}, { next: null, leaving: 'no_course' })
  expect([buttons(none).get('Partir maintenant'), buttons(none).get('Annuler le choix')]).toEqual([false, false])
  expect(none).toContain('Partir maintenant : choisissez d’abord une planète.')
  expect(page('hd110067', {}, { leaving: 'too_soon', wait: 724 })).toContain('possible dans 12 min 04.')
})
it('has the four speeds with the time of a voyage, and why one cannot be chosen', () => {
  const course: Partial<SeenCourse> = { speeds: [{ speed: 'slow', throttle: 'free', wait: 0 }, { speed: 'cruise', throttle: 'same', wait: 0 }, { speed: 'fast', throttle: 'nears_arrival', wait: 200 }] }
  const speeds = (['slow', 'cruise', 'fast'] as const).map((speed, i) => ({ speed, lasts: 5760 >> i }))
  const html = renderToStaticMarkup(<Course seen={seenOf('hd110067', {}, course)} systems={systems} speeds={speeds} lore={lore} onLook={nothing} onClose={nothing} onRefused={nothing} />)
  expect(['Lente|96 min', 'Croisière|48 min', 'Rapide|24 min'].map((name) => buttons(html).get(name))).toEqual([true, true, false])
  expect(html).toContain('Rapide : Trop près de l’arrivée, attendez 3 min 20.')
})
it('lets one choose where to jump when the server has more than two systems, and shows any of their planets', () => {
  const choice = (html: string) => [...html.matchAll(/<button([^>]*)>([^<]+)<\/button>/g)].filter(([, , text]) => text === 'HD 136352' || text === 'Tertia').map(([, how = '', text]) => [text, how.includes('aria-pressed="true"')])
  const html = page('hd110067', { open: ['hd136352', 'tertia'] }, { open: ['c', 'far_one'] }, lore, wider)
  expect(choice(jumpPage('hd110067', { open: ['hd136352', 'tertia'] }, {}, wider))).toEqual([['HD 136352', true], ['Tertia', false]])
  expect(html).toContain('<strong>Lointaine</strong>')
  expect(html).toContain('background-color:#101112')
  expect(choice(jumpPage('hd110067', {}))).toEqual([]) // with two, there is nothing to choose
  expect(jumpPage('tertia', { open: ['hd110067', 'hd136352'] }, {}, wider)).toContain('Ici, Tertia : à 65,2 années-lumière du Soleil.')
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
  expect(html.indexOf(leave)).toBeLessThan(html.indexOf('>Partir vers HD 110067 c<'))
  const part = jumpPage('hd110067', {}, { recall: 42 })
  expect(part.indexOf(jump)).toBeLessThan(part.indexOf('>Sauter<'))
  expect(Math.min(html.indexOf(leave), part.indexOf(jump))).toBeGreaterThan(0)
  for (const none of [page('hd110067', {}), jumpPage('hd110067', {})]) expect(none).not.toContain('capsules')
  const waits = page('hd110067', {}, { recall: 42, leaving: 'recalling', wait: 42 })
  expect(waits).toContain('L’arche partira dans 42 s, quand les capsules seront revenues.')
  expect(waits).not.toContain(leave)
  expect([buttons(waits).get('Partir vers HD 110067 c'), buttons(waits).get('Annuler le choix')]).toEqual([false, true])
})
it('says why a jump is not possible', () => {
  const html = jumpPage('hd136352', { can: 'engines_rest', wait: 61 })
  expect(buttons(html).get('Sauter')).toBe(false)
  expect(html).toContain('les moteurs seront prêts dans 1 min 01.')
})
it('may be called off while it is prepared, and holds the rest', () => {
  const html = page('hd110067', { can: 'preparing', wait: 12, to: 'hd136352' })
  const all = buttons(html)
  expect([all.get('Annuler le saut'), all.has('Sauter'), all.get('Partir vers HD 110067 c'), all.get('Annuler le choix')]).toEqual([true, false, false, false])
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
  const [world] = more.searched
  if (!world) throw new Error('one was searched')
  const words = renderToStaticMarkup(<Message planet="HD 110067 d" world={world} about={more.technologies[1]?.about ?? null} onClose={nothing} />)
  expect(words).toContain('<h2>Trouvé sur HD 110067 d</h2>')
  expect(words).toContain('Un logiciel oublié : « Plastique ». Les imprimantes ont maintenant sa recette.')
  expect(words).toContain('<blockquote>« Nous étions trois cents. Prenez ce qui tourne encore. »</blockquote>')
  expect(after).not.toContain('trois cents') // until one asks
  // The planet of the same letter in the other system is another world.
  expect(page('hd136352', {}, {}, more)).toContain('Monde oublié, à fouiller')
})
