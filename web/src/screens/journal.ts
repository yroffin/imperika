import type { EventKind, Told } from '../api/contract'

/** Lines kept on screen while the news come in. Older ones are a click away. */
const LONGEST = 1000

/** Joins events from the journal and from the news: the last one first, each one once. */
export function join(known: readonly Told[], more: readonly Told[]): Told[] {
  const bySeq = new Map([...known, ...more].map((event) => [event.seq, event]))
  return [...bySeq.values()].sort((a, b) => b.seq - a.seq)
}

/** The choices of someone, of a room, of a work or of a cube: so many that they hide the rest (ADR 0014). */
const CHOICES: readonly EventKind[] = ['room_chosen', 'work_taken', 'carrying_taken']

/** What the journal shows: the choices only when asked for. */
export const shown = (events: readonly Told[], choices: boolean) => events.filter(({ kind }) => choices || !CHOICES.includes(kind))

export const latest = (events: Told[]) => events.slice(0, LONGEST)
