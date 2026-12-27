// Where the camera looks from (ADR 0015). Plain numbers, tested without WebGL.

export interface Framing {
  /** Point of the floor the camera looks at and turns around. */
  readonly x: number
  readonly z: number
  /** Tiles from this point to the camera. */
  readonly distance: number
  /** Direction of the camera around the ship, in radians. Not brought back to one turn: a turn never goes backwards. */
  readonly azimuth: number
  /** Angle of the camera above the floor, in radians. */
  readonly tilt: number
}

/** A place on the screen, from its centre: right goes from -1 to 1, up too. */
export interface Pointer {
  readonly right: number
  readonly up: number
}

/** Angle seen from top to bottom, in radians: narrow, so that the edges are not stretched. */
export const FIELD = (35 * Math.PI) / 180
export const CLOSEST = 3
export const FARTHEST = 150
export const LOWEST = (10 * Math.PI) / 180
export const HIGHEST = Math.PI / 2

/** Half the height seen at a distance of 1. */
export const HALF = Math.tan(FIELD / 2)
/** Height of the walls, seen when the game opens. */
const TOP = 1
/** Share of the screen the deck takes when the game opens. */
const FILLED = 0.9

/** The view of the opening: a whole deck, whatever the shape of the screen (width divided by height). */
export function frameDeck(width: number, depth: number, aspect: number): Framing {
  const view = { x: width / 2, z: depth / 2, distance: 0, azimuth: Math.PI / 4, tilt: Math.PI / 5 }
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

export function zoom(framing: Framing, factor: number): Framing {
  return { ...framing, distance: clamp(framing.distance * factor, CLOSEST, FARTHEST) }
}

/** Turns around the point looked at, and tilts, by angles in radians. */
export function orbit(framing: Framing, around: number, over: number): Framing {
  return { ...framing, azimuth: framing.azimuth + around, tilt: clamp(framing.tilt + over, LOWEST, HIGHEST) }
}

/** The point of the floor under the pointer, null in the sky. */
export function floorAt(framing: Framing, aspect: number, pointer: Pointer): { x: number; z: number } | null {
  const { right, up, ahead } = axes(framing)
  const across = pointer.right * HALF * aspect
  const tall = pointer.up * HALF
  const down = -(ahead[1] + up[1] * tall)
  if (down <= 1e-6) return null
  const far = (Math.sin(framing.tilt) * framing.distance) / down
  return {
    x: framing.x - ahead[0] * framing.distance + (ahead[0] + right[0] * across + up[0] * tall) * far,
    z: framing.z - ahead[2] * framing.distance + (ahead[2] + right[2] * across + up[2] * tall) * far,
  }
}

/** Moves the deck so that a point of its floor comes under the pointer. The point looked at stays on the deck. */
export function drag(framing: Framing, aspect: number, held: { x: number; z: number }, pointer: Pointer, width: number, depth: number): Framing {
  const under = floorAt(framing, aspect, pointer)
  if (!under) return framing
  return {
    ...framing,
    x: clamp(framing.x + held.x - under.x, 0, width),
    z: clamp(framing.z + held.z - under.z, 0, depth),
  }
}

type Axis = readonly [x: number, y: number, z: number]

/** The directions of the screen in the world. */
function axes({ azimuth, tilt }: Pick<Framing, 'azimuth' | 'tilt'>): { right: Axis; up: Axis; ahead: Axis } {
  const [sinA, cosA, sinT, cosT] = [Math.sin(azimuth), Math.cos(azimuth), Math.sin(tilt), Math.cos(tilt)]
  return { right: [cosA, 0, -sinA], up: [-sinA * sinT, cosT, -cosA * sinT], ahead: [-sinA * cosT, -sinT, -cosA * cosT] }
}

function clamp(value: number, least: number, most: number): number {
  return Math.min(most, Math.max(least, value))
}
