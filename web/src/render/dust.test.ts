import { Color, type ShaderMaterial } from 'three'
import { expect, it, vi } from 'vitest'
import { Dust, grains, LONG } from './dust'

vi.mock('./palette', () => ({ themeColour: () => new Color() }))

it('never crosses the ship nor its Vigil', () => {
  const [depth, all] = [12, grains(12)]
  expect(all.length).toBeGreaterThan(100)
  // The Vigil seen along the ship: 5 high, 0.72 of the deck wide on each side.
  for (const { y, z } of all) expect((y / 5) ** 2 + ((z - depth / 2) / (depth * 0.72)) ** 2).toBeGreaterThan(1)
})
it('goes on with time only, and comes back without end', () => {
  const dust = new Dust(20, 12)
  const gone = () => (dust.mesh.material as ShaderMaterial).uniforms.gone?.value as number
  dust.advance(0)
  expect(gone()).toBe(0)
  dust.advance(1)
  expect(gone()).toBeGreaterThan(1)
  for (let hour = 0; hour < 10; hour++) dust.advance(3600)
  expect(gone()).toBeLessThan(LONG)
})
