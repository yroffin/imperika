import type { Told } from '../api/contract'

/** Lines kept on screen while the news come in. Older ones are a click away. */
const LONGEST = 1000

/** Joins events from the journal and from the news: the last one first, each one once. */
export function join(known: readonly Told[], more: readonly Told[]): Told[] {
  const bySeq = new Map([...known, ...more].map((event) => [event.seq, event]))
  return [...bySeq.values()].sort((a, b) => b.seq - a.seq)
}

/** What the journal shows: the choices of a room only when asked for, they hide the rest (ADR 0014). */
export const shown = (events: readonly Told[], choices: boolean) => events.filter((event) => choices || event.choice === null)

export const latest = (events: Told[]) => events.slice(0, LONGEST)
