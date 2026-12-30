import { expect, it } from 'vitest'
import type { KnownLore, SearchedWorld } from './contract'
import { learnedSince } from './found'
import { after, busy, HOLD, idle, lore, more, PLASTICS, TOOLS } from './lore.test.data'

const [world] = more.searched as [SearchedWorld]
const other: SearchedWorld = { ...world, system: 'hd136352' }
const with_ = (...searched: SearchedWorld[]): KnownLore => ({ ...more, searched })

it('tells what was found since, whatever the order', () => {
  const since = (before: KnownLore, now: KnownLore) => learnedSince({ lore: before, study: idle }, { lore: now, study: idle }).map(({ world }) => world)
  expect(since(lore, more)).toEqual([world])
  expect(since(with_(other), with_(world, other))).toEqual([world])
  expect(since(lore, with_(world, other))).toEqual([world, other]) // while the link was lost
  expect(since(more, more)).toEqual([])
  expect(learnedSince({ lore, study: idle }, { lore: more, study: idle })).toEqual([{ about: PLASTICS, world }])
})
it('tells what was studied since, once, and not what the ark never forgot', () => {
  expect(learnedSince({ lore, study: busy }, { lore, study: after })).toEqual([{ about: TOOLS, world: null }])
  expect(learnedSince({ lore, study: after }, { lore, study: after })).toEqual([])
  const known = { ...after, progress: after.progress.map((one, i) => (i === 3 ? { ...one, standing: 'known' as const } : one)) }
  expect(learnedSince({ lore, study: busy }, { lore: more, study: known }).map(({ about }) => about)).toEqual([PLASTICS, TOOLS, HOLD])
  // Another file may have another order: the tools are not learned again.
  const turned = (list: readonly unknown[]) => [...list].reverse() as never
  expect(learnedSince({ lore, study: after }, { lore: { ...lore, technologies: turned(lore.technologies) }, study: { ...after, progress: turned(after.progress) } })).toEqual([])
})
it('tells nothing when the page opens: those are in the panels', () => {
  expect(learnedSince({ lore: null, study: null }, { lore: more, study: after })).toEqual([])
  expect(learnedSince({ lore: null, study: null }, { lore: null, study: null })).toEqual([])
})
