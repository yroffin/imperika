import type { KnownTechnology } from '../api/contract'

// Where the technologies stand in the tree (ADR 0037): from their graph alone, always the same for the same one. Plain numbers, tested without WebGL.

/** What the tree needs of a technology: its level, which the server works out, and those that it builds on. */
export type Grown = Pick<KnownTechnology, 'column' | 'needs'>

/** From a need to what builds on it, by the slots where it passes the levels between them. */
export interface Link {
  readonly need: number
  readonly to: number
  readonly by: readonly number[]
}

/** Who is beside whom. A slot is a technology, by its place in the file, or, after them, where a link passes a level. */
export interface Order {
  /** The slots of each level from its left, from the foot. */
  readonly levels: readonly (readonly number[])[]
  readonly links: readonly Link[]
}

/** Tiles from a level to the next. */
export const LEVEL = 1.9
/** Tiles around a technology on a ring, and the smallest ring. */
const AROUND = 3.4
const SMALLEST = 2.5
/** The links that pass a level go inside its ring: the share of its radius. */
const INSIDE = 0.45
/** Tiles kept on the left of a technology on the plane, on its right before its name, and after it. */
export const BEFORE = 0.42
export const APART = 0.4
const AFTER = 0.3
/** Half the room of a link that passes a level. */
const PASSES = 0.16

/** How many times the order is shaken to find a better one, and how many times places on the plane are made better. */
const SHAKES = 160
const SWEEPS = 12

/** Puts those of each level in the order that makes links cross as little as it finds. Chance would give two trees to the same file: there is none. */
export function orderOf(technologies: readonly Grown[]): Order {
  const levels: number[][] = Array.from({ length: Math.max(0, ...technologies.map(({ column }) => column + 1)) }, () => [])
  technologies.forEach(({ column }, i) => levels[column]?.push(i))
  let slots = technologies.length
  const links = technologies.flatMap(({ needs, column }, to) => needs.map((need): Link => {
    const by: number[] = []
    for (let level = (technologies[need]?.column ?? column) + 1; level < column; level++) {
      by.push(slots)
      levels[level]?.push(slots++)
    }
    return { need, to, by }
  }))
  // From a slot to those of the level above, and of the one below.
  const above: number[][] = Array.from({ length: slots }, () => [])
  const below: number[][] = Array.from({ length: slots }, () => [])
  for (const { need, to, by } of links) {
    const way = [need, ...by, to]
    for (let i = 1; i < way.length; i++) {
      above[way[i - 1] as number]?.push(way[i] as number)
      below[way[i] as number]?.push(way[i - 1] as number)
    }
  }
  const sorted = new Sorted(levels, above, below)
  sorted.settle()
  sorted.sift()
  let best = sorted.levels.map((level) => [...level])
  let least = crossings(best, above)
  // What is best for each level alone may not be for all: a few are moved away, and find their place again.
  const chance = lots(slots)
  for (let shake = 0; shake < SHAKES && least > 0; shake++) {
    sorted.shake(chance)
    sorted.sift()
    const crossed = crossings(sorted.levels, above)
    if (crossed > least) {
      sorted.take(best)
      continue
    }
    least = crossed
    best = sorted.levels.map((level) => [...level])
  }
  return { levels: best, links }
}

/** How many times links cross between the levels, in this order. */
export function crossings(levels: readonly (readonly number[])[], above: readonly (readonly number[])[]): number {
  const at = new Uint16Array(above.length)
  for (const level of levels) level.forEach((slot, i) => { at[slot] = i })
  let crossed = 0
  for (const level of levels)
    for (let one = 0; one < level.length; one++) for (let other = one + 1; other < level.length; other++) crossed += over(above[level[one] as number], above[level[other] as number], at)
  return crossed
}

/** For each slot, those that links lead to in the level above: what crossings counts with. */
export function aboveOf({ links, levels }: Order): readonly (readonly number[])[] {
  const above: number[][] = Array.from({ length: levels.flat().length }, () => [])
  for (const { need, to, by } of links) [need, ...by].forEach((slot, i) => above[slot]?.push(by[i] ?? to))
  return above
}

/** How many times the links of two slots cross, when the first one is on the left of the other. */
function over(left: readonly number[] = [], right: readonly number[] = [], at: Uint16Array): number {
  let crossed = 0
  for (const one of left) for (const other of right) if ((at[one] as number) > (at[other] as number)) crossed++
  return crossed
}

/** The levels while their order is looked for. */
class Sorted {
  levels: number[][]
  readonly #above: readonly (readonly number[])[]
  readonly #below: readonly (readonly number[])[]
  /** The place of each slot in its level. */
  readonly #at: Uint16Array

  constructor(levels: number[][], above: readonly (readonly number[])[], below: readonly (readonly number[])[]) {
    this.#above = above
    this.#below = below
    this.#at = new Uint16Array(above.length)
    this.levels = levels
    this.take(levels)
  }

  take(levels: readonly (readonly number[])[]): void {
    this.levels = levels.map((level) => [...level])
    for (const level of this.levels) this.#place(level)
  }

  /** Puts each slot at the mean place of those that it is linked to, up then down. Those without a link stay where they are. */
  settle(): void {
    for (let sweep = 0; sweep < SWEEPS; sweep++) {
      for (let i = 1; i < this.levels.length; i++) this.#mean(i, i - 1, this.#below)
      for (let i = this.levels.length - 2; i >= 0; i--) this.#mean(i, i + 1, this.#above)
    }
  }

  /** Moves each slot to where the fewest links cross in its level, as long as it helps: no neighbours would then better be swapped. */
  sift(): void {
    for (let better = true; better;) {
      better = false
      for (const level of this.levels) for (const slot of [...level]) better = this.#move(level, slot) || better
    }
  }

  /** Moves a few slots of a level elsewhere in it. */
  shake(chance: (below: number) => number): void {
    const wide = this.levels.filter((level) => level.length > 1)
    for (let moved = 1 + chance(3); moved > 0 && wide.length > 0; moved--) {
      const level = wide[chance(wide.length)] as number[]
      const [slot = 0] = level.splice(chance(level.length), 1)
      level.splice(chance(level.length + 1), 0, slot)
      this.#place(level)
    }
  }

  #move(level: number[], slot: number): boolean {
    const from = this.#at[slot] as number
    let [to, least] = [from, 0]
    for (const way of [-1, 1]) {
      let more = 0
      for (let i = from + way; i >= 0 && i < level.length; i += way) {
        const [left, right] = way < 0 ? [level[i] as number, slot] : [slot, level[i] as number] // as they are now
        more += this.#crossed(right, left) - this.#crossed(left, right)
        if (more >= least) continue
        to = i
        least = more
      }
    }
    if (to === from) return false
    level.splice(from, 1)
    level.splice(to, 0, slot)
    this.#place(level)
    return true
  }

  #crossed(left: number, right: number): number {
    return over(this.#above[left], this.#above[right], this.#at) + over(this.#below[left], this.#below[right], this.#at)
  }

  #mean(of: number, fixed: number, ends: readonly (readonly number[])[]): void {
    const level = this.levels[of] as number[]
    const across = (this.levels[fixed] as number[]).length
    const places = new Map(level.map((slot, i) => {
      const linked = ends[slot] as readonly number[]
      return [slot, linked.length === 0 ? (i / level.length) * across : linked.reduce((sum, end) => sum + (this.#at[end] as number), 0) / linked.length]
    }))
    level.sort((one, other) => (places.get(one) as number) - (places.get(other) as number)) // those that are equal keep their order
    this.#place(level)
  }

  #place(level: readonly number[]): void {
    level.forEach((slot, i) => { this.#at[slot] = i })
  }
}

/** Numbers under another, always the same ones from the same seed. */
function lots(seed: number): (below: number) => number {
  let state = seed + 1
  return (below) => {
    state = (state * 48271) % 2147483647
    return Math.floor((state / 2147483647) * below)
  }
}

/** Where a slot is on its ring: an angle around the axis, 0 facing the eye and more to the right, and how far from it. */
export interface Ringed {
  readonly angle: number
  readonly far: number
}

/** Puts those of a level on a ring, evenly, each as close as it may be to above what it builds on. By slot. */
export function ringed({ levels, links }: Order, technologies: readonly Grown[]): readonly Ringed[] {
  const count = technologies.length
  const out: Ringed[] = []
  const rings = levels.map((level) => level.filter((slot) => slot < count))
  const fars = rings.map((ring) => Math.max(SMALLEST, (ring.length * AROUND) / (2 * Math.PI)))
  rings.forEach((ring, level) => {
    const step = (2 * Math.PI) / Math.max(1, ring.length)
    let [right, ahead] = [0, 0] // the mean turn that brings each above its needs
    ring.forEach((slot, i) => {
      for (const need of technologies[slot]?.needs ?? []) {
        const turn = (out[need]?.angle ?? 0) - i * step
        right += Math.sin(turn)
        ahead += Math.cos(turn)
      }
    })
    const turned = Math.hypot(right, ahead) < 1e-6 ? 0 : Math.atan2(right, ahead)
    ring.forEach((slot, i) => { out[slot] = { angle: turned + i * step, far: fars[level] as number } })
  })
  for (const { need, to, by } of links) {
    const [from, end] = [out[need] as Ringed, out[to] as Ringed]
    const turn = Math.atan2(Math.sin(end.angle - from.angle), Math.cos(end.angle - from.angle)) // by the shortest side
    const level = technologies[need]?.column ?? 0
    by.forEach((slot, i) => { out[slot] = { angle: from.angle + (turn * (i + 1)) / (by.length + 1), far: (fars[level + 1 + i] as number) * INSIDE } })
  }
  return out
}

/** How far to the right each slot is on the plane, around 0: names as wide as these ones, in tiles, are never one over another, and each is as close as it may be to
 * those that it is linked to. */
export function flattened(order: Order, names: readonly number[]): readonly number[] {
  const { levels, links } = order
  const linked: number[][] = Array.from({ length: levels.flat().length }, () => [])
  for (const { need, to, by } of links) {
    const way = [need, ...by, to]
    for (let i = 1; i < way.length; i++) {
      linked[way[i - 1] as number]?.push(way[i] as number)
      linked[way[i] as number]?.push(way[i - 1] as number)
    }
  }
  const left = (slot: number) => (slot < names.length ? BEFORE : PASSES)
  const right = (slot: number) => (slot < names.length ? APART + (names[slot] as number) + AFTER : PASSES)
  const out: number[] = Array.from({ length: linked.length }, () => 0)
  for (let sweep = 0; sweep <= SWEEPS; sweep++) {
    for (const level of sweep % 2 === 0 ? levels : [...levels].reverse()) {
      // At first, one beside the other, with the middle of the level on the axis.
      let edge = 0
      const packed = level.map((slot, i) => (edge += i === 0 ? 0 : right(level[i - 1] as number) + left(slot)))
      const half = (edge + (level.length > 0 ? right(level.at(-1) as number) : 0)) / 2
      const wanted = level.map((slot, i) => {
        const others = linked[slot] as number[]
        return sweep === 0 || others.length === 0 ? (packed[i] as number) - half : others.reduce((sum, other) => sum + (out[other] as number), 0) / others.length
      })
      spaced(wanted.map((x, i) => x - (packed[i] as number))).forEach((x, i) => { out[level[i] as number] = x + (packed[i] as number) })
    }
  }
  const low = Math.min(0, ...out.map((x, slot) => x - left(slot)))
  const high = Math.max(0, ...out.map((x, slot) => x + right(slot)))
  return out.map((x) => x - (low + high) / 2)
}

/** The numbers closest to these ones that never go down. */
function spaced(wanted: readonly number[]): number[] {
  const groups: { sum: number; size: number }[] = []
  for (const x of wanted) {
    let group = { sum: x, size: 1 }
    for (let last = groups.at(-1); last && last.sum / last.size > group.sum / group.size; last = groups.at(-1)) {
      group = { sum: group.sum + last.sum, size: group.size + last.size }
      groups.pop()
    }
    groups.push(group)
  }
  return groups.flatMap(({ sum, size }) => Array.from({ length: size }, () => sum / size))
}

/** Which ones are on the way to a goal: itself, and all that it builds on down to the foot. */
export function wayTo(technologies: readonly Grown[], goal: number | null): readonly boolean[] {
  const way = technologies.map(() => false)
  const left = goal === null ? [] : [goal]
  for (let at = left.pop(); at !== undefined; at = left.pop()) {
    if (way[at]) continue
    way[at] = true
    left.push(...(technologies[at]?.needs ?? []))
  }
  return way
}

export type Arrow = 'ArrowUp' | 'ArrowDown' | 'ArrowLeft' | 'ArrowRight'

/** The one that an arrow leads to: up along a link to what builds on it, down to one of its needs, the closest on the plane, or to its neighbour in the level. The
 * goal when there was none, or the first one of the foot. */
export function towards({ levels }: Order, technologies: readonly Grown[], flat: readonly number[], from: number | null, arrow: Arrow, goal: number | null): number | null {
  const ring = (level: number) => (levels[level] ?? []).filter((slot) => slot < technologies.length)
  const here = from === null ? undefined : technologies[from]
  if (from === null || !here) return goal ?? ring(0)[0] ?? null
  if (arrow === 'ArrowLeft' || arrow === 'ArrowRight') {
    const beside = ring(here.column)
    return beside[(beside.indexOf(from) + (arrow === 'ArrowRight' ? 1 : beside.length - 1)) % beside.length] ?? from
  }
  const ends = arrow === 'ArrowDown' ? here.needs : technologies.flatMap(({ needs }, i) => (needs.includes(from) ? [i] : []))
  const away = (one: number) => Math.abs((flat[one] as number) - (flat[from] as number))
  return ends.reduce((best, one) => (away(one) < away(best) ? one : best), ends[0] ?? from)
}
