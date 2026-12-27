import { Color } from 'three'
import { expect, it } from 'vitest'
import { robotBody } from './robot'

const body = robotBody(() => new Color())
const finish = body.getAttribute('finish')
const position = body.getAttribute('position')

it('has a face: its light is at the front and on the top, never at the back', () => {
  let shining = 0
  for (let i = 0; i < finish.count; i++) {
    if (finish.getZ(i) < 1) continue
    shining++
    expect(position.getZ(i) > 0.05 || position.getY(i) > 0.36).toBe(true)
  }
  expect(shining).toBeGreaterThan(20)
})
it('has parts that shine and parts that do not', () => {
  const metal = new Set(Array.from({ length: finish.count }, (_, i) => finish.getY(i)))
  expect(metal.size).toBeGreaterThan(2)
})
