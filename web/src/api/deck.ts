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
