import type { Cell } from './contract'

// The printers and the capsules are known by their corner: there is only one there, and none until it can be used.

interface Cornered { readonly at: Cell }

const sameCell = (one: Cell, other: Cell): boolean => one.x === other.x && one.z === other.z

export const oneAt = <T extends Cornered>(all: readonly T[], corner: Cell): T | undefined => all.find(({ at }) => sameCell(at, corner))

/** All of them after some news, which only hold those that came, changed or went. The same list when none did. */
export function followed<T extends Cornered>(all: readonly T[], changed: readonly T[], gone: readonly Cell[]): readonly T[] {
  if (changed.length === 0 && gone.length === 0) return all
  return [...all.filter(({ at }) => !oneAt(changed, at) && !gone.some((corner) => sameCell(corner, at))), ...changed]
}
