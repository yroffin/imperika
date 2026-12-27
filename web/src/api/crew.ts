import type { SeenPerson, Who } from './contract'

export const keyOf = (who: Who) => who.name || String(who.robot)

/** Everyone aboard after some news, which only hold those who changed. The order stays. */
export function follow(crew: readonly SeenPerson[], changed: readonly SeenPerson[]): readonly SeenPerson[] {
  if (changed.length === 0) return crew
  const news = new Map(changed.map((person) => [keyOf(person.who), person]))
  return crew.map((person) => news.get(keyOf(person.who)) ?? person)
}
