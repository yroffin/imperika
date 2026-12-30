import { expect, it } from 'vitest'
import { Fade, FADES } from './fade'

it('shows all at once when the page opens, and nothing when it opens during a jump', () => {
  const fade = new Fade()
  fade.follow(5, 'hd110067', 0.02)
  expect([fade.system, fade.seen]).toEqual(['hd110067', 1])
  const between = new Fade()
  between.follow(5, null, 0.02)
  expect([between.system, between.seen]).toEqual([null, 0])
  between.follow(6, 'hd136352', 0.3)
  expect([between.system, between.seen]).toEqual(['hd136352', expect.closeTo(0.3 / FADES)])
})
it('goes, then comes, and never changes the system while something of it is seen', () => {
  const fade = new Fade()
  fade.follow(0, 'hd110067', 0)
  const shown: [string | null, number][] = []
  for (let i = 1; i <= 400; i++) {
    const seconds = i / 50
    fade.follow(Math.floor(seconds), seconds < 1 ? 'hd110067' : seconds < 4 ? null : 'hd136352', 0.02)
    shown.push([fade.system, fade.seen])
  }
  shown.forEach(([system, seen], i) => {
    const [before, was] = shown[i - 1] ?? ['hd110067', 1]
    expect(Math.abs(seen - was)).toBeLessThan(0.02)
    if (system !== before) expect(was).toBe(0)
  })
  expect(shown[60]?.[1]).toBeLessThan(1)
  expect(shown[150]).toEqual(['hd110067', 0])
  expect(shown[399]).toEqual(['hd136352', 1])
})
it('waits for the last of a system before the next one, when they follow each other closely', () => {
  const fade = new Fade()
  fade.follow(0, 'hd110067', 0)
  fade.follow(1, null, 0.3)
  fade.follow(2, 'hd136352', 0.3)
  expect(fade.system).toBe('hd110067')
  fade.follow(2, 'hd136352', 5)
  fade.follow(2, 'hd136352', 0.1)
  expect(fade.system).toBe('hd136352')
})
it('is as it should be at once after missed ticks', () => {
  const fade = new Fade()
  fade.follow(0, 'hd110067', 0)
  fade.follow(60, 'hd136352', 0.02)
  expect([fade.system, fade.seen]).toEqual(['hd136352', 1])
  fade.follow(100, null, 0.02)
  expect(fade.seen).toBe(0)
})
