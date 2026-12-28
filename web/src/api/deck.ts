import { type Deck, type Place, SIGNS, type Strip } from './contract'

const signs = Object.fromEntries(Object.entries(SIGNS).map(([sign, place]) => [place, sign])) as Record<Place, string>

/** The deck after some news, which only hold what was built. The same one when nothing was. */
export function rebuilt(deck: Deck, built: readonly Strip[]): Deck {
  if (built.length === 0) return deck
  const rows = [...deck.rows]
  for (const { x, z, long, as } of built) {
    const row = rows[z] ?? ''
    rows[z] = row.slice(0, x) + signs[as].repeat(long) + row.slice(x + long)
  }
  return { ...deck, rows }
}

/** Whether two plans are the same, cell by cell. */
export const same = (one: Deck, other: Deck): boolean => one === other || (one.rows.length === other.rows.length && one.rows.every((row, z) => row === other.rows[z]))

/** The plan that comes after a cut, or the one there was when it is the same: what follows a plan then has nothing to do. */
export const kept = (last: Deck | null, next: Deck): Deck => (last && same(last, next) ? last : next)
