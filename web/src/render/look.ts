import { type Axis, axes, type Box, clearOf, FARTHEST, type Framing, frameDeck, HALF, type Rect, type Size, within } from './framing'
import { enclose, type Point } from './hull'

// Where to look from to see a planet with a part of the ship (ADR 0025). Plain numbers, tested without WebGL.

/** What to look at: a planet of the system, by its id, or the Sun, whose name has a space, as no id has. */
export type Target = string
export const TO_THE_SUN: Target = 'the sun'

/** What the planet must be clear of, and the ship in sight of. */
export interface Scenery {
  /** The size of the window, in pixels. */
  readonly width: number
  readonly height: number
  /** The panels over the view, in pixels from the top left. */
  readonly panels: readonly Panel[]
  readonly ship: Box
  /** Points of the hull, enough for its shape. */
  readonly hull: readonly Axis[]
  /** The size of the deck, in tiles. */
  readonly deck: { readonly width: number; readonly depth: number }
}

export type Panel = Rect

/** Something round in the sky, seen from the ship: its direction, and its radius in radians. */
export interface Ball {
  readonly way: Axis
  readonly radius: number
}

/** Where the Sun is, on the axes of a sky: every file of stars has it there (assets/sky). */
export const SUN: Axis = [1, 0, 0]

/** Where the planet to reach is on the left of the ship as the ark comes, before it goes up to the horizon, 25 degrees under it: the server puts it there (simulation.md). */
const COMES: Ball = { way: [0, -Math.sin((25 * Math.PI) / 180), -Math.cos((25 * Math.PI) / 180)], radius: Math.asin(1 / 12) }
/** Pixels kept around the hull in the view of the opening: from what is over the view, and from that planet. */
const EDGE = 10
const APART = 40
/** How much farther than for the deck alone it may go. */
const FARTHER = 2

/** Pixels kept around the planet, and under it for its name. */
const MARGIN = 10
const NAME = 28
/** The least share of the hull in sight. */
const LEAST = 0.15
/** Where the planet is tried, from the centre of the window to its edges, and the ship, from its middle to aside. */
const PLACES = [0, -0.35, 0.35, -0.65, 0.65, -0.9, 0.9]
const AFAR = [1, 1.6, 2.5]
const ASIDE = [0.3, 0.6]
const AROUND = 8

/** The view of the opening: the whole hull in the room left between what is over the view, and the planet to reach clear of it. The turn and the tilt are those of the deck alone, so the planet does not
 * move on the screen: the eye goes farther, and the ship lower, in the middle of the room if it can. */
export function frameOpening(width: number, depth: number, hull: readonly Axis[], window: Size, room: Rect): Framing {
  const whole = frameDeck(width, depth, window.width / window.height)
  const scenery = { ...window, hull }
  const [high, low] = [window.height / 2 - room.top - EDGE, window.height / 2 - room.bottom + EDGE]
  const comes = placeOf(whole, window)
  const [sinA, cosA] = [Math.sin(whole.azimuth), Math.cos(whole.azimuth)]
  // Without a place for both, the ship comes first.
  for (const planet of comes ? [comes, null] : [null]) for (let distance = whole.distance; distance < whole.distance * FARTHER; distance *= 1.02)
    for (const lowered of [0, 0.5, 1]) {
      let framing = { ...whole, distance }
      for (let i = 0; i < 6; i++) {
        const points = projected(framing, scenery)
        if (!points) break
        const [least, most] = [Math.min(...points.map(({ z }) => z)), Math.max(...points.map(({ z }) => z))]
        const spare = high - low - (most - least)
        if (spare < 0 || points.some(({ x }) => Math.abs(x) > window.width / 2 - EDGE)) break
        const off = low + (spare / 2) * (1 - lowered) - least
        if (Math.abs(off) < 0.5) {
          if (planet && !apart(enclose(points), planet)) break
          return framing
        }
        // The point looked at slides along the floor: when it comes to the eye, the ship goes up.
        const slid = (off * 2 * HALF * distance) / window.height / Math.sin(whole.tilt)
        framing = { ...framing, x: framing.x + sinA * slid, z: framing.z + cosA * slid }
      }
    }
  return whole
}

/** The place of the planet to reach in the view of the opening. None where it is not whole in the window, as in a high one. */
function placeOf(framing: Framing, { width, height }: Size): Disc | null {
  const { right, up, ahead } = axes(framing)
  const [x, z, far] = [right, up, ahead].map((axis) => COMES.way.reduce((sum, way, i) => sum + way * (axis[i] as number), 0)) as [number, number, number]
  const pixels = height / 2 / HALF
  const disc = far > 0 ? discAt(COMES.radius, (x / far) * pixels, (z / far) * pixels, height) : null
  return disc && Math.abs(disc.x) + disc.radius <= width / 2 ? { ...disc, radius: disc.radius + APART } : null
}

/** The framing that shows the planet whole, clear of the ship and of the panels, with as much of the ship as it can. Null when there
 * is none. The turn is the shortest from the azimuth shown. */
export function lookAt(ball: Ball, scenery: Scenery, shown: number): Framing | null {
  const { width, height, deck, ship } = scenery
  const opening = frameDeck(deck.width, deck.depth, width / height)
  const moves = [{ x: 0, z: 0 }]
  for (const far of ASIDE)
    for (let i = 0; i < AROUND; i++) moves.push({ x: far * Math.cos((i * 2 * Math.PI) / AROUND), z: far * Math.sin((i * 2 * Math.PI) / AROUND) })
  let best: Framing | null = null
  let most = -Infinity
  for (const right of PLACES)
    for (const up of PLACES) {
      const disc = discAt(ball.radius, (right * width) / 2, (up * height) / 2, height)
      if (!disc || !clearOfPanels(disc, scenery)) continue
      const turned = turnedTo(ball.way, disc, height)
      if (!turned) continue
      for (const afar of AFAR) {
        const distance = Math.min(opening.distance * afar, FARTHEST)
        for (const move of moves) {
          const framing = { ...turned, distance, x: within(opening.x + move.x * distance, deck.width), z: within(opening.z + move.z * distance, deck.depth) }
          const from = { ...framing, distance: clearOf(ship, framing, framing.azimuth) }
          // From above one sees the crew; near and in the middle, the ship is at its best.
          const bonus = (framing.tilt > 0.15 && framing.tilt < 1.2 ? 0.3 : 0) - Math.hypot(move.x, move.z) * 0.3 - afar * 0.1
          if (1 + bonus <= most) continue
          const points = projected(from, scenery)
          if (!points) continue
          const share = inSight(points, scenery)
          if (share < LEAST || share + bonus <= most || !apart(enclose(points), disc)) continue
          most = share + bonus
          best = framing
        }
      }
    }
  return best && { ...best, azimuth: shown + Math.atan2(Math.sin(best.azimuth - shown), Math.cos(best.azimuth - shown)) }
}

/** Whether the ship hides the centre of the planet. */
export function hides(framing: Framing, scenery: Scenery, x: number, z: number): boolean {
  const points = projected(framing, scenery)
  return points !== null && !apart(enclose(points), { x, z, radius: 0 })
}

/** Goes from a framing to another, without a jolt at either end. It writes in the one given: called for each image. */
export function glide(into: { -readonly [K in keyof Framing]: Framing[K] }, from: Framing, to: Framing, made: number): void {
  const share = made * made * (3 - 2 * made)
  into.x = from.x + (to.x - from.x) * share
  into.z = from.z + (to.z - from.z) * share
  into.distance = from.distance + (to.distance - from.distance) * share
  into.azimuth = from.azimuth + (to.azimuth - from.azimuth) * share
  into.tilt = from.tilt + (to.tilt - from.tilt) * share
}

/** A disc on the screen, in pixels from its centre: x to the right, z up. */
interface Disc extends Point {
  readonly radius: number
}

/** A ball away from the centre of the screen looks larger, and drawn outwards: this disc holds all of it. */
function discAt(radius: number, x: number, z: number, height: number): Disc | null {
  const pixels = height / 2 / HALF // for a tangent of 1
  const off = Math.atan(Math.hypot(x, z) / pixels)
  if (off + radius > 1.4) return null
  return { x, z, radius: Math.max((Math.tan(off + radius) - Math.tan(off)) * pixels, 3) + MARGIN }
}

/** Whether the disc and its name under it are in the window, out of the panels. */
function clearOfPanels({ x, z, radius }: Disc, { width, height, panels }: Scenery): boolean {
  const [left, right, top, bottom] = [width / 2 + x - radius, width / 2 + x + radius, height / 2 - z - radius, height / 2 - z + radius + NAME]
  return left >= 0 && top >= 0 && right <= width && bottom <= height &&
    panels.every((panel) => right <= panel.left || left >= panel.right || bottom <= panel.top || top >= panel.bottom)
}

/** The angles of the camera that bring this way to this point of the screen. Null when no tilt does. */
function turnedTo([x, y, z]: Axis, at: Point, height: number): Pick<Framing, 'azimuth' | 'tilt'> | null {
  const across = (at.x / height) * 2 * HALF
  const tall = (at.z / height) * 2 * HALF
  // The height of the way only depends on the tilt: tall * cos(tilt) - sin(tilt).
  const long = Math.hypot(1, tall)
  const high = (y * Math.hypot(1, across, tall)) / Math.hypot(x, y, z) / long
  if (Math.abs(high) > 1) return null
  const phase = Math.atan2(1, tall)
  const tilt = [Math.acos(high) - phase, -Math.acos(high) - phase].find((angle) => Math.abs(angle) <= Math.PI / 2)
  if (tilt === undefined) return null
  const ahead = Math.cos(tilt) + tall * Math.sin(tilt)
  return { tilt, azimuth: Math.atan2(x, z) - Math.atan2(across, -ahead) }
}

/** The hull on the screen, in pixels from its centre. Null when a part of it is behind the camera. */
function projected(framing: Framing, { height, hull }: Pick<Scenery, 'height' | 'hull'>): Point[] | null {
  const { right, up, ahead } = axes(framing)
  const pixels = height / 2 / HALF
  const [atX, atY, atZ] = [framing.x - ahead[0] * framing.distance, -ahead[1] * framing.distance, framing.z - ahead[2] * framing.distance]
  const points: Point[] = []
  for (const [px, py, pz] of hull) {
    const [x, y, z] = [px - atX, py - atY, pz - atZ]
    const far = x * ahead[0] + y * ahead[1] + z * ahead[2]
    if (far < 0.5) return null
    points.push({ x: ((x * right[0] + z * right[2]) / far) * pixels, z: ((x * up[0] + y * up[1] + z * up[2]) / far) * pixels })
  }
  return points
}

/** The share of the hull in the window, out of the panels. */
function inSight(points: readonly Point[], { width, height, panels }: Scenery): number {
  let count = 0
  for (const point of points) {
    const [x, y] = [width / 2 + point.x, height / 2 - point.z]
    if (x > 0 && x < width && y > 0 && y < height && panels.every(({ left, right, top, bottom }) => x < left || x > right || y < top || y > bottom)) count++
  }
  return count / points.length
}

/** Whether a disc is out of a shape without hollows. */
function apart(shape: readonly Point[], { x, z, radius }: Disc): boolean {
  let inside = true
  for (let i = 0; i < shape.length; i++) {
    const [a, b] = [shape[i] as Point, shape[(i + 1) % shape.length] as Point]
    const [alongX, alongZ, toX, toZ] = [b.x - a.x, b.z - a.z, x - a.x, z - a.z]
    const share = Math.min(1, Math.max(0, (toX * alongX + toZ * alongZ) / (alongX * alongX + alongZ * alongZ)))
    if (Math.hypot(toX - alongX * share, toZ - alongZ * share) < radius) return false
    if (alongX * toZ - alongZ * toX < 0) inside = false
  }
  return !inside
}

/** The points of the hull that go the farthest, in many directions: from outside, they have its shape. */
export function shapeOf(positions: ArrayLike<number>): Axis[] {
  const kept = new Map<number, Axis>()
  const ways = 160
  for (let i = 0; i < ways; i++) {
    // Spread evenly on a ball.
    const [y, turn] = [1 - (2 * i + 1) / ways, i * Math.PI * (3 - Math.sqrt(5))]
    const [x, z] = [Math.sqrt(1 - y * y) * Math.cos(turn), Math.sqrt(1 - y * y) * Math.sin(turn)]
    let [farthest, most] = [0, -Infinity]
    for (let at = 0; at < positions.length; at += 3) {
      const far = (positions[at] as number) * x + (positions[at + 1] as number) * y + (positions[at + 2] as number) * z
      if (far > most) [farthest, most] = [at, far]
    }
    kept.set(farthest, [positions[farthest] as number, positions[farthest + 1] as number, positions[farthest + 2] as number])
  }
  return [...kept.values()]
}
