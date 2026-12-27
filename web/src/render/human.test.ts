import { readFileSync } from 'node:fs'
import { Color } from 'three'
import { expect, it } from 'vitest'
import { SUITS } from '../api/crew'
import { HAIRCUTS, HAIRS, humanBody, lookOf, SKINS } from './human'
import { LIMB, TINT } from './shine'

const body = humanBody(() => new Color())
const role = body.getAttribute('role')
const position = body.getAttribute('position')
const points = Array.from({ length: role.count }, (_, i) => i)

it('wears a suit, and takes its skin and its hair from who it is', () => {
  const share = (one: number) => points.filter((i) => role.getX(i) === one).length / points.length
  expect(share(TINT.suit)).toBeGreaterThan(0.1)
  for (const one of [TINT.own, TINT.skin, TINT.hair]) expect(share(one)).toBeGreaterThan(0.05)
})
it('has every haircut, made of hair only, and none over the face', () => {
  expect(new Set(points.map((i) => role.getY(i)))).toEqual(new Set([0, ...Array.from({ length: HAIRCUTS }, (_, i) => i + 1)]))
  for (const i of points) {
    if (role.getY(i)) expect(role.getX(i)).toBe(TINT.hair)
    const face = Math.abs(position.getX(i)) < 0.035 && position.getY(i) > 0.7 && position.getY(i) < 0.77
    if (role.getY(i) && face) expect(position.getZ(i)).toBeLessThan(0.055)
  }
})
it('gives a look of their own to as many humans as there are suits', () => {
  const looks = Array.from({ length: SUITS }, (_, i) => JSON.stringify(lookOf(i)))
  expect(new Set(looks).size).toBe(SUITS)
  const theme = readFileSync(new URL('../theme.css', import.meta.url), 'utf8')
  expect(theme.match(/--color-skin-\d+:/g)).toHaveLength(SKINS)
  expect(theme.match(/--color-hair-\d+:/g)).toHaveLength(HAIRS)
})
it('has two legs, two feet and two arms, each moving with its side', () => {
  for (const [limb, lowest, highest] of [[LIMB.leg, 0.02, 0.41], [LIMB.foot, -0.001, 0.075], [LIMB.arm, 0.3, 0.63]] as const)
    for (const side of [-1, 1]) {
      const own = points.filter((i) => role.getZ(i) === side * limb)
      expect(own.length).toBeGreaterThan(50)
      for (const i of own) {
        expect(position.getX(i) * side).toBeGreaterThan(0)
        expect(position.getY(i)).toBeGreaterThanOrEqual(lowest)
        expect(position.getY(i)).toBeLessThanOrEqual(highest)
      }
    }
})
