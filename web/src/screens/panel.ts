import type { Cell, SeenCapsule, SeenPrinter, Thing } from '../api/contract'
import { oneAt } from '../api/corners'

/** Those that a button opens. */
export type Opened = 'course' | 'builder' | 'stock' | 'technologies'

/** What is at the right: one at a time. Someone is known by their key, a printer or a capsule by its corner. */
export type Panel = Opened | { readonly chosen: string } | { readonly printer: Cell } | { readonly capsule: Cell } | null

/** What a click makes of it: on someone, on a thing, or on nothing, which closes someone or a thing. A printer or a capsule opens nothing until it can be used. */
export function clicked(panel: Panel, on: string | Thing | null, printers: readonly SeenPrinter[], capsules: readonly SeenCapsule[]): Panel {
  if (typeof on === 'string') return { chosen: on }
  if (on?.kind === 'reserve') return 'stock'
  if (on?.kind === 'printer' && oneAt(printers, on.at)) return { printer: on.at }
  if (on?.kind === 'capsule' && oneAt(capsules, on.at)) return { capsule: on.at }
  return typeof panel === 'string' ? panel : null
}

/** What a key makes of it: a letter opens its panel, or closes it, and Escape closes any. The builder is not for a finger. */
export function pressed(panel: Panel, key: string, finger: boolean): Panel {
  if (key === 'Escape') return null
  const letter = key.toLowerCase()
  if (letter === 's') return toggled(panel, 'stock')
  if (letter === 'g') return toggled(panel, 'technologies')
  if (letter === 'b' && !finger) return toggled(panel, 'builder')
  return panel
}

/** Opens a panel in place of the one there, or closes it. */
export const toggled = (panel: Panel, which: Opened): Panel => (panel === which ? null : which)
