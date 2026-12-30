import { type Direction, MOST_PLANETS, type SeenBody, type SeenSky } from '../api/contract'

/** The star, then its planets: as many as a system may have. */
export const BODIES = 1 + MOST_PLANETS
/** Numbers kept for each body: its direction, that of its light, its radius and its distance. */
export const NUMBERS = 8
/** With reduced motion, the ticks between two places beside a planet, around which the ark never stops going: a minute. */
export const RESTS = 60

/** What is around the ark, sliding from one tick to the next. It knows no orbit: it goes where the server says. */
export class Drift {
  /** The angle of the bow, as it is shown. */
  bow = 0
  /** The system shown, null before the first news. */
  system: string | null = null
  /** NUMBERS for each body, as they are shown. The same array for ever. */
  readonly shown = new Float32Array(BODIES * NUMBERS)
  readonly #from = new Float32Array(BODIES * NUMBERS)
  readonly #to = new Float32Array(BODIES * NUMBERS)
  #bowFrom = 0
  #bowTo = 0
  /** The share made of the way: a tick is a second (ADR 0004). */
  #made = 1
  #tick: number | null = null
  /** The tick of the last news shown, and whether the ark was beside a planet. */
  #taken = 0
  #beside = false

  /** Takes the last news. After missed ticks, in another system, or with reduced motion, all is put where it is, and the bow at the end
   * of its turn. With reduced motion, what is around an ark beside a planet then stays still until RESTS ticks have gone, also when a slow
   * page misses some of them. */
  follow(tick: number, sky: SeenSky, reducedMotion: boolean, beside = false): void {
    if (tick === this.#tick) return
    const same = this.#tick !== null && sky.system === this.system
    const slides = same && tick === (this.#tick ?? 0) + 1 && !reducedMotion
    const stays = same && beside && this.#beside && tick >= this.#taken && tick < this.#taken + RESTS
    this.#tick = tick
    this.#beside = beside
    if (reducedMotion && stays) return
    this.#taken = tick
    this.system = sky.system
    this.#from.set(this.shown)
    this.#bowFrom = this.bow
    write(this.#to, 0, sky.star, NOWHERE)
    for (let i = 0; i < BODIES - 1; i++) {
      const planet = sky.planets[i]
      if (planet) write(this.#to, i + 1, planet.body, planet.light)
    }
    const turn = (reducedMotion ? sky.bound : sky.bow) - this.bow
    this.#bowTo = this.bow + Math.atan2(Math.sin(turn), Math.cos(turn)) // by the shortest side
    this.#made = slides ? 0 : 1
    if (!slides) this.#place()
  }

  /** Lets time go by. It allocates nothing: called for each image. */
  advance(seconds: number): void {
    if (this.#made >= 1) return
    this.#made = Math.min(1, this.#made + seconds)
    this.#place()
  }

  #place(): void {
    const made = this.#made
    this.bow = this.#bowFrom + (this.#bowTo - this.#bowFrom) * made
    for (let i = 0; i < this.shown.length; i++) {
      const from = this.#from[i] as number
      this.shown[i] = from + ((this.#to[i] as number) - from) * made
    }
  }
}

const NOWHERE: Direction = { x: 0, y: 1, z: 0 } // the star has no lit side

function write(into: Float32Array, body: number, { at, radius, far }: SeenBody, light: Direction): void {
  const i = body * NUMBERS
  into[i] = at.x
  into[i + 1] = at.y
  into[i + 2] = at.z
  into[i + 3] = light.x
  into[i + 4] = light.y
  into[i + 5] = light.z
  into[i + 6] = radius
  into[i + 7] = far
}
