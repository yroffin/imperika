import { PerspectiveCamera, Vector3 } from 'three'
import { describe, expect, it } from 'vitest'
import { aim } from './camera'
import { awayFrom, BEYOND, type Box, clearOf, CLOSEST, drag, FARTHEST, floorAt, type Framing, frameAbove, frameDeck, HIGHEST, hold, LOWEST, orbit, roomIn, slide, zoom } from './framing'

/** Where the camera of Three.js shows a point. */
function onScreen(framing: Framing, aspect: number, x: number, y: number, z: number) {
  const camera = new PerspectiveCamera()
  aim(camera, framing, aspect)
  camera.updateMatrixWorld()
  const seen = new Vector3(x, y, z).project(camera)
  return { right: seen.x, up: seen.y }
}
const opening = frameDeck(20, 12, 1.5)
const tilted = (degrees: number, framing = opening): Framing => ({ ...framing, tilt: (degrees * Math.PI) / 180 })
/** Around the hull of the first deck, or nearly. */
const ship: Box = { low: [-1.2, -2.1, -0.8], high: [22.9, 1.3, 12.8] }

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
  it('opens with the bow at the lower right, 24 degrees from its side', () => {
    expect((opening.azimuth * 180) / Math.PI).toBeCloseTo(24)
    const bow = onScreen(opening, 1.5, 20, 0, 6)
    expect([bow.right > 0.5, bow.up < 0]).toEqual([true, true])
  })
  // Room taken at the top by the button of the voyage and at the bottom by the tray of the builder, as in a browser, then at the right too.
  it.each([
    [1920, 1080, 1920, 72, 313], [1366, 768, 1366, 72, 224], [2560, 1080, 2560, 72, 313], [1024, 640, 1024, 72, 274], [1000, 1000, 1000, 72, 300], [1920, 1080, 1500, 72, 108], [1024, 640, 604, 72, 108], [1280, 720, 1280, 0, 0],
  ])('shows the whole deck from above in %i by %i, in the middle of what is left: up to %i, %i at the top and %i at the bottom', (width, height, right, top, bottom) => {
    const room = { left: 0, top, right, bottom: height - bottom }
    const framing = frameAbove(20, 12, { width, height }, room, 7)
    expect(framing.tilt).toBe(HIGHEST)
    const corners = [0, 20].flatMap((x) => [0, 12].flatMap((z) => [0, 0.9].map((y) => {
      const { right, up } = onScreen(framing, width / height, x, y, z)
      return { left: ((1 + right) / 2) * width, top: ((1 - up) / 2) * height, x, z }
    })))
    const [lefts, tops] = [corners.map(({ left }) => left), corners.map(({ top }) => top)]
    const [least, most, highest, lowest] = [Math.min(...lefts), Math.max(...lefts), Math.min(...tops), Math.max(...tops)]
    // Large enough to be aimed at, with the tools over the bar.
    const cell = (onScreen(framing, width / height, 20, 0, 6).right - onScreen(framing, width / height, 0, 0, 6).right) / 2 * width / 80
    if (bottom === 313 && width === 1920) expect(cell).toBeGreaterThan(13)
    if (bottom === 224) expect(cell).toBeGreaterThan(8.5)
    expect([least > 0, most < right, highest > room.top, lowest < room.bottom]).toEqual([true, true, true, true])
    // As large as it may be, in the middle, and the bow to the right.
    expect(Math.max((most - least) / right, (lowest - highest) / (room.bottom - room.top))).toBeCloseTo(0.9, 1)
    expect((most + least) / 2 / right).toBeCloseTo(0.5, 1)
    expect(((highest + lowest) / 2 - room.top) / (room.bottom - room.top)).toBeCloseTo(0.5, 1)
    for (const { left, x } of corners) expect(left > right / 2).toBe(x === 20)
    for (const { top, z } of corners) expect(top > (room.top + room.bottom) / 2).toBe(z === 12)
  })
  it('shows the deck in the whole window when hardly any room is left', () => {
    const window = { width: 360, height: 740 }
    const whole = frameAbove(20, 12, window, roomIn(window, []), 0)
    for (const room of [{ left: 0, top: 0, right: 16, bottom: 740 }, { left: 0, top: 400, right: 360, bottom: 460 }]) expect(frameAbove(20, 12, window, room, 0)).toEqual(whole)
  })
  it('finds the room between what is at the top and what is at the bottom', () => {
    const rect = (top: number, bottom: number) => ({ left: 300, top, right: 700, bottom })
    expect(roomIn({ width: 1000, height: 800 }, [rect(0, 58), rect(0, 72), rect(692, 780), rect(400, 684)])).toEqual({ left: 0, top: 72, right: 1000, bottom: 400 })
    expect(roomIn({ width: 1000, height: 800 }, [])).toEqual({ left: 0, top: 0, right: 1000, bottom: 800 })
  })
  it('turns the shortest way to be above', () => {
    const turns = (shown: number) => frameAbove(20, 12, { width: 1280, height: 720 }, { left: 0, top: 58, right: 960, bottom: 612 }, shown).azimuth / (2 * Math.PI)
    expect([0.2, 3, 3.3, 6.2, 12.7, -3.3].map((shown) => Math.round(turns(shown) * 1000) / 1000 + 0)).toEqual([0, 0, 1, 1, 2, -1])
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
  it('turns without limit, and tilts from straight below to straight above', () => {
    expect(orbit(opening, 20, 0).azimuth).toBeCloseTo(opening.azimuth + 20)
    expect(orbit(opening, 0, -9).tilt).toBe(LOWEST)
    expect(orbit(opening, 0, 9).tilt).toBe(HIGHEST)
    expect([LOWEST, HIGHEST]).toEqual([-Math.PI / 2, Math.PI / 2])
  })
  it.each([[0, 0], [1, 0.3], [4, -0.45], [2.5, 9]])('keeps the floor under the pointer, turned by %f and tilted by %f', (around, over) => {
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
    expect([lost.x, lost.z]).toEqual([20 + BEYOND, -BEYOND])
    const far = slide(slide(opening, 1e6, 0, 20, 12), 0, 1e6, 20, 12)
    for (const [at, size] of [[far.x, 20], [far.z, 12]] as const) expect([-BEYOND, size + BEYOND]).toContain(at)
    const low = tilted(10)
    expect(floorAt(low, 1.5, { right: 0, up: 1 })).toBeNull()
    expect(drag(low, 1.5, { x: 3, z: 3 }, { right: 0, up: 1 }, 20, 12)).toBe(low)
  })
  it('holds the floor from above only, not too far nor from too low', () => {
    const middle = { right: 0, up: 0 }
    expect(hold(opening, 1.5, middle, 20, 12)).toEqual({ x: expect.closeTo(10), z: expect.closeTo(6) })
    expect(hold(tilted(11), 1.5, middle, 20, 12)).not.toBeNull()
    for (const degrees of [9, 1, 0, -1, -30, -90]) expect(hold(tilted(degrees), 1.5, middle, 20, 12), `${degrees}`).toBeNull()
    const low = tilted(20)
    expect(floorAt(low, 1.5, { right: 0, up: 1 })).not.toBeNull() // there is floor, but beyond where one may go
    expect(hold(low, 1.5, { right: 0, up: 1 }, 20, 12)).toBeNull()
  })
  it.each([-90, -60, -25, 25, 60, 90])('slides the view with the hand, tilted by %d', (degrees) => {
    // The point looked at follows a move of a tenth of the screen, as Three.js shows it.
    const framing = { ...tilted(degrees), azimuth: 2.2 }
    const seen = onScreen(slide(framing, 0.1, 0.05, 20, 12), 1.5, framing.x, 0, framing.z)
    expect(seen.right * 1.5 / 2).toBeCloseTo(0.1, 1)
    expect(seen.up / 2).toBeCloseTo(0.05, 1)
    const less = onScreen(slide(framing, 0.001, 0.001, 20, 12), 1.5, framing.x, 0, framing.z)
    expect(less.right * 1.5 / 2).toBeCloseTo(0.001, 5)
    expect(less.up / 2).toBeCloseTo(0.001, 5)
  })
  it.each([0, 5, -5])('brings the ship closer or farther from the side, without a rush, tilted by %d', (degrees) => {
    const framing = tilted(degrees)
    const moved = slide(framing, 0, 0.1, 20, 12)
    const far = Math.hypot(moved.x - framing.x, moved.z - framing.z)
    expect(far).toBeGreaterThan(0.1)
    expect(far).toBeLessThan(framing.distance * 0.2)
    expect(onScreen(slide(framing, 0.001, 0, 20, 12), 1.5, framing.x, 0, framing.z).right * 1.5 / 2).toBeCloseTo(0.001, 5)
  })
  it('turns from straight above to straight below without a jump', () => {
    const camera = new PerspectiveCamera()
    const [place, turn] = [new Vector3(), camera.quaternion.clone()]
    for (let degrees = 90; degrees >= -90; degrees -= 0.25) {
      const framing = { ...tilted(degrees), distance: CLOSEST }
      aim(camera, framing, 1.5, framing.azimuth, clearOf(ship, framing, framing.azimuth))
      if (degrees < 90) {
        expect(camera.quaternion.angleTo(turn)).toBeLessThan(0.01)
        expect(camera.position.distanceTo(place), `${degrees}`).toBeLessThan(0.5)
      }
      place.copy(camera.position)
      turn.copy(camera.quaternion)
    }
    expect(camera.position.y).toBeLessThan(-2)
  })
  it('never enters the ship, and finds the distance chosen again', () => {
    const inside = ([x, y, z]: readonly number[]) => [x, y, z].every((at, axis) => (at as number) > (ship.low[axis] as number) + 1e-6 && (at as number) < (ship.high[axis] as number) - 1e-6)
    const camera = new PerspectiveCamera()
    for (const x of [-40, -3, 0, 10, 20, 60]) for (const z of [-40, 0, 6, 52]) for (const distance of [3, 8, 20, 60])
      for (let azimuth = 0; azimuth < 6.3; azimuth += 0.3) for (let degrees = -90; degrees <= 90; degrees += 7.5) {
        const framing = { ...tilted(degrees), x, z, distance, azimuth }
        const shown = clearOf(ship, framing, azimuth)
        aim(camera, framing, 1.5, azimuth, shown)
        if (inside(camera.position.toArray())) throw new Error(`in the ship: ${JSON.stringify(framing)}`)
        if (shown < distance) throw new Error('it only moves back')
        const free = new Vector3().subVectors(camera.position, new Vector3(x, 0, z)).normalize().multiplyScalar(distance).add(new Vector3(x, 0, z))
        if (shown !== distance && !inside(free.toArray())) throw new Error('it moves back without need')
      }
    expect(clearOf(ship, opening, opening.azimuth)).toBe(opening.distance)
    const close = { ...opening, distance: CLOSEST }
    expect(clearOf(ship, { ...close, tilt: -0.1 }, close.azimuth)).toBeGreaterThan(CLOSEST)
    expect(clearOf(ship, close, close.azimuth)).toBe(CLOSEST)
  })
  it('goes farther from what one sees, not from what was chosen', () => {
    const close = { ...tilted(-5), distance: CLOSEST }
    const shown = clearOf(ship, close, close.azimuth)
    expect(zoom(close, 1.1, shown).distance).toBeCloseTo(shown * 1.1)
    expect(zoom({ ...close, distance: 5 }, 0.9, shown).distance).toBeCloseTo(4.5)
  })
  it('never cuts the ship nor its far end', () => {
    const camera = new PerspectiveCamera()
    for (const x of [-40, 10, 60]) for (const distance of [CLOSEST, 20, FARTHEST]) for (const degrees of [-90, -30, -3, 0, 3, 30, 90]) for (let azimuth = 0; azimuth < 6.3; azimuth += 0.5) {
      const framing = { ...tilted(degrees), x, distance, azimuth }
      const shown = clearOf(ship, framing, azimuth)
      const away = awayFrom(ship, framing, azimuth, shown)
      aim(camera, framing, 2.4, azimuth, shown, 0.3 + away)
      const nearest = camera.position.clone().clamp(new Vector3(...ship.low), new Vector3(...ship.high))
      expect(nearest.distanceTo(camera.position)).toBeCloseTo(away)
      // The corners of the near plane are the farthest from the eye: still not in the hull.
      expect(camera.near * Math.hypot(1, 0.3153, 0.3153 * 2.4)).toBeLessThan(0.3 + away)
      for (const corner of [ship.low, ship.high]) expect(new Vector3(...corner).distanceTo(camera.position)).toBeLessThan(camera.far)
    }
  })
})
