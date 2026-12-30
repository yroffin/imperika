import type { Cell, SeenPerson } from '../api/contract'

/** A tick is a real second (ADR 0004), in which one makes this many steps, waits included. */
const STEPS_PER_SECOND = 4
/** How fast they turn, and start or stop their steps: a share per second of what is left. */
const EASE = 12
/** The cells walked in two steps of 70 cm. assets/crew/walk.py makes them as long. */
export const TWO_STEPS = 2.8

/** Someone going smoothly through the cells the server says they walked. It looks for no way by itself. */
export class Walk {
  /** Where they are shown, in cells. */
  x: number
  z: number
  /** The last cell they reached. */
  cell: Cell
  /** The way they go or came, or that of the cell they work on, or take a cube from, as an angle from +z, and the one shown, on its way there. */
  facing = 0
  heading = 0
  /** Where they are in their two steps, as an angle, and how much they walk: from 0, standing, to 1. */
  stride = 0
  pace = 0
  #walked = 0
  #last: SeenPerson
  #ahead: readonly Cell[] = []
  #next = 0
  /** The share made of the step under way. */
  #made = 0
  #speed = STEPS_PER_SECOND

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
    const [first] = person.walked
    if (!first || Math.abs(first.x - end.x) + Math.abs(first.z - end.z) > 1) {
      if (person.at.x === end.x && person.at.z === end.z) return
      this.cell = person.at
      this.x = person.at.x
      this.z = person.at.z
      this.#ahead = []
      this.#next = this.#made = 0
      return
    }
    // What was left of the tick before is walked too: news early by a little must not make them jump. All go a little
    // faster then, and at the same pace, so that nobody meets on the screen who did not aboard.
    this.#ahead = [...this.#ahead.slice(this.#next), ...person.walked]
    this.#next = 0
    this.#speed = Math.max(STEPS_PER_SECOND, this.#ahead.length - this.#made)
  }

  /** Lets time go by. It allocates nothing: called for each image. */
  advance(seconds: number): void {
    const before = this.#walked
    this.#move(seconds)
    const moving = this.#walked > before // a wait is not a walk
    const eased = Math.min(1, seconds * EASE)
    const turn = this.facing - this.heading
    this.heading += Math.atan2(Math.sin(turn), Math.cos(turn)) * eased // by the shortest side
    this.pace += ((moving ? 1 : 0) - this.pace) * eased
    if (!moving && this.pace < 0.01) this.pace = 0
    this.stride = ((this.#walked / TWO_STEPS) % 1) * 2 * Math.PI
  }

  #move(seconds: number): void {
    let left = this.#speed * seconds
    while (left > 0) {
      const to = this.#ahead[this.#next]
      if (!to) {
        const { doing, site } = this.#last
        if (site && doing !== 'walks') this.facing = Math.atan2(site.x - this.cell.x, site.z - this.cell.z)
        return
      }
      const dx = to.x - this.cell.x
      const dz = to.z - this.cell.z
      const far = Math.abs(dx) + Math.abs(dz) // 1, or 0 for a wait
      if (far > 0) this.facing = Math.atan2(dx, dz)
      const share = Math.min(left, 1 - this.#made)
      this.#walked += share * far
      this.#made += share
      left -= share
      if (this.#made > 1 - 1e-9) {
        this.cell = to
        this.#next++
        this.#made = 0
        this.x = to.x
        this.z = to.z
      } else {
        this.x = this.cell.x + dx * this.#made
        this.z = this.cell.z + dz * this.#made
      }
    }
  }
}
