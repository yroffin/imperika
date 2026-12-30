import { t } from '../i18n'
import type { IconName } from './Icon'

/** An entry of the bar: what it opens, by its button or by its key. */
interface Entry {
  readonly opens: string
  readonly name: string
  /** A letter in lower case. */
  readonly key: string
  readonly icon: IconName
  /** Whether it is there where the main pointer is a finger. */
  readonly finger: boolean
}

/** All that one opens from the bar, in its order (ADR 0041). The bar, the keys and the list of keys of the menu read it: an entry more is a line here, and its panel. */
export const ENTRIES = [
  { opens: 'builder', name: t.entries.builder, key: 'b', icon: 'builder', finger: false }, // one does not draw on the deck with a finger
  { opens: 'course', name: t.entries.course, key: 'c', icon: 'course', finger: true },
  { opens: 'stock', name: t.entries.stock, key: 's', icon: 'stock', finger: true },
  { opens: 'technologies', name: t.entries.technologies, key: 'g', icon: 'technologies', finger: true },
] as const satisfies readonly Entry[]

export const entriesFor = (finger: boolean) => ENTRIES.filter((entry) => entry.finger || !finger)

/** The buttons of the view, which do what the keys do: the keys themselves are heard by the view, but for the last one. */
export const VIEWS = [
  { does: 'left', name: t.camera.left, key: 'a', icon: 'left' },
  { does: 'right', name: t.camera.right, key: 'e', icon: 'right' },
  { does: 'back', name: t.camera.back, key: 'r', icon: 'back' },
  { does: 'planet', name: t.camera.planet, key: 'v', icon: 'planet' },
] as const satisfies readonly { does: string; name: string; key: string; icon: IconName }[]
export type Does = (typeof VIEWS)[number]['does']
