import { HALF } from './framing'
import { LEVEL } from './tree-places'

// How one looks at the tree (ADR 0037): the tree turns around its axis, and the eye stays before it. Plain numbers, tested without WebGL.

export interface Pose {
  /** How the tree is turned, in radians. Not brought back to one turn: a turn never goes backwards. */
  readonly turn: number
  /** How high the eye is above the point looked at, in radians. */
  readonly tilt: number
  /** Tiles from the eye to that point, which is on the axis, or on the plane. */
  readonly distance: number
  /** That point: beside the axis, and above the foot. */
  readonly x: number
  readonly y: number
}
type Moving = { -readonly [K in keyof Pose]: Pose[K] }

/** The size of the tree, in tiles: to its last level, around, and across the plane with its names. */
export interface Size {
  readonly tall: number
  readonly around: number
  readonly across: number
}

/** Pixels that are taken at each side of the window by what is over the tree. */
export interface Over {
  readonly top: number
  readonly right: number
  readonly bottom: number
  readonly left: number
}
export const NOTHING_OVER: Over = { top: 0, right: 0, bottom: 0, left: 0 }

export const LOWEST = -0.5
export const HIGHEST = 1.2
/** The height of a name, in tiles, and the least one that is easy to read, in pixels. */
export const NAME = 0.22
export const READABLE = 12
/** Share of the room left that the tree takes when it opens, in width and in height. */
const FILLED = 0.76
const TALL = 0.86
const OPENING = 0.16
/** Tiles kept between the eye and the ring, or the plane, and how much farther than the whole tree one goes. */
const CLOSEST = 3.2
const BEYOND = 1.6
/** What dragging across the height of the window turns. */
const DRAGGED = Math.PI
/** How fast it goes where it is asked to: a share per second of what is left. */
const EASE = 6
/** Seconds to unfold, or to fold again. */
export const UNFOLDS = 1.3
/** Left alone for a while, in seconds, it turns by itself, in radians per second, and starts gently. */
export const ALONE = 4
const TURNS = 0.07
/** The part of the window where the one chosen may stay, from its middle. */
const MIDDLE = 0.42

/** The whole tree, seen from a little above. The aspect is the width of the room left, for a height of the window, and free is the share of that height that is left. */
export function openRound({ tall, around }: Size, aspect: number, free = 1): Pose {
  // The names of those at the sides go beyond the ring.
  const distance = Math.max((tall / 2 + 0.6) / (HALF * TALL * free), (around + 2.3) / (HALF * FILLED * aspect)) + around * 0.6
  return { turn: 0, tilt: OPENING, distance: Math.max(distance, around + CLOSEST), x: 0, y: tall / 2 }
}

/** The whole plane, or as much of it as lets one read the names in a window this high, in pixels: around the one looked for then, when there is one. */
export function openFlat({ tall, across }: Size, aspect: number, height: number, around: { readonly x: number; readonly y: number } | null, free = 1): Pose {
  const whole = Math.max((tall / 2 + 0.6) / (HALF * TALL * free), across / 2 / (HALF * 0.94 * aspect))
  const distance = Math.min(whole, (height * NAME) / (2 * HALF * READABLE))
  const at = around && distance < whole ? around : { x: 0, y: tall / 2 }
  return { turn: 0, tilt: 0, distance, x: held(at.x, across / 2, HALF * aspect * distance), y: tall / 2 + held(at.y - tall / 2, tall / 2 + 0.6, HALF * distance) }
}

/** Keeps the middle of the window where what is around it is not empty: 0 when all is in sight. */
const held = (at: number, half: number, seen: number): number => clamp(at, -Math.max(0, half - seen), Math.max(0, half - seen))

/** Where the tree is looked at from, round or flat, and on the way from one to the other. */
export class Turning {
  /** As it is shown, the same object for ever. */
  readonly shown: Moving
  /** From 0, round, to 1, on its plane. */
  fold = 0
  /** Pixels more that are taken at the right than at the left, as they are shown: the middle of the view goes aside. */
  aside = 0
  /** Those more at the bottom than at the top: it goes up. */
  lift = 0
  #size: Size
  #aspect = 1
  #height = 1
  #free = 1
  /** What is asked for, round and flat. */
  #round: Moving
  #flat: Moving
  #isFlat = false
  /** The share made of the way from one to the other. */
  #made = 1
  /** Seconds since one last moved it. It opens as if it was left alone for long. */
  #alone = ALONE
  #pace = 0

  constructor(size: Size, width: number, height: number, flat: boolean, around: { readonly x: number; readonly y: number } | null, over = NOTHING_OVER) {
    this.#size = size
    this.window(width, height, over)
    this.aside = over.right - over.left
    this.#round = { ...openRound(size, this.#aspect, this.#free) }
    this.#flat = { ...openFlat(size, this.#aspect, height, around, this.#free) }
    this.#isFlat = flat
    this.fold = flat ? 1 : 0
    this.shown = { ...this.#asked }
  }

  get #asked(): Moving {
    return this.#isFlat ? this.#flat : this.#round
  }

  /** The tree has another size: others came, or names changed. */
  resize(size: Size): void {
    this.#size = size
  }

  /** The window has another size, or something else over it. */
  window(width: number, height: number, { top, right, bottom, left }: Over): void {
    this.#aspect = Math.max(width - left - right, 1) / height
    this.#height = height
    this.#free = Math.max(height - top - bottom, 1) / height
    this.lift = bottom - top
  }

  /** Drags by shares of the height of the window. Round, it turns with the hand. Flat, it slides with it. */
  drag(right: number, down: number): void {
    this.#touched()
    if (!this.#isFlat) {
      const [turn, tilt] = [right * DRAGGED, clamp(this.#round.tilt + down * DRAGGED * 0.6, LOWEST, HIGHEST) - this.#round.tilt]
      this.#round.turn += turn
      this.#round.tilt += tilt
      // The picture follows the hand at once.
      this.shown.turn += turn
      this.shown.tilt += tilt
      return
    }
    const pace = 2 * HALF * this.shown.distance
    const { across, tall } = this.#size
    const [x, y] = [clamp(this.#flat.x - right * pace, -across / 2, across / 2), clamp(this.#flat.y + down * pace, 0, tall)]
    this.shown.x += x - this.#flat.x
    this.shown.y += y - this.#flat.y
    this.#flat.x = x
    this.#flat.y = y
  }

  /** Turns by quarters. On its plane, the tree always faces the eye. */
  quarter(way: number): void {
    this.#touched()
    if (!this.#isFlat) this.#round.turn += (way * Math.PI) / 2
  }

  /** Goes nearer or farther. What is under the pointer stays there: it is told by halves of the height of the window, from the middle of the view. Round, only its height counts. */
  zoom(factor: number, right = 0, up = 0): void {
    this.#touched()
    const { distance } = this.#asked
    const closest = this.#isFlat ? CLOSEST : this.#size.around + CLOSEST
    const farthest = BEYOND * (this.#isFlat ? this.#whole() : openRound(this.#size, this.#aspect, this.#free)).distance
    this.#asked.distance = clamp(distance * factor, closest, Math.max(closest, farthest))
    const nearer = HALF * (distance - this.#asked.distance)
    this.#asked.y = clamp(this.#asked.y + up * nearer, 0, this.#size.tall)
    if (this.#isFlat) this.#flat.x = clamp(this.#flat.x + right * nearer, -this.#size.across / 2, this.#size.across / 2)
  }

  /** The view of the opening again, round or flat. */
  back(around: { readonly x: number; readonly y: number } | null): void {
    this.#alone = ALONE
    if (this.#isFlat) Object.assign(this.#flat, openFlat(this.#size, this.#aspect, this.#height, around, this.#free))
    else {
      const turn = Math.round(this.#round.turn / (2 * Math.PI)) * 2 * Math.PI // the closest one
      Object.assign(this.#round, openRound(this.#size, this.#aspect, this.#free), { turn })
    }
  }

  /** Brings one to the front, by its angle on the ring, its place on the plane and its height. What is seen moves up, down or aside no more than needed. */
  bring(angle: number, x: number, y: number): void {
    this.#touched()
    const off = -angle - this.#round.turn
    this.#round.turn += Math.atan2(Math.sin(off), Math.cos(off)) // by the shortest side
    const near = (from: number, to: number, half: number) => clamp(from, to - half * MIDDLE, to + half * MIDDLE)
    this.#round.y = near(this.#round.y, y, HALF * (this.#round.distance - this.#size.around))
    this.#flat.y = near(this.#flat.y, y, HALF * this.#flat.distance)
    this.#flat.x = near(this.#flat.x, x, HALF * this.#aspect * this.#flat.distance)
  }

  /** Lets time go by, and allocates nothing: called for each image. Rests is whether it is to stay as it is when left alone: one is chosen. Without moves, all is there at once. */
  advance(seconds: number, flat: boolean, rests: boolean, moves: boolean, aside: number): void {
    if (flat !== this.#isFlat) {
      this.#isFlat = flat
      this.#made = 0
      this.#touched()
    }
    this.#made = moves ? Math.min(1, this.#made + seconds / UNFOLDS) : 1
    const made = this.#made * this.#made * (3 - 2 * this.#made)
    this.fold = flat ? made : 1 - made
    this.#alone += seconds
    const turns = moves && !flat && !rests && this.#alone >= ALONE
    this.#pace = turns ? this.#pace + (TURNS - this.#pace) * Math.min(1, seconds) : 0
    this.#round.turn += this.#pace * seconds
    const share = moves ? Math.min(1, seconds * EASE) : 1
    const [shown, asked] = [this.shown, this.#asked]
    if (!flat || this.fold < 1) shown.turn += (this.#round.turn - shown.turn) * share
    shown.tilt += (asked.tilt - shown.tilt) * share
    shown.distance += (asked.distance - shown.distance) * share
    shown.x += (asked.x - shown.x) * share
    shown.y += (asked.y - shown.y) * share
    this.aside += (aside - this.aside) * share
  }

  #whole(): Pose {
    return openFlat(this.#size, this.#aspect, Infinity, null, this.#free)
  }

  #touched(): void {
    this.#alone = 0
  }
}

/** Where those of the tree are: on their ring, on the plane, and now. Numbers go by three: to the right, up, and towards the eye. */
export interface Places {
  readonly ring: Float32Array
  readonly flat: Float32Array
  readonly now: Float32Array
}

/** Puts each where it is, between its ring, turned, and the plane. It allocates nothing. The shader of the links does the same. */
export function placed({ ring, flat, now }: Places, turn: number, fold: number): void {
  const [sin, cos] = [Math.sin(turn), Math.cos(turn)]
  for (let i = 0; i < now.length; i += 3) {
    const [x, z] = [ring[i] as number, ring[i + 2] as number]
    const [right, ahead] = [x * cos + z * sin, z * cos - x * sin]
    now[i] = right + ((flat[i] as number) - right) * fold
    now[i + 1] = (ring[i + 1] as number) + ((flat[i + 1] as number) - (ring[i + 1] as number)) * fold
    now[i + 2] = ahead + ((flat[i + 2] as number) - ahead) * fold
  }
}

/** Where they are in the window: pixels from its left and its top, then tiles from the eye. It allocates nothing. */
export function seenAt(into: Float32Array, { now }: Pick<Places, 'now'>, { tilt, distance, x, y }: Pose, aside: number, width: number, height: number, lift = 0): void {
  const [sin, cos] = [Math.sin(tilt), Math.cos(tilt)]
  for (let i = 0; i < now.length; i += 3) {
    const [up, ahead] = [(now[i + 1] as number) - y, now[i + 2] as number]
    const away = distance - (up * sin + ahead * cos)
    const pixels = pixelsAt(away, height)
    into[i] = (width - aside) / 2 + ((now[i] as number) - x) * pixels
    into[i + 1] = (height - lift) / 2 - (up * cos - ahead * sin) * pixels
    into[i + 2] = away
  }
}

/** The pixels of a tile this far from the eye. */
export const pixelsAt = (away: number, height: number): number => height / (2 * HALF * Math.max(away, 0.01))

/** The size of a tree of so many levels, with rings this wide. */
export const sizeOf = (levels: number, around: number, across: number): Size => ({ tall: Math.max(0, levels - 1) * LEVEL, around, across })

function clamp(value: number, least: number, most: number): number {
  return Math.min(most, Math.max(least, value))
}
