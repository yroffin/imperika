import { Color, type ShaderMaterial } from 'three'
import { expect, it, vi } from 'vitest'
import { Dust, grains, LONG, underWay } from './dust'

vi.mock('./palette', () => ({ themeColour: () => new Color() }))

it('never crosses the ship nor its Vigil', () => {
  const [depth, all] = [12, grains(12)]
  expect(all.length).toBeGreaterThan(100)
  // The Vigil seen along the ship: 5 high, 0.72 of the deck wide on each side.
  for (const { y, z } of all) expect((y / 5) ** 2 + ((z - depth / 2) / (depth * 0.72)) ** 2).toBeGreaterThan(1)
})
it('is above the ship only for who looks from under the floor', () => {
  const all = grains(12)
  const above = all.filter((grain) => grain.above)
  expect(above.length).toBeGreaterThan(300)
  // Higher than the walls: from under the floor, it cannot be before the deck.
  for (const { y } of above) expect(y).toBeGreaterThan(0.9)
  const dust = new Dust(20, 12)
  const { uniforms, vertexShader } = dust.mesh.material as ShaderMaterial
  const seen = [1.5, 0.6, 0.01, 0, -0.04, -0.2, -1.5].map((tilt) => { dust.seenFrom(tilt); return uniforms.under?.value as number })
  expect(seen.slice(0, 4).map(Math.abs)).toEqual([0, 0, 0, 0])
  expect(seen[4]).toBeGreaterThan(0)
  expect(seen[4]).toBeLessThan(1)
  expect(seen.slice(5)).toEqual([1, 1])
  expect(vertexShader).toContain('mix(1.0, under, above)')
})
it('only goes by during a voyage, seen as it goes, without reduced motion', () => {
  const [voyage, beside] = [{ planet: 'c', left: 12 }, { planet: 'c', left: null }] as const
  expect(underWay(voyage, true, false)).toBe(true)
  expect([underWay(beside, true, false), underWay(voyage, false, false), underWay(voyage, true, true)]).toEqual([false, false, false])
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
