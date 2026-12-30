import { Color, Mesh, MeshBasicMaterial, PerspectiveCamera, Raycaster, Vector2, Vector3 } from 'three'
import { expect, it } from 'vitest'
import type { Deck } from '../api/contract'
import { aim } from './camera'
import { type Axis, BEYOND, type Box, clearOf, type Framing } from './framing'
import { hullGeometry } from './hull'
import { type Ball, glide, hides, lookAt, type Panel, type Scenery, shapeOf, SUN } from './look'

const rows = Array.from({ length: 48 }, (_, z) => {
  const cut = Math.max(0, 10 - Math.min(z, 47 - z))
  return ' '.repeat(cut) + '#'.repeat(80 - 2 * cut) + ' '.repeat(cut)
})
const deck: Deck = { width: 80, depth: 48, rows, things: [] }
const geometry = hullGeometry(deck, () => new Color(1, 1, 1))
const mesh = new Mesh(geometry, new MeshBasicMaterial())
const hull = shapeOf(geometry.getAttribute('position').array)
geometry.computeBoundingBox()
const { min, max } = geometry.boundingBox ?? { min: new Vector3(), max: new Vector3() }
const ship: Box = { low: [min.x - 0.3, min.y - 0.3, min.z - 0.3], high: [max.x + 0.3, max.y + 0.3, max.z + 0.3] }

const panel = (left: number, top: number, width: number, height: number): Panel => ({ left, top, right: left + width, bottom: top + height })
const scenery = (width: number, height: number, panels: readonly Panel[]): Scenery => ({ width, height, panels, ship, hull, deck: { width: 20, depth: 12 } })
/** The band, the button of the voyage, the bar and the buttons of the view, as a browser places them. */
const always = (width: number, height: number) => [panel(0, 0, width, 58), panel(width / 2 - 145, 0, 290, 72), panel(width / 2 - 224, height - 108, 448, 88), panel(width - 230, height - 78, 210, 58)]
/** The panel of someone, at the bottom left, and one at the right. */
const someone = (width: number, height: number) => panel(20, height - (width < 1800 ? 116 : 20) - 194, 400, 194)
const stock = (width: number, height: number) => panel(width - 420, 84, 400, Math.min(514, height - 204))
/** What is to be decided, at the left: the most there can be, and the button in its place. */
const list = panel(20, 84, 320, 322)
const folded = panel(20, 84, 134, 40)
/** The windows, with what is over the view where it is. */
const windows: Record<string, Scenery> = {
  'a window': scenery(1400, 850, [...always(1400, 850), list]),
  'a window with someone': scenery(1366, 768, [...always(1366, 768), list, someone(1366, 768)]),
  'a large window with the stock': scenery(1920, 1080, [...always(1920, 1080), list, stock(1920, 1080)]),
  'a wide window with the stock': scenery(2560, 1080, [...always(2560, 1080), list, stock(2560, 1080)]),
  'a low window': scenery(1024, 640, [...always(1024, 640), list]),
  'a low window with someone': scenery(1024, 640, [...always(1024, 640), folded, someone(1024, 640)]),
  'a phone': scenery(390, 780, [panel(0, 0, 390, 112), panel(8, 708, 374, 64), panel(8, 120, 118, 36), panel(188, 656, 194, 44)]),
  'a phone on its side': scenery(844, 390, [panel(0, 0, 844, 50), panel(240, 318, 364, 64), panel(8, 332, 118, 36), panel(642, 266, 194, 44)]),
}
const way = (around: number, high: number): Axis => [Math.cos(high) * Math.cos(around), Math.sin(high), Math.cos(high) * Math.sin(around)]
const camera = new PerspectiveCamera()
const raycaster = new Raycaster()

/** The faults of a view, looked for with Three.js and rays: not with what computed it. */
function faults({ way, radius }: Ball, { width, height, panels }: Scenery, framing: Framing): string[] {
  const distance = clearOf(ship, framing, framing.azimuth)
  aim(camera, framing, width / height, framing.azimuth, distance)
  camera.updateMatrixWorld()
  const centre = new Vector3(...way)
  const side = new Vector3(0, 1, 0).cross(centre).normalize()
  const other = side.clone().cross(centre)
  const found: string[] = []
  for (let i = 0; i <= 12; i++) {
    const edge = i === 12 ? 0 : radius
    const point = centre.clone().multiplyScalar(Math.cos(edge)).addScaledVector(side, Math.sin(edge) * Math.cos(i)).addScaledVector(other, Math.sin(edge) * Math.sin(i))
    const seen = point.add(camera.position).project(camera)
    const [x, y] = [((seen.x + 1) / 2) * width, ((1 - seen.y) / 2) * height]
    if (seen.z > 1 || x < 0 || x > width || y < 0 || y > height) found.push('out of the window')
    if (panels.some(({ left, right, top, bottom }) => x > left && x < right && y > top && y < bottom)) found.push('under a panel')
    raycaster.setFromCamera(new Vector2(seen.x, seen.y), camera)
    if (raycaster.intersectObject(mesh).length > 0) found.push('behind the ship')
  }
  const share = hull.filter((point) => {
    const seen = new Vector3(...point).project(camera)
    return Math.abs(seen.x) < 1 && Math.abs(seen.y) < 1 && seen.z < 1
  }).length / hull.length
  if (share < 0.14) found.push(`the ship is out of sight: ${share}`)
  if (framing.x < -BEYOND || framing.x > 20 + BEYOND || framing.z < -BEYOND || framing.z > 12 + BEYOND) found.push('the point looked at is too far')
  return found
}

// The planet to reach goes from the horizon to 25 degrees under it, and is the largest at the end. Any height is tried all the same, and it in orbit below.
// In two halves, with time to spare: they are heavy, and the machine may be busy.
const halves = { 'near the horizon': [0, -13, -26, -39], 'far under it': [-52, -65, -78, -86] }
// With someone in a low window, only the heights that a planet has: 25 degrees under the horizon at most. Farther, there may be no place, and the panel closes: the view is then the one of a low window.
const cases = Object.entries(windows).flatMap(([name, scenery]) => Object.entries(halves).filter(([where]) => name !== 'a low window with someone' || where === 'near the horizon').map(([where, heights]) => ({ name, scenery, where, heights })))
it.each(cases)('shows the planet and a part of the ship, in $name, $where', { timeout: 20_000 }, ({ scenery, heights }) => {
  const wrong: string[] = []
  for (const high of heights)
    for (let around = -180; around < 180; around += 30) {
      const ball = { way: way((around * Math.PI) / 180, (high * Math.PI) / 180), radius: high === 0 ? 0.002 : ((high < -40 ? 7.3 : 4.8) * Math.PI) / 180 }
      const framing = lookAt(ball, scenery, 0)
      if (!framing) wrong.push(`${high}/${around}: none`)
      else wrong.push(...faults(ball, scenery, framing).map((fault) => `${high}/${around}: ${fault}`))
    }
  expect(wrong).toEqual([])
})
it('turns by the shortest side', () => {
  const ball = { way: way(1, -0.6), radius: 0.08 }
  const view = windows['a window'] as Scenery
  for (const shown of [-20, 0, 9]) expect(Math.abs((lookAt(ball, view, shown)?.azimuth ?? NaN) - shown)).toBeLessThanOrEqual(Math.PI)
})
it('finds the planet in orbit, right on the left and level with the deck', () => {
  const ball: Ball = { way: way(-Math.PI / 2, 0), radius: Math.asin(1 / 12) }
  for (const [name, scenery] of Object.entries(windows)) {
    const framing = lookAt(ball, scenery, 0.42)
    expect(framing ? faults(ball, scenery, framing) : ['none'], name).toEqual([])
  }
})
it('knows when the ship comes in front', () => {
  const view = windows['a window'] as Scenery
  const above: Framing = { x: 10, z: 6, distance: 40, azimuth: 0.7, tilt: 0.6 }
  expect(hides(above, view, 0, 0)).toBe(true)
  expect(hides(above, view, -650, 400)).toBe(false)
})
it('goes gently from a view to another', () => {
  const [from, to] = [{ x: 0, z: 0, distance: 30, azimuth: 0, tilt: 0 }, { x: 10, z: -10, distance: 50, azimuth: 2, tilt: -1 }]
  const shown = { ...from }
  glide(shown, from, to, 0)
  expect(shown).toEqual(from)
  glide(shown, from, to, 0.05)
  expect(shown.x).toBeLessThan(0.1)
  glide(shown, from, to, 0.5)
  expect(shown).toEqual({ x: 5, z: -5, distance: 40, azimuth: 1, tilt: -0.5 })
  glide(shown, from, to, 1)
  expect(shown).toEqual(to)
})
it('finds a view of the Sun, a point at the horizon, wherever the bow is', { timeout: 20_000 }, () => {
  expect(SUN).toEqual([1, 0, 0])
  const wrong: string[] = []
  for (const [name, scenery] of Object.entries(windows))
    for (let bow = 0; bow < 360; bow += 45) {
      const ball = { way: way((-bow * Math.PI) / 180, 0), radius: 0.002 }
      const framing = lookAt(ball, scenery, 0)
      wrong.push(...(framing ? faults(ball, scenery, framing) : ['none']).map((fault) => `${name}, ${bow}: ${fault}`))
    }
  expect(wrong).toEqual([])
})
