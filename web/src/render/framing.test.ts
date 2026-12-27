import { PerspectiveCamera, Vector3 } from 'three'
import { describe, expect, it } from 'vitest'
import { aim } from './camera'
import { CLOSEST, drag, FARTHEST, floorAt, type Framing, frameDeck, HIGHEST, LOWEST, orbit, zoom } from './framing'

/** Where the camera of Three.js shows a point. */
function onScreen(framing: Framing, aspect: number, x: number, y: number, z: number) {
  const camera = new PerspectiveCamera()
  aim(camera, framing, aspect)
  camera.updateMatrixWorld()
  const seen = new Vector3(x, y, z).project(camera)
  return { right: seen.x, up: seen.y }
}
const opening = frameDeck(20, 12, 1.5)

describe('framing', () => {
  it.each([16 / 9, 1, 9 / 16, 0.4])('shows the whole deck at %f', (aspect) => {
    const framing = frameDeck(20, 12, aspect)
    let largest = 0
    for (const x of [0, 20])
      for (const z of [0, 12])
        for (const y of [0, 0.9]) {
          const { right, up } = onScreen(framing, aspect, x, y, z)
          largest = Math.max(largest, Math.abs(right), Math.abs(up))
        }
    expect(largest).toBeLessThan(0.91)
    expect(largest).toBeGreaterThan(0.8) // and does not lose it far away
  })
  it('shows smaller what is far', () => {
    const across = (x: number, z: number) => onScreen(opening, 1.5, x + 0.5, 0, z - 0.5).right - onScreen(opening, 1.5, x - 0.5, 0, z + 0.5).right
    expect(across(20, 12)).toBeGreaterThan(across(0, 0) * 1.2)
  })
  it('zooms within limits, up to the whole Vigil', () => {
    expect(zoom(opening, 0).distance).toBe(CLOSEST)
    const far = zoom(opening, 1000)
    expect(far.distance).toBe(FARTHEST)
    for (const x of [-4, 24]) expect(Math.abs(onScreen(far, 0.5, x, 0, 6).right)).toBeLessThan(1)
  })
  it('turns without limit, and tilts from above the floor to straight above', () => {
    expect(orbit(opening, 20, 0).azimuth).toBeCloseTo(opening.azimuth + 20)
    expect(orbit(opening, 0, -9).tilt).toBe(LOWEST)
    expect(orbit(opening, 0, 9).tilt).toBe(HIGHEST)
  })
  it.each([[0, 0], [1, 0.3], [4, -9], [2.5, 9]])('keeps the floor under the pointer, turned by %f and tilted by %f', (around, over) => {
    const framing = orbit(opening, around, over)
    const centre = onScreen(framing, 1.5, framing.x, 0, framing.z)
    expect(centre.right).toBeCloseTo(0)
    expect(centre.up).toBeCloseTo(0)
    const held = floorAt(framing, 1.5, { right: 0.1, up: -0.1 })
    if (!held) throw new Error('the floor is there')
    const to = { right: 0.15, up: -0.15 }
    const seen = onScreen(drag(framing, 1.5, held, to, 20, 12), 1.5, held.x, 0, held.z)
    expect(seen.right).toBeCloseTo(to.right)
    expect(seen.up).toBeCloseTo(to.up)
  })
  it('never loses the ship, and holds nothing in the sky', () => {
    const lost = drag(opening, 1.5, { x: 1e6, z: -1e6 }, { right: 0, up: 0 }, 20, 12)
    expect([lost.x, lost.z]).toEqual([20, 0])
    const low = orbit(opening, 0, -9)
    expect(floorAt(low, 1.5, { right: 0, up: 1 })).toBeNull()
    expect(drag(low, 1.5, { x: 3, z: 3 }, { right: 0, up: 1 }, 20, 12)).toBe(low)
  })
})
