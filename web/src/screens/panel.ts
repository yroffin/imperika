import type { Cell, SeenCapsule, SeenDecision, SeenPrinter, Thing } from '../api/contract'
import { oneAt } from '../api/corners'
import { type ENTRIES, entriesFor } from './entries'

/** Those that a button opens: the entries of the bar, the menu, and what is to be decided where it is folded. */
export type Opened = (typeof ENTRIES)[number]['opens'] | 'menu' | 'deciding'

/** What is open: one at a time. Someone is known by their key, a printer or a capsule by its corner. */
export type Panel = Opened | { readonly chosen: string } | { readonly printer: Cell } | { readonly capsule: Cell } | null

/** What a click makes of it: on someone, on a thing, or on nothing, which closes someone or a thing. A printer or a capsule opens nothing until it can be used. */
export function clicked(panel: Panel, on: string | Thing | null, printers: readonly SeenPrinter[], capsules: readonly SeenCapsule[]): Panel {
  if (typeof on === 'string') return { chosen: on }
  if (on?.kind === 'reserve') return 'stock'
  if (on?.kind === 'printer' && oneAt(printers, on.at)) return { printer: on.at }
  if (on?.kind === 'capsule' && oneAt(capsules, on.at)) return { capsule: on.at }
  return typeof panel === 'string' ? panel : null
}

/** What is on the screen: the ship with its panel, or the tree of the technologies in its place. The panel is then the one that the ship has again after. */
export interface OnScreen {
  readonly panel: Panel
  readonly tree: boolean
}

/** What a key makes of it: a letter opens the entry that it is for, or closes it, and Escape closes any. Some entries are not for a finger. Trees is whether the tree can be shown. */
export function pressed(on: OnScreen, key: string, finger: boolean, trees: boolean): OnScreen {
  if (key === 'Escape') return on.tree ? { ...on, tree: false } : { ...on, panel: null }
  const letter = key.toLowerCase()
  const entry = entriesFor(finger).find((one) => one.key === letter)
  return entry ? toggled(on, entry.opens, trees) : on
}

/** Opens a panel in place of the one there, or closes it. The technologies are the tree, in place of the ship, unless it cannot be shown. From there, the others go back to the ship and open. */
export function toggled({ panel, tree }: OnScreen, which: Opened, trees: boolean): OnScreen {
  if (which === 'technologies' && trees) return tree ? { panel, tree: false } : { panel: panel === 'builder' || panel === 'technologies' || panel === 'menu' || panel === 'deciding' ? null : panel, tree: true }
  return { panel: panel === which && !tree ? null : which, tree: false }
}

/** Whether what is to be decided is there: with the ship alone, someone, a thing or the stock. The others need its place. */
export const listed = (panel: Panel): boolean => panel === null || panel === 'deciding' || panel === 'stock' || typeof panel === 'object'

/** What a line of that list opens: where the choice is made. */
export function decided(on: OnScreen, { kind, at }: Pick<SeenDecision, 'kind' | 'at'>, trees: boolean): OnScreen {
  if (kind === 'course') return { panel: 'course', tree: false }
  if (at) return { panel: kind === 'search' ? { capsule: at } : { printer: at }, tree: false }
  return toggled(on, 'technologies', trees)
}
