// Where the camera looks (ADR 0005). Plain numbers, tested without WebGL.

export interface Framing {
  /** Point of the deck at the centre of the screen. */
  readonly x: number
  readonly z: number
  /** Tiles seen from top to bottom. */
  readonly height: number
  /** Quarter turns around the ship, not brought back to 0-3 so that a turn never goes backwards. */
  readonly turns: number
}

export const CLOSEST = 6
export const FARTHEST = 60
/** The true isometric elevation: the three axes look equally long. */
export const ELEVATION = Math.atan(1 / Math.SQRT2)

/** Shows a whole deck, whatever the shape of the screen (width divided by height). */
export function frameDeck(width: number, depth: number, aspect: number): Framing {
  const across = (width + depth) * Math.SQRT1_2
  const tall = across * Math.sin(ELEVATION)
  return { x: width / 2, z: depth / 2, height: clamp(Math.max(tall, across / aspect) * 1.15), turns: 0 }
}

export function zoom(framing: Framing, factor: number): Framing {
  return { ...framing, height: clamp(framing.height * factor) }
}

export function turn(framing: Framing, quarters: number): Framing {
  return { ...framing, turns: framing.turns + quarters }
}

/** Direction of the camera around the ship, in radians. */
export function azimuth(turns: number): number {
  return Math.PI / 4 + (turns * Math.PI) / 2
}

/** Moves the ground with the pointer. dx and dy are shares of the height of the screen, down and right positive. */
export function drag(framing: Framing, dx: number, dy: number): Framing {
  const angle = azimuth(framing.turns)
  const right = dx * framing.height
  const down = (dy * framing.height) / Math.sin(ELEVATION)
  return {
    ...framing,
    x: framing.x - right * Math.cos(angle) - down * Math.sin(angle),
    z: framing.z + right * Math.sin(angle) - down * Math.cos(angle),
  }
}

function clamp(height: number): number {
  return Math.min(FARTHEST, Math.max(CLOSEST, height))
}
