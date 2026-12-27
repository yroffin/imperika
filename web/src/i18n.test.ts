import { expect, it } from 'vitest'
import { t } from './i18n'

it('tells the time aboard', () => {
  expect(t.time({ day: 3, hour: 7, minute: 5 })).toBe('Jour 3, 07:05')
})
it('tells who holds the ark', () => {
  const vigil = { guards: true, lifted: false, left: null, strength: 1 }
  expect(t.vigil(vigil)).toBe('La Veille protège l’arche')
  expect(t.vigil({ ...vigil, left: 42 })).toBe('La Veille s’efface dans 42 s')
  expect(t.vigil({ ...vigil, guards: false })).toBe('L’arche est entre vos mains')
  expect(t.vigil({ ...vigil, guards: false, left: 245 })).toBe('La Veille revient dans 4 min 05')
  expect(t.vigil({ ...vigil, guards: false, lifted: true })).toBe('La Veille est levée')
})
it('signs the interventions', () => {
  expect(t.admin.cause({ why: 'order', by: 'a@example.com' })).toBe('intervention de a@example.com')
  expect(t.admin.cause({ why: 'time', by: '' })).toBe('c’était l’heure')
})
it('tells the keys as they are', () => {
  expect(t.help).toContain('Bouton droit : tourner, et passer dessous.')
  expect(t.help).toContain('Clic, vu du dessus : voir qui c’est.')
})
it('tells who goes where', () => {
  const choice = { who: { name: '', robot: 7 }, room: 'greenhouse' } as const
  expect(t.admin.told({ kind: 'room_chosen', choice, who: null, planet: null })).toBe('Robot 7 choisit la serre')
  expect(t.admin.told({ kind: 'day_began', choice: null, who: null, planet: null })).toBe('Un nouveau jour commence')
  expect(t.admin.told({ kind: 'morale_low', choice: null, who: { name: 'Anouk', robot: 0 }, planet: null })).toBe('Anouk perd le moral')
  expect(t.admin.told({ kind: 'morale_back', choice: null, who: { name: 'Anouk', robot: 0 }, planet: null })).toBe('Anouk reprend le moral')
  expect(t.name({ name: 'Anouk', robot: 0 })).toBe('Anouk')
  expect((['stays', 'walks', 'eats', 'sleeps'] as const).map(t.crew.activity)).toEqual(['Reste sur place', 'Marche', 'Mange', 'Dort'])
  expect(t.crew.points(62)).toBe('62 / 100')
  expect([t.crew.kind({ name: 'Anouk', robot: 0 }), t.crew.kind({ name: '', robot: 3 })]).toEqual(['Humain', 'Robot'])
  expect(t.crew.place('corridor')).toBe('Couloir')
})
it('tells where the ark is, and where it goes', () => {
  expect(t.voyage({ planet: 'b', left: null })).toBe('Près de HD 110067 b')
  expect(t.voyage({ planet: 'c', left: 2832 })).toBe('Vers HD 110067 c, arrivée dans 47 min 12')
  expect(t.admin.told({ kind: 'ark_left', choice: null, who: null, planet: 'b' })).toBe('L’arche quitte HD 110067 b')
  expect(t.admin.told({ kind: 'ark_arrived', choice: null, who: null, planet: 'g' })).toBe('L’arche atteint HD 110067 g')
  expect(t.admin.kind('ark_left')).toBe('L’arche quitte une planète')
})
