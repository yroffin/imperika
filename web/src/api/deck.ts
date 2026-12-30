import { type Deck, type Place, SIGNS, type Strip, type Thing, THING_WIDE } from './contract'

const signs = Object.fromEntries(Object.entries(SIGNS).map(([sign, place]) => [place, sign])) as Record<Place, string>

/** The deck after some news, which only hold what was built, and its things when one came or went. The same one when nothing was. */
export function rebuilt(deck: Deck, built: readonly Strip[], things: readonly Thing[] | null): Deck {
  if (built.length === 0 && !things) return deck
  const rows = [...deck.rows]
  for (const { x, z, long, as } of built) {
    const row = rows[z] ?? ''
    rows[z] = row.slice(0, x) + signs[as].repeat(long) + row.slice(x + long)
  }
  return { ...deck, rows, things: things ?? deck.things }
}

export const sameThing = (one: Thing | undefined, other: Thing | undefined): boolean =>
  one === other || (!!one && !!other && one.kind === other.kind && one.way === other.way && one.at.x === other.at.x && one.at.z === other.at.z)

/** The thing that has a cell, or is to have it once whole. */
export const thingOn = (deck: Deck, x: number, z: number): Thing | undefined =>
  deck.things.find(({ at }) => x >= at.x && x < at.x + THING_WIDE && z >= at.z && z < at.z + THING_WIDE)

/** Whether a cell is another one in another plan: also when it is of another thing. */
export const differs = (one: Deck, other: Deck, x: number, z: number): boolean => {
  const sign = one.rows[z]?.[x]
  return sign !== other.rows[z]?.[x] || (sign === signs.thing && !sameThing(thingOn(one, x, z), thingOn(other, x, z)))
}

/** The things of a deck that stand whole. The others are being made, or taken away. */
export const wholeThings = (deck: Deck): readonly Thing[] =>
  deck.things.filter(({ at }) => Array.from({ length: THING_WIDE }, (_, i) => deck.rows[at.z + i]?.slice(at.x, at.x + THING_WIDE)).every((cells) => cells === signs.thing.repeat(THING_WIDE)))

/** Whether two lists of things are the same: there is only one order for them. */
export const sameThings = (one: readonly Thing[], other: readonly Thing[]): boolean => one === other || (one.length === other.length && one.every((thing, i) => sameThing(thing, other[i])))

/** Whether two plans are the same, cell by cell. */
export const same = (one: Deck, other: Deck): boolean =>
  one === other || (one.rows.length === other.rows.length && one.rows.every((row, z) => row === other.rows[z]) && sameThings(one.things, other.things))

/** The plan that comes after a cut, or the one there was when it is the same: what follows a plan then has nothing to do. */
export const kept = (last: Deck | null, next: Deck): Deck => (last && same(last, next) ? last : next)
