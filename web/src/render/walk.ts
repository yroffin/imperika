import type { Cell, SeenPerson } from '../api/contract'

/** A tick is a real second (ADR 0004): what was walked during it is shown in as long. */
const TICK_SECONDS = 1
/** How fast they turn, and start or stop swaying: a share per second of what is left. */
const EASE = 12
/** The most a body leans, in radians, and the cells walked from one side to the same: two steps of 70 cm. */
const LEAN = 0.07
const TWO_STEPS = 2.8

/** Someone going smoothly through the cells the server says they walked. It looks for no way by itself. */
export class Walk {
  /** Where they are shown, in cells. */
  x: number
  z: number
  /** The last cell they reached. */
  cell: Cell
  /** The way they go or came, as an angle from +z, and the one shown, on its way there. */
  facing = 0
  heading = 0
  /** How much they lean to a side, in radians. */
  lean = 0
  #walked = 0
  #swaying = 0
  #last: SeenPerson
  #ahead: readonly Cell[] = []
  #next = 0
  #speed = 0

  constructor(person: SeenPerson) {
    this.#last = person
    this.cell = person.at
    this.x = person.at.x
    this.z = person.at.z
  }

  /** Takes the last news of them. Without the way from where they were heading to, they are put where they are. */
  follow(person: SeenPerson): void {
    if (person === this.#last) return
    this.#last = person
    const end = this.#ahead.at(-1) ?? this.cell
    if (person.at.x === end.x && person.at.z === end.z) return
    const [first] = person.walked
    if (!first || Math.abs(first.x - end.x) + Math.abs(first.z - end.z) !== 1) {
      this.cell = person.at
      this.x = person.at.x
      this.z = person.at.z
      this.#ahead = []
      this.#next = 0
      return
    }
    // What was left of the tick before is walked too: news early by a little must not make them jump.
    this.#ahead = [...this.#ahead.slice(this.#next), ...person.walked]
    this.#next = 0
    const start = this.#ahead[0] ?? first
    this.#speed = (Math.abs(start.x - this.x) + Math.abs(start.z - this.z) + this.#ahead.length - 1) / TICK_SECONDS
  }

  /** Lets time go by. It allocates nothing: called for each image. */
  advance(seconds: number): void {
    const moving = this.#next < this.#ahead.length
    this.#move(seconds)
    const eased = Math.min(1, seconds * EASE)
    const turn = this.facing - this.heading
    this.heading += Math.atan2(Math.sin(turn), Math.cos(turn)) * eased // by the shortest side
    this.#swaying += ((moving ? 1 : 0) - this.#swaying) * eased
    if (!moving && this.#swaying < 0.01) this.#swaying = 0
    this.lean = this.#swaying * LEAN * Math.sin((this.#walked / TWO_STEPS) * 2 * Math.PI)
  }

  #move(seconds: number): void {
    let left = this.#speed * seconds
    while (left > 0) {
      const to = this.#ahead[this.#next]
      if (!to) return
      const dx = to.x - this.x
      const dz = to.z - this.z
      const far = Math.abs(dx) + Math.abs(dz) // two cells that follow each other share a side: only one is not 0
      if (far > 0) this.facing = Math.atan2(dx, dz)
      this.#walked += Math.min(far, left)
      if (far > left + 1e-9) {
        this.x += (dx / far) * left
        this.z += (dz / far) * left
        return
      }
      this.x = to.x
      this.z = to.z
      this.cell = to
      this.#next++
      left -= far
    }
  }
}
