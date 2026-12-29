import type { Cell, SeenPrinter, Thing } from '../api/contract'
import { printerAt } from '../api/printers'

/** What is at the right: one at a time. Someone is known by their key, a printer by its corner. */
export type Panel = 'course' | 'builder' | 'stock' | { readonly chosen: string } | { readonly printer: Cell } | null

/** What a click makes of it: on someone, on a thing, or on nothing, which closes someone or a printer. A printer opens nothing until it can be used. */
export function clicked(panel: Panel, on: string | Thing | null, printers: readonly SeenPrinter[]): Panel {
  if (typeof on === 'string') return { chosen: on }
  if (on?.kind === 'reserve') return 'stock'
  if (on && printerAt(printers, on.at)) return { printer: on.at }
  return typeof panel === 'string' ? panel : null
}

/** What a key makes of it: a letter opens its panel, or closes it, and Escape closes any. The builder is not for a finger. */
export function pressed(panel: Panel, key: string, finger: boolean): Panel {
  if (key === 'Escape') return null
  const letter = key.toLowerCase()
  if (letter === 's') return toggled(panel, 'stock')
  if (letter === 'b' && !finger) return toggled(panel, 'builder')
  return panel
}

/** Opens a panel in place of the one there, or closes it. */
export const toggled = (panel: Panel, which: 'course' | 'builder' | 'stock'): Panel => (panel === which ? null : which)
