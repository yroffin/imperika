import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Deck, Draft, Gesture, Mark } from './contract'
import { Drafting } from './draft'

const deck = (row: string): Deck => ({ width: row.length, depth: 1, rows: [row], things: [] })
const cell = (x: number): Gesture => ({ stroke: { as: 'common', from: { x, z: 0 }, to: { x, z: 0 } }, mark: null, rub: null, thing: null })
const none: readonly Mark[] = []
const drafted = (target: Deck): Draft => ({ target, changes: [{ x: 0, z: 0, long: 1, as: 'common' }], areas: [], refusal: null, marks: none, unchanged: false })

/** A server that answers when it is told to. */
function site() {
  const asked: { strokes: readonly Gesture[]; answer: (draft: Draft) => void; fail: (error: unknown) => void }[] = []
  const ordered: { target: Deck; marks: readonly Mark[]; take: () => void; fail: (error: unknown) => void }[] = []
  const refused: unknown[] = []
  const drafting = new Drafting({
    bring: (strokes) => new Promise((answer, fail) => asked.push({ strokes, answer, fail })),
    order: (target, marks) => new Promise((take, fail) => ordered.push({ target, marks, take, fail })),
    refused: (error) => error === 'signed out' && refused.push(error) > 0,
  })
  return { drafting, asked, ordered, refused }
}
/** Lets the promises settle. */
const settle = () => vi.advanceTimersByTimeAsync(0)

beforeEach(() => { vi.useFakeTimers() })
afterEach(() => { vi.useRealTimers() })

const empty = deck('...')
const one = deck('C..')

it('asks when it opens, at each stroke, undo and new target, and not while the works go on', async () => {
  const { drafting, asked } = site()
  drafting.follow(false, empty, none, 1)
  expect(asked).toHaveLength(0) // closed
  drafting.follow(true, empty, none, 2)
  expect(asked.map(({ strokes }) => strokes)).toEqual([[]])
  const answers = async () => { asked.at(-1)?.answer(drafted(one)); await settle() }
  await answers()
  expect(drafting.state()).toMatchObject({ known: true, answer: { target: one } })
  for (let tick = 3; tick < 20; tick++) drafting.follow(true, empty, none, tick)
  expect(asked).toHaveLength(1)
  drafting.draw(cell(0))
  expect(drafting.state().known).toBe(false)
  await answers()
  drafting.draw(cell(1))
  await answers()
  drafting.undo()
  await answers()
  expect(asked.slice(1).map(({ strokes }) => strokes)).toEqual([[cell(0)], [cell(0), cell(1)], [cell(0)]])
  drafting.follow(true, deck('..C'), none, 20) // ordered by someone else: the same strokes on it
  expect(asked.at(-1)?.strokes).toEqual([cell(0)])
  await answers()
  drafting.drop()
  expect(asked.at(-1)?.strokes).toEqual([])
  expect(asked).toHaveLength(6)
})

it('asks one question at a time, and then only about the last strokes', async () => {
  const { drafting, asked } = site()
  drafting.follow(true, empty, none, 1)
  for (const x of [0, 1, 2]) drafting.draw(cell(x))
  expect(asked).toHaveLength(1)
  asked[0]?.answer(drafted(empty))
  await settle()
  expect(drafting.state()).toMatchObject({ known: false, answer: { target: empty } }) // shown, but not to be ordered
  expect(asked.slice(1).map(({ strokes }) => strokes)).toEqual([[cell(0), cell(1), cell(2)]])
  asked[1]?.answer(drafted(one))
  await settle()
  expect(drafting.state()).toMatchObject({ known: true, answer: { target: one } })
  expect(asked).toHaveLength(2)
})

it('keeps the strokes while it is closed, and asks again when it opens', async () => {
  const { drafting, asked } = site()
  drafting.follow(true, empty, none, 1)
  asked[0]?.answer(drafted(empty))
  await settle()
  drafting.draw(cell(0))
  drafting.follow(false, empty, none, 2)
  asked[1]?.answer(drafted(one))
  await settle()
  drafting.follow(false, deck('..C'), none, 3)
  expect(asked).toHaveLength(2)
  drafting.follow(true, deck('..C'), none, 4)
  expect(drafting.state()).toMatchObject({ strokes: [cell(0)], answer: null }) // the one there was is too old
  expect(asked[2]?.strokes).toEqual([cell(0)])
})

it('tries again when the link is lost, later and later, and gives up once signed out', async () => {
  const { drafting, asked, refused } = site()
  drafting.follow(true, empty, none, 1)
  asked[0]?.fail(new Error('lost'))
  await settle()
  expect(asked).toHaveLength(1)
  await vi.advanceTimersByTimeAsync(1000)
  asked[1]?.fail(new Error('lost'))
  await vi.advanceTimersByTimeAsync(1000)
  expect(asked).toHaveLength(2)
  await vi.advanceTimersByTimeAsync(1000)
  expect(asked).toHaveLength(3)
  asked[2]?.fail('signed out')
  await vi.advanceTimersByTimeAsync(60_000)
  expect([asked.length, refused]).toEqual([3, ['signed out']])
})

it('holds a hundred strokes at most', () => {
  const { drafting } = site()
  drafting.follow(true, empty, none, 1)
  for (let i = 0; i < 120; i++) drafting.draw(cell(i))
  expect(drafting.state().strokes).toHaveLength(100)
  drafting.undo()
  drafting.draw(cell(200))
  expect(drafting.state().strokes.at(-1)).toEqual(cell(200))
})

/** Two strokes drawn, and what they give known. */
async function drawn() {
  const all = site()
  all.drafting.follow(true, empty, none, 10)
  all.asked[0]?.answer(drafted(empty))
  await settle()
  all.drafting.draw(cell(0))
  all.asked[1]?.answer(drafted(one))
  await settle()
  return all
}

it('orders the target it shows, and drops its strokes once it is taken', async () => {
  const { drafting, asked, ordered } = await drawn()
  void drafting.order()
  void drafting.order() // once is enough
  expect(ordered.map(({ target }) => target)).toEqual([one])
  expect(drafting.state()).toMatchObject({ ordering: true, strokes: [cell(0)] })
  drafting.draw(cell(2)) // meanwhile
  asked[2]?.answer(drafted(deck('C.C')))
  await settle()
  ordered[0]?.take()
  await settle()
  // The plan stays shown, and nothing is asked before the new target is there.
  expect(drafting.state()).toMatchObject({ ordering: false, strokes: [cell(2)], known: false, answer: { target: deck('C.C') } })
  drafting.follow(true, empty, none, 11)
  expect(asked).toHaveLength(3)
  drafting.follow(true, deck('C..'), none, 12)
  expect(asked.at(-1)?.strokes).toEqual([cell(2)])
})

it('waits for the target ordered three ticks at most', async () => {
  const { drafting, asked, ordered } = await drawn()
  void drafting.order()
  ordered[0]?.take()
  await settle()
  drafting.draw(cell(1))
  drafting.follow(true, empty, none, 12)
  expect(asked).toHaveLength(2)
  drafting.follow(true, empty, none, 13)
  expect(asked.at(-1)?.strokes).toEqual([cell(1)])
})

it('does not wait for a target that came before the answer to the order', async () => {
  const { drafting, asked, ordered } = await drawn()
  void drafting.order()
  drafting.follow(true, deck('C..'), none, 11)
  asked[2]?.answer(drafted(one))
  await settle()
  ordered[0]?.take()
  await settle()
  expect(asked.at(-1)?.strokes).toEqual([])
  asked.at(-1)?.answer(drafted(one))
  await settle()
  expect(drafting.state()).toMatchObject({ known: true, strokes: [], failed: false })
})

it('keeps the strokes when the order does not leave, and says so until the next move', async () => {
  const { drafting, ordered } = await drawn()
  void drafting.order()
  ordered[0]?.fail(new Error('lost'))
  await settle()
  expect(drafting.state()).toMatchObject({ failed: true, ordering: false, strokes: [cell(0)], known: true })
  void drafting.order()
  expect(ordered).toHaveLength(2)
  expect(drafting.state().failed).toBe(false)
})

const door: Gesture = { stroke: { as: 'door', from: { x: 1, z: 0 }, to: { x: 1, z: 0 } }, mark: null, rub: null, thing: null }
const noDoor: Draft = { ...drafted(empty), refusal: { why: 'no_door', room: null, least: 0, strips: [{ x: 1, z: 0, long: 1, as: 'corridor' }] } }

it('takes a door that does not fit out of the draft, and says why until the next move', async () => {
  const { drafting, asked } = await drawn()
  drafting.draw(door)
  asked[2]?.answer(noDoor)
  await settle()
  // What was drawn before stays shown, and is asked again: it may have a refusal of its own.
  expect(drafting.state()).toMatchObject({ strokes: [cell(0)], missed: noDoor.refusal, known: false, answer: { target: one, refusal: null } })
  expect(asked[3]?.strokes).toEqual([cell(0)])
  asked[3]?.answer(drafted(one))
  await settle()
  expect(drafting.state()).toMatchObject({ missed: noDoor.refusal, known: true })
  drafting.draw(cell(1))
  expect(drafting.state().missed).toBeNull()
})

it('takes it out also when something was drawn since, and never another stroke', async () => {
  const { drafting, asked } = await drawn()
  drafting.draw(door)
  drafting.draw(cell(2))
  asked[2]?.answer(noDoor)
  await settle()
  expect(drafting.state().strokes).toEqual([cell(0), cell(2)])
  expect(asked[3]?.strokes).toEqual([cell(0), cell(2)])
  // Undone before the answer: there is nothing to take out.
  asked[3]?.answer(drafted(one))
  await settle()
  drafting.draw(door)
  drafting.undo()
  asked[4]?.answer(noDoor)
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0), cell(2)], missed: null })
})

it('keeps a door that no longer fits under other strokes, and says why', async () => {
  const { drafting, asked } = await drawn()
  drafting.draw(door)
  asked[2]?.answer(drafted(one))
  await settle()
  drafting.draw(cell(2))
  asked[3]?.answer(noDoor) // its wall is gone from the target meanwhile
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0), door, cell(2)], missed: null, known: true, answer: { refusal: { why: 'no_door' } } })
  drafting.undo()
  asked[4]?.answer(noDoor)
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0)], missed: noDoor.refusal })
})

const line: Mark = { kind: 'line', from: { x: 0, z: 0 }, to: { x: 1, z: 0 }, way: '' }
const painted: Gesture = { stroke: null, mark: line, rub: null, thing: null }

it.each(['no_floor', 'too_many_marks'] as const)('takes a mark out of the draft too: %s', async (why) => {
  const { drafting, asked } = await drawn()
  drafting.draw(painted)
  const refusal = { why, room: null, least: 0, strips: [] }
  asked[2]?.answer({ ...drafted(one), refusal })
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0)], missed: refusal })
})

it.each(['no_room', 'too_many_things'] as const)('takes a thing out of the draft too: %s', async (why) => {
  const { drafting, asked } = await drawn()
  drafting.draw({ stroke: null, mark: null, rub: null, thing: { kind: 'reserve', at: { x: 0, z: 0 }, way: '' } })
  const refusal = { why, room: null, least: 0, strips: [] }
  asked[2]?.answer({ ...drafted(one), refusal })
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0)], missed: refusal })
})
it.each(['no_access', 'no_reserve'] as const)('keeps a thing that the next one may put right: %s', async (why) => {
  const { drafting, asked } = await drawn()
  const thing: Gesture = { stroke: null, mark: null, rub: null, thing: { kind: 'printer', at: { x: 0, z: 0 }, way: 'bow' } }
  drafting.draw(thing)
  const refusal = { why, room: null, least: 0, strips: [] }
  asked[2]?.answer({ ...drafted(one), refusal })
  await settle()
  expect(drafting.state()).toMatchObject({ strokes: [cell(0), thing], missed: null, answer: { refusal } })
})

it('orders the marks with the plan, and asks again when those of the world change', async () => {
  const { drafting, asked, ordered } = await drawn()
  drafting.draw(painted)
  asked[2]?.answer({ ...drafted(one), marks: [line] })
  await settle()
  const leaving = drafting.order()
  expect(ordered[0]).toMatchObject({ target: one, marks: [line] })
  ordered[0]?.take()
  await leaving
  expect(asked).toHaveLength(3) // it waits for them
  drafting.follow(true, one, [line], 3)
  expect(asked).toHaveLength(4)
  expect(asked[3]?.strokes).toEqual([])
  asked[3]?.answer({ ...drafted(one), marks: [line], unchanged: true })
  await settle()
  drafting.follow(true, one, [], 9) // someone else rubbed it out
  expect(asked).toHaveLength(5)
})
