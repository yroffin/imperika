import { OrthographicCamera, Vector3 } from 'three'
import { describe, expect, it } from 'vitest'
import { aim } from './camera'
import { CLOSEST, drag, FARTHEST, frameDeck, type Framing, turn, zoom } from './framing'

/** Where a point of the deck shows, in shares of the height of the screen from its centre. */
function onScreen(framing: Framing, aspect: number, x: number, z: number) {
  const camera = new OrthographicCamera()
  aim(camera, framing, aspect)
  camera.updateMatrixWorld()
  const seen = new Vector3(x, 0, z).project(camera)
  return { right: (seen.x * aspect) / 2, down: -seen.y / 2 }
}

describe('framing', () => {
  it.each([16 / 9, 1, 9 / 16])('shows the whole deck at %f', (aspect) => {
    const framing = frameDeck(20, 12, aspect)
    for (const [x, z] of [[0, 0], [20, 0], [0, 12], [20, 12]] as const) {
      const { right, down } = onScreen(framing, aspect, x, z)
      expect(Math.abs(right)).toBeLessThan(aspect / 2)
      expect(Math.abs(down)).toBeLessThan(0.5)
    }
  })
  it('zooms within limits', () => {
    const framing = frameDeck(20, 12, 1)
    expect(zoom(framing, 0).height).toBe(CLOSEST)
    expect(zoom(framing, 1000).height).toBe(FARTHEST)
  })
  it.each([0, 1, 2, 3])('keeps the ground under the pointer after %i quarter turns', (turns) => {
    const before = turn(frameDeck(20, 12, 1.5), turns)
    const from = onScreen(before, 1.5, 4, 3)
    const to = onScreen(drag(before, 0.2, -0.1), 1.5, 4, 3)
    expect(to.right - from.right).toBeCloseTo(0.2)
    expect(to.down - from.down).toBeCloseTo(-0.1)
  })
})
