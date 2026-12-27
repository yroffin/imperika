import { Color, Vector3 } from 'three'
import { expect, it } from 'vitest'
import { CELLS_PER_TILE } from '../api/contract'
import { HUMAN, humanBody } from './human'
import { ROBOT, robotBody } from './robot'

it.each([['human', humanBody, HUMAN, 4000], ['robot', robotBody, ROBOT, 3000]] as const)('a %s stands on the floor, at its height, in a cell, with few triangles', (_, body, height, triangles) => {
  const geometry = body(() => new Color())
  geometry.computeBoundingBox()
  const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
  expect(min.y).toBeCloseTo(0, 2)
  expect(max.y).toBeCloseTo(height, 2)
  for (const side of [-min.x, max.x, -min.z, max.z]) expect(side).toBeLessThanOrEqual(0.5 / CELLS_PER_TILE + 1e-6)
  expect((geometry.index?.count ?? Infinity) / 3).toBeLessThanOrEqual(triangles)
})
