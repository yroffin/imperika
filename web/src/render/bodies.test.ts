import { Color, Vector3 } from 'three'
import { expect, it } from 'vitest'
import { CELLS_PER_TILE } from '../api/contract'
import { HUMAN, humanBody, ROBOT, robotBody } from './bodies'

it.each([['human', humanBody, HUMAN], ['robot', robotBody, ROBOT]] as const)('a %s stands on the floor, at its height, in a cell', (_, body, height) => {
  const geometry = body(() => new Color())
  geometry.computeBoundingBox()
  const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
  expect(min.y).toBeCloseTo(0, 2)
  expect(max.y).toBeCloseTo(height, 2)
  for (const side of [-min.x, max.x, -min.z, max.z]) expect(side).toBeLessThanOrEqual(0.5 / CELLS_PER_TILE + 1e-6)
})
it('only the suit takes the colour of someone', () => {
  const share = (body: typeof humanBody) => {
    const suit = [...body(() => new Color()).getAttribute('suit').array]
    return suit.filter((one) => one === 1).length / suit.length
  }
  expect(share(humanBody)).toBeGreaterThan(0.2)
  expect(share(humanBody)).toBeLessThan(0.8)
  expect(share(robotBody)).toBe(0)
})
