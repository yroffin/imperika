import { PerspectiveCamera, Vector3 } from 'three'
import { expect, it } from 'vitest'
import { FIELD, HALF } from './framing'
import { ALONE, HIGHEST, LOWEST, NAME, openFlat, openRound, pixelsAt, placed, READABLE, seenAt, type Size, Turning, UNFOLDS } from './tree-turn'

const size: Size = { tall: 5.7, around: 1.9, across: 14 }
const vast: Size = { tall: 13.3, around: 4.5, across: 46 }
const made = (flat = false, of = size) => new Turning(of, 1400, 850, flat, null)
/** Images of 20 ms. */
const live = (turning: Turning, seconds: number, { flat = false, rests = false, moves = true } = {}) => {
  for (let i = 0; i < Math.round(seconds * 50); i++) turning.advance(0.02, flat, rests, moves, 0)
  return { ...turning.shown, fold: turning.fold }
}

it('opens on the whole tree, whatever the shape of the window', () => {
  for (const [width, height] of [[1400, 850], [900, 900], [700, 1200], [2560, 1080]] as const) for (const one of [size, vast]) {
    const pose = openRound(one, width / height)
    const points = new Float32Array(Array.from({ length: 16 }, (_, i) => [0, one.tall].flatMap((y) => [one.around * Math.sin((i * Math.PI) / 8), y, one.around * Math.cos((i * Math.PI) / 8)])).flat())
    const seen = new Float32Array(points.length)
    seenAt(seen, { now: points }, pose, 0, width, height)
    for (let i = 0; i < seen.length; i += 3) {
      expect(seen[i]).toBeGreaterThan(0)
      expect(seen[i]).toBeLessThan(width)
      expect(seen[i + 1]).toBeGreaterThan(height * 0.05)
      expect(seen[i + 1]).toBeLessThan(height * 0.95)
    }
  }
})
it('opens between what is at the top and at the bottom, beside the panels', () => {
  const over = { top: 72, right: 380, bottom: 108, left: 360 }
  for (const [width, height] of [[1400, 850], [1366, 768], [1024, 640], [1920, 1080]] as const) for (const flat of [false, true]) {
    const turning = new Turning(size, width, height, flat, null, over)
    const points = new Float32Array(Array.from({ length: 16 }, (_, i) => [0, size.tall].flatMap((y) => (flat ? [0, y, 0] : [size.around * Math.sin((i * Math.PI) / 8), y, size.around * Math.cos((i * Math.PI) / 8)]))).flat())
    const seen = new Float32Array(points.length)
    seenAt(seen, { now: points }, turning.shown, turning.aside, width, height, turning.lift)
    for (let i = 0; i < seen.length; i += 3) {
      const [x, y] = [seen[i] as number, seen[i + 1] as number]
      expect([x > over.left, x < width - over.right, y > over.top, y < height - over.bottom], `${width} by ${height}: ${x}, ${y}`).toEqual([true, true, true, true])
    }
  }
})
it('opens flat with names that one can read, and all of it when it fits', () => {
  const small = openFlat(size, 1400 / 850, 850, { x: 5, y: 0 })
  expect([small.x, small.y, small.tilt]).toEqual([0, size.tall / 2, 0])
  expect(size.across / 2).toBeLessThan(HALF * small.distance * (1400 / 850))
  // Too large to be read whole: around the one looked for, without going beyond its edges.
  const large = openFlat(vast, 1400 / 850, 850, { x: 100, y: 0 })
  expect(NAME * pixelsAt(large.distance, 850)).toBeGreaterThanOrEqual(READABLE - 1e-6)
  expect(large.x).toBeGreaterThan(1)
  expect(large.x + HALF * large.distance * (1400 / 850)).toBeCloseTo(vast.across / 2)
})
it('turns with the hand at once, and tilts no farther than its limits', () => {
  const turning = made()
  live(turning, 0.02, { rests: true })
  const { turn } = turning.shown
  turning.drag(0.5, 0)
  expect(turning.shown.turn - turn).toBeCloseTo(Math.PI / 2) // half the height of the window
  turning.drag(0, 10)
  expect(turning.shown.tilt).toBeCloseTo(HIGHEST)
  turning.drag(0, -10)
  expect(turning.shown.tilt).toBeCloseTo(LOWEST)
})
it('turns by a quarter, gently, and comes back to the view of the opening', () => {
  const turning = made()
  const opening = { ...turning.shown }
  turning.quarter(1)
  expect(live(turning, 0.1).turn).toBeLessThan(1)
  expect(live(turning, 2).turn).toBeCloseTo(Math.PI / 2, 2)
  turning.drag(2, 0.1)
  turning.zoom(0.5)
  live(turning, 1)
  turning.back(null)
  const back = live(turning, 3, { rests: true })
  expect(Math.cos(back.turn)).toBeCloseTo(1, 3)
  expect([back.tilt, back.distance, back.x, back.y].map((n) => n.toFixed(2))).toEqual([opening.tilt, opening.distance, opening.x, opening.y].map((n) => n.toFixed(2)))
})
it('goes nearer and farther with the wheel, but never into the tree', () => {
  const turning = made()
  const { distance } = turning.shown
  turning.zoom(0.8)
  expect(live(turning, 2).distance).toBeCloseTo(distance * 0.8, 1)
  for (let i = 0; i < 100; i++) turning.zoom(0.8)
  expect(live(turning, 3).distance).toBeGreaterThan(size.around + 2)
  for (let i = 0; i < 100; i++) turning.zoom(1.2)
  expect(live(turning, 3).distance).toBeLessThan(distance * 2)
})
it('goes nearer to what is under the pointer', () => {
  for (const flat of [false, true]) {
    const turning = made(flat)
    // A point at the front of the round tree, or of the plane, above the middle of the view.
    const from = { ...turning.shown }
    const y = from.y + 0.5 * HALF * from.distance
    turning.zoom(0.8, 0.4, 0.5)
    const to = live(turning, 3, { flat, rests: true })
    expect(to.y).toBeGreaterThan(from.y)
    expect((y - to.y) / (HALF * to.distance)).toBeCloseTo(0.5, 2)
    expect(to.x > 0).toBe(flat)
    for (let i = 0; i < 40; i++) turning.zoom(0.9, 0, 1)
    expect(live(turning, 3, { flat, rests: true }).y).toBeLessThanOrEqual(size.tall + 0.01)
  }
})
it('turns slowly when it is left alone, and stays when one is chosen', () => {
  const turning = made()
  const turned = live(turning, 10).turn
  expect(turned).toBeGreaterThan(0.3)
  expect(turned).toBeLessThan(1)
  turning.drag(0, 0)
  const touched = live(turning, 1).turn
  expect(live(turning, ALONE - 1.5).turn).toBeCloseTo(touched, 3)
  expect(live(turning, 6).turn).toBeGreaterThan(touched + 0.1)
  const { turn } = live(turning, 1, { rests: true })
  expect(live(turning, 20, { rests: true }).turn).toBeCloseTo(turn, 2)
})
it('brings the one chosen to the front by the shortest side, in sight', () => {
  const turning = made()
  turning.quarter(1)
  live(turning, 2)
  turning.bring(3, 6, 0)
  const { turn } = live(turning, 3, { rests: true })
  expect(Math.cos(turn + 3)).toBeCloseTo(1, 4)
  expect(Math.abs(turn - Math.PI / 2)).toBeLessThanOrEqual(Math.PI)
})
it('unfolds on its plane, facing the eye, and folds again as it was', () => {
  const turning = made()
  turning.quarter(1)
  const round = live(turning, 3, { rests: true })
  const half = live(turning, UNFOLDS / 2, { flat: true, rests: true })
  expect(half.fold).toBeGreaterThan(0.3)
  expect(half.fold).toBeLessThan(0.7)
  const flat = live(turning, 3, { flat: true })
  expect([flat.fold, flat.tilt].map((n) => n.toFixed(3))).toEqual(['1.000', '0.000'])
  turning.quarter(1)
  turning.drag(0.1, 0) // it slides there, and does not turn
  expect(live(turning, 1, { flat: true }).x).toBeLessThan(-0.5)
  const again = live(turning, 3, { rests: true })
  expect(again.fold).toBe(0)
  expect(again.turn).toBeCloseTo(round.turn, 2)
})
it('does nothing by itself with reduced motion, and goes at once where it is asked to', () => {
  const turning = made(true)
  expect(turning.fold).toBe(1) // it opens flat
  expect(live(turning, 0.02, { moves: false }).fold).toBe(0)
  const { turn } = turning.shown
  expect(live(turning, 60, { moves: false }).turn).toBe(turn)
  turning.quarter(-1)
  expect(live(turning, 0.02, { moves: false }).turn).toBeCloseTo(turn - Math.PI / 2)
})
it('tells where each is in the window as the camera shows it', () => {
  const [ring, flat] = [new Float32Array([1, 2, 1.5, -1.2, 4, 0.3]), new Float32Array([-3, 2, 0, 5, 4, 0])]
  const places = { ring, flat, now: new Float32Array(6) }
  const pose = { turn: 0.7, tilt: 0.3, distance: 12, x: 0.4, y: 2.5 }
  const seen = new Float32Array(6)
  const camera = new PerspectiveCamera((FIELD * 180) / Math.PI, 1400 / 850, 0.1, 100)
  camera.position.set(pose.x, pose.y + Math.sin(pose.tilt) * pose.distance, Math.cos(pose.tilt) * pose.distance)
  camera.rotation.set(-pose.tilt, 0, 0)
  camera.setViewOffset(1400, 850, 150, 20, 1400, 850)
  camera.updateMatrixWorld()
  for (const fold of [0, 0.4, 1]) {
    placed(places, pose.turn, fold)
    seenAt(seen, places, pose, 300, 1400, 850, 40)
    for (const i of [0, 3]) {
      const point = new Vector3(...places.now.slice(i, i + 3) as unknown as [number, number, number]).project(camera)
      expect(seen[i]).toBeCloseTo(((point.x + 1) / 2) * 1400, 1)
      expect(seen[i + 1]).toBeCloseTo(((1 - point.y) / 2) * 850, 1)
    }
  }
  expect([...places.now].map((n) => n.toFixed(3))).toEqual([...flat].map((n) => n.toFixed(3)))
  // A turn takes what is at the front to the right, as the hand does.
  placed({ ring: new Float32Array([0, 0, 1]), flat, now: seen.subarray(0, 3) }, 0.1, 0)
  expect(seen[0]).toBeGreaterThan(0)
})
