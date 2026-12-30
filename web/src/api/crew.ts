import type { SeenPerson, Who } from './contract'

export const keyOf = (who: Who) => who.name || String(who.robot)

/** Everyone aboard after some news, which only hold those who changed. The order stays. */
export function follow(crew: readonly SeenPerson[], changed: readonly SeenPerson[]): readonly SeenPerson[] {
  if (changed.length === 0) return crew
  const news = new Map(changed.map((person) => [keyOf(person.who), person]))
  return crew.map((person) => news.get(keyOf(person.who)) ?? person)
}

/** How many suits theme.css holds, numbered from 1. */
export const SUITS = 12

/** The number of the suit of a human: their place among the humans, which never changes. Null for a robot. */
export function suitOf(crew: readonly SeenPerson[], who: Who): number | null {
  if (!who.name) return null
  return (crew.filter((person) => person.who.name).findIndex((person) => person.who.name === who.name) % SUITS) + 1
}
