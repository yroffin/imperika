import type { Cell, SeenPerson } from '../api/contract'

/** A tick is a real second (ADR 0004): what was walked during it is shown in as long. */
const TICK_SECONDS = 1

/** Someone going smoothly through the cells the server says they walked. It looks for no way by itself. */
export class Walk {
  /** Where they are shown, in cells. */
  x: number
  z: number
  /** The last cell they reached. */
  cell: Cell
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
    let left = this.#speed * seconds
    while (left > 0) {
      const to = this.#ahead[this.#next]
      if (!to) return
      const dx = to.x - this.x
      const dz = to.z - this.z
      const far = Math.abs(dx) + Math.abs(dz) // two cells that follow each other share a side: only one is not 0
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
