import { expect, it } from 'vitest'
import { lore } from '../api/lore.test.data'
import { aboveOf, APART, BEFORE, crossings, flattened, type Grown, orderOf, ringed, towards, wayTo } from './tree-places'
import { grown, ofTheGame } from './tree.test.data'

const above = (order: ReturnType<typeof orderOf>) => crossings(order.levels, aboveOf(order))
/** The width of a name, about. */
const wide = (i: number) => 1 + ((i * 7) % 5) * 0.6

it('puts what needs nothing at the foot, and each one above all its needs', () => {
  const sixty = grown(60, 8)
  const { levels, links } = orderOf(sixty)
  expect(levels).toHaveLength(8)
  levels.forEach((level, i) => { for (const slot of level) if (slot < 60) expect(sixty[slot]?.column).toBe(i) })
  expect(links).toHaveLength(sixty.reduce((sum, { needs }) => sum + needs.length, 0))
  for (const { need, to, by } of links) expect((sixty[to]?.column ?? 0) - (sixty[need]?.column ?? 0)).toBe(by.length + 1) // one level at a time, upwards
})
it('has 60 technologies on 8 levels, none at the place of another, whether round or flat', () => {
  const sixty = grown(60, 8)
  const order = orderOf(sixty)
  const [round, flat] = [ringed(order, sixty), flattened(order, sixty.map((_, i) => wide(i)))]
  for (let i = 0; i < 60; i++) for (let j = i + 1; j < 60; j++) {
    if (sixty[i]?.column !== sixty[j]?.column) continue
    const [one, other] = [round[i], round[j]]
    if (!one || !other) throw new Error('without a place')
    expect(Math.hypot(one.far * Math.sin(one.angle) - other.far * Math.sin(other.angle), one.far * Math.cos(one.angle) - other.far * Math.cos(other.angle))).toBeGreaterThan(1.5)
    const [left, right] = (flat[i] as number) < (flat[j] as number) ? [i, j] : [j, i]
    // The name of the left one ends before the other begins: none is over another.
    expect((flat[left] as number) + APART + wide(left)).toBeLessThan((flat[right] as number) - BEFORE)
  }
})
it('is as wide on the plane as its names need', () => {
  const sixty = grown(60, 8)
  const order = orderOf(sixty)
  const width = (name: number) => { const flat = flattened(order, sixty.map(() => name)); return Math.max(...flat) - Math.min(...flat) }
  expect(width(4)).toBeGreaterThan(width(1) * 1.5)
  expect(flattened(order, sixty.map(() => 1)).every(Number.isFinite)).toBe(true)
})
it('comes from the graph alone, always the same', () => {
  const places = () => { const all = grown(60, 8); const order = orderOf(all); return [order, ringed(order, all), flattened(order, all.map(() => 2))] }
  expect(places()).toEqual(places())
})
it('has a technology more for a line more in the file, wherever it is', () => {
  const more: Grown[] = [...ofTheGame, { column: 4, needs: [8] }, { column: 0, needs: [] }]
  const order = orderOf(more)
  expect(order.levels).toHaveLength(5)
  expect(order.levels[4]).toEqual([11])
  expect(order.levels[0]).toContain(12)
  expect(ringed(order, more).slice(0, 13).every(({ far }) => far > 0)).toBe(true)
  expect(orderOf([]).levels).toEqual([])
})
it('makes links cross as little as it may: no order within the levels of the game does better', () => {
  const order = orderOf(ofTheGame)
  const all = aboveOf(order)
  // Each order of a level with each order of the next one, from the foot: the least so far for each order of the level reached.
  let least = permutations(order.levels[0] ?? []).map((level) => ({ level, crossed: 0 }))
  order.levels.slice(1).forEach((next) => {
    const under = least.map(({ level, crossed }) => ({ ends: level.map((slot) => all[slot] ?? []), crossed }))
    const at = new Uint8Array(aboveOf(order).length)
    least = permutations(next).map((level) => {
      level.forEach((slot, i) => { at[slot] = i })
      let best = Infinity
      for (const { ends, crossed } of under) {
        let sum = crossed
        for (let one = 0; one < ends.length && sum < best; one++) for (let other = one + 1; other < ends.length; other++)
          for (const left of ends[one] as readonly number[]) for (const right of ends[other] as readonly number[]) if ((at[left] as number) > (at[right] as number)) sum++
        best = Math.min(best, sum)
      }
      return { level, crossed: best }
    })
  })
  expect(above(order)).toBe(Math.min(...least.map(({ crossed }) => crossed)))
})
it('leaves no two neighbours that would better be swapped, with 60 of them', () => {
  const sixty = grown(60, 8)
  const order = orderOf(sixty)
  const all = aboveOf(order)
  const crossed = above(order)
  const file = order.levels.map((level) => [...level].sort((one, other) => one - other))
  expect(crossed).toBeLessThan(crossings(file, all) / 2)
  order.levels.forEach((level, i) => {
    for (let at = 1; at < level.length; at++) {
      const swapped = [...level]
      ;[swapped[at - 1], swapped[at]] = [level[at] as number, level[at - 1] as number]
      expect(crossings(order.levels.map((one, j) => (j === i ? swapped : one)), all)).toBeGreaterThanOrEqual(crossed)
    }
  })
})
it('finds the way to the goal from its foot, and nothing else', () => {
  const way = (goal: number | null) => wayTo(ofTheGame, goal).flatMap((on, i) => (on ? [i] : []))
  expect(way(8)).toEqual([0, 2, 5, 6, 8]) // electric capsules: a hold, tools, steel, and the battery
  expect(way(1)).toEqual([1])
  expect(way(null)).toEqual([])
})
it('goes along the links with the arrows, and round a level', () => {
  const order = orderOf(ofTheGame)
  const flat = flattened(order, ofTheGame.map(() => 2))
  const go = (from: number | null, arrow: 'ArrowUp' | 'ArrowDown' | 'ArrowLeft' | 'ArrowRight', goal: number | null = null) => towards(order, ofTheGame, flat, from, arrow, goal)
  expect(go(5, 'ArrowDown')).toBe(0) // tools build on steel alone
  expect([3, 5]).toContain(go(0, 'ArrowUp'))
  expect(ofTheGame[4]?.needs).toContain(go(4, 'ArrowDown'))
  expect([go(0, 'ArrowDown'), go(8, 'ArrowUp')]).toEqual([0, 8]) // nothing there
  const foot = order.levels[0] ?? []
  const round = foot.map(() => 0).reduce<number[]>((seen) => [...seen, go(seen.at(-1) as number, 'ArrowRight') as number], [foot[0] as number])
  expect(round).toEqual([...foot, foot[0]])
  expect(go(foot[0] as number, 'ArrowLeft')).toBe(foot.at(-1))
  // From none: the goal, or the foot.
  expect([go(null, 'ArrowUp', 9), go(null, 'ArrowUp')]).toEqual([9, foot[0]])
  expect(towards(orderOf(lore.technologies), lore.technologies, [], null, 'ArrowUp', null)).not.toBeNull()
})

function permutations(level: readonly number[]): readonly (readonly number[])[] {
  return level.length < 2 ? [level] : level.flatMap((one, i) => permutations(level.filter((_, j) => j !== i)).map((rest) => [one, ...rest]))
}
