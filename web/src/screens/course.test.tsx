import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { KnownSystem, Seen, SeenJump } from '../api/contract'
import { Course } from './Course'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const systems: KnownSystem[] = [
  { system: 'hd110067', lightYears: 104.9, sunSeen: false, planets: (['b', 'c', 'd', 'e', 'f', 'g'] as const).map((planet, i) => ({ planet, rank: i + 1, size: 2 })) },
  { system: 'hd136352', lightYears: 47.9, sunSeen: true, planets: (['b', 'c', 'd'] as const).map((planet, i) => ({ planet, rank: i + 1, size: 2 })) },
]
const page = (system: Seen['system'], jump: Partial<SeenJump>) => {
  const held = Boolean(jump.to)
  const seen: Seen = {
    tick: 1, time: { day: 1, hour: 0, minute: 0 }, vigil: { guards: true, lifted: false, left: null, strength: 1 }, watched: true,
    system, voyage: system && { planet: 'b', left: null }, jump: { can: 'ready', wait: 0, to: null, open: held ? [] : [system === 'hd110067' ? 'hd136352' : 'hd110067'], ...jump },
    course: { stop: 0, next: 'c', open: held ? [] : ['c'], held, departs: held ? null : 60, leaving: held ? 'jump' : 'ready', wait: 0, speed: 'cruise', speeds: [] },
    works: null,
  }
  return renderToStaticMarkup(<Course seen={seen} systems={systems} speeds={[]} onLook={() => {}} onClose={() => {}} onRefused={() => {}} />)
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
