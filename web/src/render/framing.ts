// Where the camera looks from (ADR 0015, ADR 0024). Plain numbers, tested without WebGL.

export interface Framing {
  /** Point the camera looks at and turns around, at the height of the floor. It may be beside the deck. */
  readonly x: number
  readonly z: number
  /** Tiles from this point to the camera, as chosen: the ship may keep it farther, see clearOf. */
  readonly distance: number
  /** Direction of the camera around the ship, in radians. Not brought back to one turn: a turn never goes backwards. */
  readonly azimuth: number
  /** Angle of the camera above the floor, in radians. Under it, less than 0. */
  readonly tilt: number
}

/** A place on the screen, from its centre: right goes from -1 to 1, up too. */
export interface Pointer {
  readonly right: number
  readonly up: number
}

/** A part of the window, in pixels from its top left: what is over the view, or what is left free of it. */
export interface Rect {
  readonly left: number
  readonly top: number
  readonly right: number
  readonly bottom: number
}

/** The size of the window, in pixels. */
export interface Size {
  readonly width: number
  readonly height: number
}

/** Angle seen from top to bottom, in radians: narrow, so that the edges are not stretched. */
export const FIELD = (35 * Math.PI) / 180
export const CLOSEST = 3
export const FARTHEST = 150
export const LOWEST = -Math.PI / 2
export const HIGHEST = Math.PI / 2
/** Tiles the point looked at may go beyond the edges of the deck. */
export const BEYOND = 40
/** The least tilt that holds the floor under the pointer. Lower, a pixel is worth too much floor. */
export const HOLDS = (10 * Math.PI) / 180
/** Under this angle, the ship seen from the side follows the hand up and down less and less, or it would rush. */
const SIDE = Math.sin((20 * Math.PI) / 180)

/** Half the height seen at a distance of 1. */
export const HALF = Math.tan(FIELD / 2)
/** Height of the walls, seen when the game opens. */
const TOP = 1
/** Share of the screen the deck takes when the game opens. */
const FILLED = 0.9
/** Share of the room left that the deck takes from above, to be drawn on. */
const FILLED_ABOVE = 0.93
/** The least width, and twice the least height, where the deck is worth drawing on: a cell then has 2 pixels or so. */
const LEAST = 240

/** Where the game opens from: the bow at the lower right, and the planet beside the ark in sight at the upper right (ADR 0039). */
const OPENING = (24 * Math.PI) / 180

/** The view of the opening: a whole deck, whatever the shape of the screen (width divided by height). */
export function frameDeck(width: number, depth: number, aspect: number): Framing {
  const view = { x: width / 2, z: depth / 2, distance: 0, azimuth: OPENING, tilt: Math.PI / 5 }
  const { right, up, ahead } = axes(view)
  let distance = CLOSEST
  for (const x of [-width / 2, width / 2])
    for (const z of [-depth / 2, depth / 2])
      for (const y of [0, TOP]) {
        const across = Math.abs(x * right[0] + z * right[2]) / aspect
        const tall = Math.abs(x * up[0] + y * up[1] + z * up[2])
        distance = Math.max(distance, Math.max(across, tall) / (HALF * FILLED) - (x * ahead[0] + y * ahead[1] + z * ahead[2]))
      }
  return { ...view, distance: Math.min(distance, FARTHEST) }
}

/** What is left of the window between what is over its top and what is over its bottom. */
export function roomIn({ width, height }: Size, over: readonly Rect[]): Rect {
  let [top, bottom] = [0, height]
  for (const one of over)
    if (one.top + one.bottom < height) top = Math.max(top, one.bottom)
    else bottom = Math.min(bottom, one.top)
  return { left: 0, top, right: width, bottom }
}

/** From straight above, the bow to the right: the whole deck in the middle of the room left. When there is hardly any, in the whole window. The turn is the shortest from the azimuth shown. */
export function frameAbove(width: number, depth: number, window: Size, room: Rect, shown: number): Framing {
  const { left, top, right, bottom } = Math.min(room.right - room.left, 2 * (room.bottom - room.top)) < LEAST ? { left: 0, top: 0, right: window.width, bottom: window.height } : room
  const pixels = window.height / 2 / HALF // for a tangent of 1
  const distance = Math.min(FARTHEST, TOP + pixels * Math.max(width / ((right - left) * FILLED_ABOVE), depth / ((bottom - top) * FILLED_ABOVE)))
  const tiles = (distance - TOP) / pixels // of a pixel
  const [aside, under] = [((left + right - window.width) / 2) * tiles, ((top + bottom - window.height) / 2) * tiles]
  return { x: width / 2 - aside, z: depth / 2 - under, distance, azimuth: Math.round(shown / (2 * Math.PI)) * 2 * Math.PI, tilt: HIGHEST }
}

/** Comes closer or goes farther. Going farther starts from the distance shown, when the ship keeps the camera away. */
export function zoom(framing: Framing, factor: number, shown = framing.distance): Framing {
  return { ...framing, distance: clamp((factor > 1 ? shown : framing.distance) * factor, CLOSEST, FARTHEST) }
}

/** What the camera stays out of: a box around the hull, on the axes of the ship. */
export interface Box {
  readonly low: Axis
  readonly high: Axis
}

/** The distance shown: the one chosen, or where the line of the camera leaves the box when that is inside. From a point
 * in the box, this never jumps: the line leaves it only once. From beside the ship, the camera goes past it at once. */
export function clearOf({ low, high }: Box, { x, z, distance, tilt }: Framing, azimuth: number): number {
  const level = Math.cos(tilt)
  let enters = -Infinity
  let leaves = Infinity
  for (let axis = 0; axis < 3; axis++) {
    const from = axis === 0 ? x : axis === 1 ? 0 : z
    const way = axis === 0 ? Math.sin(azimuth) * level : axis === 1 ? Math.sin(tilt) : Math.cos(azimuth) * level
    const [least, most] = [low[axis] as number, high[axis] as number]
    if (Math.abs(way) < 1e-9) {
      if (from <= least || from >= most) return distance // beside the box all along
      continue
    }
    const [one, other] = [(least - from) / way, (most - from) / way]
    enters = Math.max(enters, Math.min(one, other))
    leaves = Math.min(leaves, Math.max(one, other))
  }
  return enters < leaves && distance > enters && distance < leaves ? leaves : distance
}

/** Tiles from the camera to the box, 0 in it. */
export function awayFrom({ low, high }: Box, { x, z, tilt }: Framing, azimuth: number, distance: number): number {
  const level = Math.cos(tilt) * distance
  const [atX, atY, atZ] = [x + Math.sin(azimuth) * level, Math.sin(tilt) * distance, z + Math.cos(azimuth) * level]
  return Math.hypot(Math.max(low[0] - atX, 0, atX - high[0]), Math.max(low[1] - atY, 0, atY - high[1]), Math.max(low[2] - atZ, 0, atZ - high[2]))
}

/** Turns around the point looked at, and tilts, by angles in radians. */
export function orbit(framing: Framing, around: number, over: number): Framing {
  return { ...framing, azimuth: framing.azimuth + around, tilt: clamp(framing.tilt + over, LOWEST, HIGHEST) }
}

/** The point of the floor under the pointer, or the one at some height above it. Null in the sky and from below. */
export function floorAt(framing: Framing, aspect: number, pointer: Pointer, height = 0): { x: number; z: number } | null {
  const { right, up, ahead } = axes(framing)
  const across = pointer.right * HALF * aspect
  const tall = pointer.up * HALF
  const down = -(ahead[1] + up[1] * tall)
  if (framing.tilt <= 0 || down <= 1e-6) return null
  const far = Math.max(0, Math.sin(framing.tilt) * framing.distance - height) / down // the camera itself when it is lower
  return {
    x: framing.x - ahead[0] * framing.distance + (ahead[0] + right[0] * across + up[0] * tall) * far,
    z: framing.z - ahead[2] * framing.distance + (ahead[2] + right[2] * across + up[2] * tall) * far,
  }
}

/** The floor taken by the pointer. Null when the view slides instead: in the sky, too far, from too low or from below. */
export function hold(framing: Framing, aspect: number, pointer: Pointer, width: number, depth: number): { x: number; z: number } | null {
  const floor = framing.tilt < HOLDS ? null : floorAt(framing, aspect, pointer)
  return floor && within(floor.x, width) === floor.x && within(floor.z, depth) === floor.z ? floor : null
}

/** Moves the deck so that a point of its floor comes under the pointer. Beyond what can be taken, nothing moves. */
export function drag(framing: Framing, aspect: number, held: { x: number; z: number }, pointer: Pointer, width: number, depth: number): Framing {
  const under = hold(framing, aspect, pointer, width, depth)
  if (!under) return framing
  return {
    ...framing,
    x: within(framing.x + held.x - under.x, width),
    z: within(framing.z + held.z - under.z, depth),
  }
}

/** Slides the view with the hand, by a move in heights of the screen: the point looked at follows it. That point stays at
 * the height of the floor: from the side, a move up or down brings the ship closer or farther. */
export function slide(framing: Framing, right: number, up: number, width: number, depth: number): Framing {
  const [sinA, cosA, sinT] = [Math.sin(framing.azimuth), Math.cos(framing.azimuth), Math.sin(framing.tilt)]
  const pace = 2 * HALF * framing.distance
  const across = right * pace
  const along = (up * pace) / ((sinT < 0 ? -1 : 1) * Math.max(Math.abs(sinT), SIDE))
  return {
    ...framing,
    x: within(framing.x - across * cosA + along * sinA, width),
    z: within(framing.z + across * sinA + along * cosA, depth),
  }
}

/** Keeps the point looked at around the deck. */
export function within(value: number, size: number): number {
  return clamp(value, -BEYOND, size + BEYOND)
}

export type Axis = readonly [x: number, y: number, z: number]

/** The directions of the screen in the world. */
export function axes({ azimuth, tilt }: Pick<Framing, 'azimuth' | 'tilt'>): { right: Axis; up: Axis; ahead: Axis } {
  const [sinA, cosA, sinT, cosT] = [Math.sin(azimuth), Math.cos(azimuth), Math.sin(tilt), Math.cos(tilt)]
  return { right: [cosA, 0, -sinA], up: [-sinA * sinT, cosT, -cosA * sinT], ahead: [-sinA * cosT, -sinT, -cosA * cosT] }
}

function clamp(value: number, least: number, most: number): number {
  return Math.min(most, Math.max(least, value))
}
