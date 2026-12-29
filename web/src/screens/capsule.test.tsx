import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { SeenCapsule } from '../api/contract'
import { Capsule } from './Capsule'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const page = (more: Partial<SeenCapsule> = {}) => {
  const capsule: SeenCapsule = { at: { x: 4, z: 8 }, state: 'loads', stopped: false, held: false, planet: 'c', left: 100, flight: 100, material: 'coal', cubes: 5, ...more }
  return renderToStaticMarkup(<Capsule capsule={capsule} system="hd110067" onClose={() => {}} onRefused={() => {}} />)
}
const buttons = (html: string) => [...html.matchAll(/<button([^>]*)>([^<]+)<\/button>/g)].map(([, how = '', text = '']) => [text, !how.includes('disabled')])

it('shows what a capsule does, where, the time left and what it brings', () => {
  const html = page()
  for (const text of ['Charge des cubes, retour dans 1 min 40', 'HD 110067 c', 'Charbon', '5 / 16', '--color-cube-coal', '--color-planet-hd110067-c']) expect(html).toContain(text)
  expect(buttons(html)).toEqual([['Fermer', true], ['Arrêter', true]])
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
