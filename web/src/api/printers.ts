import type { Cell, SeenPrinter } from './contract'

const sameCell = (one: Cell, other: Cell): boolean => one.x === other.x && one.z === other.z

/** The printer that has this corner. There is none until it can be used. */
export const printerAt = (printers: readonly SeenPrinter[], corner: Cell): SeenPrinter | undefined => printers.find(({ at }) => sameCell(at, corner))

/** The printers after some news, which only hold those that came, changed or went. The same list when none did. */
export function followPrinters(printers: readonly SeenPrinter[], changed: readonly SeenPrinter[], gone: readonly Cell[]): readonly SeenPrinter[] {
  if (changed.length === 0 && gone.length === 0) return printers
  return [...printers.filter(({ at }) => !printerAt(changed, at) && !gone.some((corner) => sameCell(corner, at))), ...changed]
}
