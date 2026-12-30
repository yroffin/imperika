import { Color, Mesh } from 'three'
import { expect, it, vi } from 'vitest'
import type { Jumping, SeenCourse } from '../api/contract'
import { Dust, type Going, goingOf, grains, LONG } from './dust'

vi.mock('./palette', () => ({ themeColour: () => new Color() }))

const read = (dust: Dust, name: string) => dust.mesh.material.uniforms[name]?.value as number
/** Images of 20 ms, and what a number is after each. */
const live = (dust: Dust, seconds: number, going: Going, name: string) =>
  Array.from({ length: Math.round(seconds * 50) }, () => { dust.advance(0.02, going); return read(dust, name) })
const SPEEDS = ['slow', 'cruise', 'fast', 'ultra'] as const
const opened = (going: Going) => { const dust = new Dust(20, 12); dust.advance(0.02, going); return dust }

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
  const seen = [1.5, 0.6, 0.01, 0, -0.04, -0.2, -1.5].map((tilt) => { dust.seenFrom(tilt, 0.001); return read(dust, 'under') })
  expect(seen.slice(0, 4).map(Math.abs)).toEqual([0, 0, 0, 0])
  expect(seen[4]).toBeGreaterThan(0)
  expect(seen[4]).toBeLessThan(1)
  expect(seen.slice(5)).toEqual([1, 1])
  expect(dust.mesh.material.vertexShader).toContain('mix(1.0, under, kind.x)')
})
it('only goes by during a voyage or a jump, seen as it goes, without reduced motion', () => {
  const seen = (left: number | null, can: Jumping = 'ready') => ({
    voyage: can === 'jumping' ? null : { planet: 'c' as const, left }, course: { speed: 'slow' } as SeenCourse, jump: { can, wait: 0, to: null, open: [] },
  } as const)
  expect([goingOf(seen(12), true, false), goingOf(seen(null), true, false), goingOf(seen(null, 'preparing'), true, false)]).toEqual(['slow', 'still', 'still'])
  expect(goingOf(seen(null, 'jumping'), true, false)).toBe('ultra') // whatever the speed
  for (const each of [seen(12), seen(null), seen(null, 'jumping')]) {
    expect(goingOf(each, false, false)).toBe('lost')
    expect([goingOf(each, true, true), goingOf(each, false, true)]).toEqual(['never', 'never'])
  }
})
const gone = (dust: Dust) => read(dust, 'gone')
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
  const [slow, cruise, fast, ultra] = SPEEDS.map((speed) => {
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
it('has longer streaks and more of them when faster', () => {
  const at = (name: string) => SPEEDS.map((speed) => read(opened(speed), name))
  expect(at('streak').map((long) => Number(long.toFixed(2)))).toEqual([0.84, 1.38, 2.46, 8.94])
  const share = at('share')
  expect(share[0]).toBeCloseTo(0.7)
  expect(share[1]).toBeGreaterThanOrEqual(0.85)
  expect(share[1]).toBeLessThanOrEqual(0.9)
  expect(share.slice(2)).toEqual([1, 1])
  // Whatever part of the dust one looks at, the first ones are as many.
  const all = grains(12)
  for (const part of [all.filter((grain) => grain.above), all.filter((grain) => !grain.above)])
    expect(part.filter(({ rank }) => rank < 0.7).length / part.length).toBeCloseTo(0.7, 1)
})
it('changes length and number in one movement of about 2 seconds, never at once', () => {
  for (const name of ['streak', 'share']) {
    const dust = opened('slow')
    const before = read(dust, name)
    const steps = live(dust, 2.5, 'ultra', name)
    const change = read(opened('ultra'), name) - before
    steps.forEach((step, i) => {
      expect(step).toBeGreaterThanOrEqual(steps[i - 1] ?? before)
      expect(step - (steps[i - 1] ?? before)).toBeLessThan(change * 0.05)
    })
    expect(steps.at(-1)).toBeGreaterThan(before + change * 0.97)
  }
})
it('slows down, shortens and fades out at the arrival, and comes back the same way', () => {
  const dust = opened('ultra')
  const [long, from] = [read(dust, 'streak'), gone(dust)]
  const seen = live(dust, 1, 'still', 'seen')
  expect(seen[0]).toBeGreaterThan(0.95)
  expect(seen.at(-1)).toBeCloseTo(0.5)
  expect(read(dust, 'streak')).toBeLessThan(long / 4)
  expect(gone(dust)).toBeGreaterThan(from) // it does not freeze
  expect(dust.mesh.visible).toBe(true)
  live(dust, 1.1, 'still', 'seen')
  expect([read(dust, 'seen'), dust.mesh.visible]).toEqual([0, false])

  const parked = gone(dust)
  dust.advance(0.02, 'cruise')
  expect(dust.mesh.visible).toBe(true)
  expect(read(dust, 'seen')).toBeLessThan(0.05)
  expect(gone(dust) - parked).toBeLessThan(0.02) // from nothing, and not from the pace before
  live(dust, 2.5, 'cruise', 'seen')
  expect([read(dust, 'seen'), read(dust, 'streak') > 1.3]).toEqual([1, true])
})
it('is there at once, or not at all, when the page opens', () => {
  expect(new Dust(20, 12).mesh.visible).toBe(false)
  expect(opened('still').mesh.visible).toBe(false)
  expect([opened('fast').mesh.visible, read(opened('fast'), 'seen')]).toEqual([true, 1])
})
it('stops at once and fades when the link is lost, and comes back with it', () => {
  const dust = opened('fast')
  const [from, long] = [gone(dust), read(dust, 'streak')]
  const seen = live(dust, 1, 'lost', 'seen')
  expect(seen[0]).toBeGreaterThan(0.95)
  expect([gone(dust), read(dust, 'streak'), dust.mesh.visible]).toEqual([from, long, true])
  live(dust, 1.1, 'lost', 'seen')
  expect(dust.mesh.visible).toBe(false)
  dust.advance(0.02, 'fast')
  expect(gone(dust) - from).toBeCloseTo(0.36)
  expect(read(dust, 'seen')).toBeLessThan(0.05)
  live(dust, 2.1, 'fast', 'seen')
  expect(read(dust, 'seen')).toBe(1)
  // Arrived while nobody knew.
  live(dust, 2.1, 'lost', 'seen')
  dust.advance(0.02, 'still')
  expect(dust.mesh.visible).toBe(false)
})
it('is never there with reduced motion', () => {
  expect(opened('never').mesh.visible).toBe(false)
  const dust = opened('ultra')
  dust.advance(0.02, 'never')
  expect(dust.mesh.visible).toBe(false)
})
it('is made of ribbons that face the eye, few of them thick, none too thin to be seen', () => {
  const thick = grains(12).map((grain) => grain.thick)
  expect(Math.min(...thick)).toBeGreaterThanOrEqual(0.02)
  expect(Math.max(...thick)).toBeLessThanOrEqual(0.12)
  expect(thick.filter((each) => each > 0.07).length / thick.length).toBeLessThan(0.3)
  const dust = new Dust(20, 12)
  dust.seenFrom(1, 0.0007)
  expect(read(dust, 'pixel')).toBe(0.0007)
  const { vertexShader } = dust.mesh.material
  expect(vertexShader).toContain('cross(way, here)')
  expect(vertexShader).toContain('-here.z * pixel * 1.500')
  expect(vertexShader).toContain('clamp(kind.y / thinnest, 0.550, 1.0)')
  expect(vertexShader).toContain('(1.0 - position.x)') // bright at its head
})
it('fades close to the eye, is not drawn behind it, and fades at both ends', () => {
  const { vertexShader } = new Dust(20, 12).mesh.material
  expect(vertexShader).toContain('smoothstep(3.000, 9.000, near)')
  expect(vertexShader).toContain('max(head.z, head.z + way.z * streak) >= 0.0')
  expect(vertexShader).toContain('smoothstep(50.000, 96.000, abs(along))')
})
it('is one draw call', () => {
  const { mesh } = new Dust(20, 12)
  expect(mesh).toBeInstanceOf(Mesh)
  expect(mesh.children).toEqual([])
  expect(mesh.geometry.instanceCount).toBe(1270)
  expect(mesh.material.forceSinglePass).toBe(true) // or its two sides would be two
})
