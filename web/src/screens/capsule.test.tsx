import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { SeenCapsule } from '../api/contract'
import { lore } from '../api/lore.test.data'
import { planetOf } from '../api/systems'
import { systems } from '../api/systems.test.data'
import { Capsule } from './Capsule'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const page = (more: Partial<SeenCapsule> = {}) => {
  const capsule: SeenCapsule = { at: { x: 4, z: 8 }, state: 'loads', stopped: false, held: false, search: 'none', searching: false, planet: 'c', left: 100, flight: 100, material: 'coal', cubes: 5, hold: 16, ...more }
  return renderToStaticMarkup(<Capsule capsule={capsule} lore={lore} planet={planetOf(systems, 'hd110067', capsule.planet)} onClose={() => {}} onRefused={() => {}} />)
}
const buttons = (html: string) => [...html.matchAll(/<button([^>]*)>([^<]+)<\/button>/g)].map(([, how = '', text = '']) => [text, !how.includes('disabled')])

it('shows what a capsule does, where, the time left and what it brings', () => {
  const html = page()
  for (const text of ['Charge des cubes, retour dans 1 min 40', 'HD 110067 c', 'Charbon', '5 / 16', 'background:#30333d', 'background:#e3c98f']) expect(html).toContain(text)
  expect(buttons(html)).toEqual([['Fermer', true], ['Arrêter', true]])
  expect(page({ cubes: 24, hold: 24 })).toContain('24 / 24') // the hold is the one of its trip
})
it('lets one that is stopped go again, and says it does not until then', () => {
  const html = page({ stopped: true })
  expect(html).toContain('Elle ne repartira pas ensuite.')
  expect(buttons(html)[1]).toEqual(['Laisser repartir', true])
})
it('is empty on its cradle, and says why it waits', () => {
  const html = page({ state: 'too_late', planet: null, left: null, flight: null, material: null, cubes: 0 })
  expect(html).toContain('avant le départ de l’arche')
  expect(html).toContain('Vide')
  expect(html).not.toContain('HD 110067')
})
it('offers nothing for one that is to be taken away', () => {
  expect(buttons(page({ held: true }))[1]).toEqual(['Arrêter', false])
})
it('has the forgotten world beside the ark searched, or says why not', () => {
  const search = (html: string) => buttons(html).find(([text]) => text === 'Fouiller ce monde')
  expect(search(page())).toBeUndefined() // nobody lived there
  expect(search(page({ search: 'ready' }))).toEqual(['Fouiller ce monde', true])
  const why = { searched: 'Ce monde oublié a déjà été fouillé.', other: 'Une autre capsule fouille déjà ce monde.', asked: 'Elle fouillera ce monde à son prochain trajet.' } as const
  for (const state of ['searched', 'other', 'asked'] as const) {
    const html = page({ search: state })
    expect(search(html)).toEqual(['Fouiller ce monde', false])
    expect(html).toContain(why[state])
  }
  expect(page({ search: 'asked', stopped: true })).toContain('Elle fouillera ce monde à son prochain trajet, puis restera ici.')
})
it('tells a search from a trip for cubes', () => {
  const searching = { search: 'asked', searching: true, material: null, cubes: 0 } as const
  expect(page({ ...searching, state: 'goes' })).toContain('Part fouiller la planète, retour dans 1 min 40')
  expect(page({ ...searching, state: 'searches' })).toContain('Fouille la planète, retour dans 1 min 40')
  const back = page({ ...searching, state: 'comes_back' })
  expect(back).toContain('Revient de sa fouille, retour dans 1 min 40')
  expect(back).not.toContain('prochain trajet')
})
