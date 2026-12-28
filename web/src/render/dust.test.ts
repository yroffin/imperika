import { Color, type ShaderMaterial } from 'three'
import { expect, it, vi } from 'vitest'
import type { Jumping, SeenCourse } from '../api/contract'
import { Dust, grains, LONG, paceOf } from './dust'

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
it('only goes by during a voyage or a jump, seen as it goes, without reduced motion', () => {
  const seen = (left: number | null, can: Jumping = 'ready') => ({
    voyage: can === 'jumping' ? null : { planet: 'c' as const, left }, course: { speed: 'slow' } as SeenCourse, jump: { can, wait: 0, to: null, open: [] },
  } as const)
  expect([paceOf(seen(12), true, false), paceOf(seen(null), true, false), paceOf(seen(null, 'preparing'), true, false)]).toEqual(['slow', null, null])
  expect(paceOf(seen(null, 'jumping'), true, false)).toBe('ultra') // whatever the speed
  for (const each of [seen(12), seen(null, 'jumping')]) expect([paceOf(each, false, false), paceOf(each, true, true)]).toEqual([null, null])
})
const gone = (dust: Dust) => (dust.mesh.material as ShaderMaterial).uniforms.gone?.value as number
it('goes on with time only, and comes back without end', () => {
  const dust = new Dust(20, 12)
  dust.advance(0, 'cruise')
  expect(gone(dust)).toBe(0)
  dust.advance(1, 'cruise')
  expect(gone(dust)).toBeGreaterThan(1)
  for (let hour = 0; hour < 10; hour++) dust.advance(3600, 'cruise')
  expect(gone(dust)).toBeLessThan(LONG)
})
it('goes half as fast when slow, twice when fast, 8 times when ultra, and changes gently', () => {
  const [slow, cruise, fast, ultra] = (['slow', 'cruise', 'fast', 'ultra'] as const).map((speed) => {
    const dust = new Dust(20, 12)
    dust.advance(1, speed)
    return gone(dust)
  }) as [number, number, number, number]
  expect([slow / cruise, fast / cruise, ultra / cruise]).toEqual([0.5, 2, 8])
  const dust = new Dust(20, 12)
  dust.advance(0.02, 'cruise')
  const steps = Array.from({ length: 120 }, () => {
    const before = gone(dust)
    dust.advance(0.02, 'fast')
    return (gone(dust) - before) / 0.02
  })
  expect(steps[0]).toBeLessThan(cruise * 1.1)
  expect(steps.every((step, i) => i === 0 || step > (steps[i - 1] ?? 0) - 1e-6)).toBe(true)
  expect(steps[99]).toBeGreaterThan(fast * 0.95)
})
it('starts at its own pace after a stop, and not at the one of the jump before', () => {
  const dust = new Dust(20, 12)
  dust.advance(0.02, 'ultra')
  const before = gone(dust)
  dust.advance(5, null)
  expect(gone(dust)).toBe(before)
  dust.advance(0.02, 'cruise')
  expect(gone(dust) - before).toBeCloseTo(0.18)
})
