import type { Box } from './framing'

// How a capsule goes and comes back (ADR 0034). Plain numbers, tested without WebGL.

/** The seconds a capsule stays in sight on its way out, and as many on its way back. */
export const LEAVES = 10

/** Where a capsule is on its way, in seconds from its cradle, sliding from one tick to the next. The server says how far it is: one
 * called back in the middle comes down from where it is. */
export class Flight {
  /** 0 on its cradle, LEAVES when it is out of sight. */
  shown = 0
  #from = 0
  #to = 0
  /** The share made of the way: a tick is a second (ADR 0004). */
  #made = 1
  /** First seen in the middle: it is not there until it is out of sight, or back. */
  #missed = false

  /** Takes the last news: the ticks from its cradle, null when it is there. When it does not slide, it is there or not at once. */
  follow(flight: number | null, slides: boolean): void {
    const to = Math.min(flight ?? 0, LEAVES)
    this.#missed = flight !== null && to < LEAVES && (this.#missed || !slides)
    this.#from = this.shown
    this.#to = this.#missed ? LEAVES : to
    // Back after a flight that was not shown, it does not come from afar in a second.
    this.#made = slides && this.#to !== this.#from && Math.abs(this.#to - this.#from) <= 2 ? 0 : 1
    if (this.#made === 1) this.shown = this.#to
  }

  /** Lets time go by, and tells whether it moved. */
  advance(seconds: number): boolean {
    if (this.#made >= 1) return false
    this.#made = Math.min(1, this.#made + seconds)
    this.shown = this.#from + (this.#to - this.#from) * this.#made
    return true
  }
}

/** Where a capsule is from its cradle, in tiles, how much it is turned, and its size. */
export interface Position {
  x: number
  y: number
  z: number
  turn: number
  size: number
}

/** How high it goes before it passes over the walls, and the seconds it takes. */
const HIGH = 2.2
const RISES = 3
/** When it starts to go aside, and how fast: all go alike, so that those that leave together never meet. */
const ASIDE = 1.6
const PACE = 0.16
/** How far past the hull it still goes straight, and then the tiles it takes to go down, or up, towards the planet. */
const PAST = 1
const BEND = 6
/** It does not dive straight down, when the planet is right under. */
const STEEPEST = 2
/** From when it gets smaller, until it is gone. */
const FADES = 6

/** The most a capsule turns one way: the rest is turned the other way. Beside a planet, that one is right on the left, a quarter of a turn
 * from the bow, and a hair more or less must change nothing. */
const MOST_TURNED = (3 * Math.PI) / 4

const smooth = (share: number): number => share * share * (3 - 2 * share)
const between = (value: number, from: number, to: number): number => Math.min(1, Math.max(0, (value - from) / (to - from)))

/** The way of a capsule from the middle of its cradle: up, over the walls and past the hull, then towards the planet. It allocates nothing. */
export function flown(into: Position, seconds: number, x: number, z: number, planet: { readonly x: number; readonly y: number; readonly z: number }, ship: Box): void {
  const level = Math.hypot(planet.x, planet.z)
  const [wayX, wayZ] = level > 0.01 ? [planet.x / level, planet.z / level] : [-1, 0]
  const aside = PACE * Math.max(0, seconds - ASIDE) ** 3
  const beyond = Math.max(0, aside - PAST - leaves(ship, x, z, wayX, wayZ))
  const slope = Math.max(-STEEPEST, Math.min(STEEPEST, planet.y / Math.max(level, 0.01)))
  into.x = wayX * aside
  into.z = wayZ * aside
  into.y = HIGH * smooth(between(seconds, 0, RISES)) + (slope * beyond * beyond) / (beyond + BEND)
  // Its two ends are alike: half a turn is nothing.
  const turn = Math.atan2(-wayZ, wayX)
  into.turn = (turn > MOST_TURNED ? turn - Math.PI : turn <= MOST_TURNED - Math.PI ? turn + Math.PI : turn) * smooth(between(seconds, ASIDE, ASIDE + 2.5))
  into.size = 1 - between(seconds, FADES, LEAVES) ** 2
}

/** How far a point over the ship is from its edge, one way. */
function leaves({ low, high }: Box, x: number, z: number, wayX: number, wayZ: number): number {
  const along = (from: number, way: number, least: number, most: number) => (way > 1e-6 ? (most - from) / way : way < -1e-6 ? (least - from) / way : Infinity)
  return Math.max(0, Math.min(along(x, wayX, low[0], high[0]), along(z, wayZ, low[2], high[2])))
}
