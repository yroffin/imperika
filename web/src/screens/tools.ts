import { type Draft, MOST_MARKS, MOST_THINGS } from '../api/contract'
import type { Tool } from '../api/tools'
import { t } from '../i18n'
import type { IconName } from './Icon'
import capsule from './pictures/capsule.jpg'
import printer from './pictures/printer.jpg'
import reserve from './pictures/reserve.jpg'

/** The tabs of the builder, in their order. Beside the cards, one button clears: what is on the deck, or only its marks. What is counted is told in its own tab. */
export const TABS = [
  { tab: 'zones', name: t.builder.tabs.zones, clears: 'corridor', counts: null },
  { tab: 'walls', name: t.builder.tabs.walls, clears: 'corridor', counts: null },
  { tab: 'things', name: t.builder.things, clears: 'corridor', counts: ({ target }: Draft) => t.builder.placed(target.things.length, MOST_THINGS) },
  { tab: 'paint', name: t.builder.tabs.paint, clears: 'rub', counts: ({ marks }: Draft) => t.builder.marks(marks.length, MOST_MARKS) },
] as const satisfies readonly { tab: string; name: string; clears: Tool; counts: ((answer: Draft) => string) | null }[]
export type Tab = (typeof TABS)[number]['tab']

/** What is on a card: an icon on a colour of the theme, or an image made from the game. */
type Picture = { readonly icon: IconName; readonly on: string; readonly in: string } | { readonly image: string }

/** A tool on its card. What is told of it is its size, or without one its square metres in the plan drawn. */
interface Card {
  readonly tab: Tab
  readonly tool: Tool
  readonly name: string
  readonly picture: Picture
  readonly size: string | null
}

const drawn = (icon: IconName, on: string = icon, ink = 'on-card'): Picture => ({ icon, on: `var(--color-card-${on})`, in: `var(--color-${ink})` })

/** All the tools of the builder, in the order of their tabs (ADR 0041): a tool more is a line here, and its picture. */
export const TOOLS: readonly Card[] = [
  { tab: 'zones', tool: 'dormitory', name: t.builder.tool('dormitory'), picture: drawn('dormitory'), size: null },
  { tab: 'zones', tool: 'greenhouse', name: t.builder.tool('greenhouse'), picture: drawn('greenhouse'), size: null },
  { tab: 'zones', tool: 'infirmary', name: t.builder.tool('infirmary'), picture: drawn('infirmary', 'infirmary', 'on-card-pale'), size: null },
  { tab: 'zones', tool: 'engines', name: t.builder.tool('engines'), picture: drawn('engines'), size: null },
  { tab: 'zones', tool: 'common', name: t.builder.tool('common'), picture: drawn('common'), size: null },
  { tab: 'zones', tool: 'brig', name: t.builder.tool('brig'), picture: drawn('brig'), size: null },
  { tab: 'walls', tool: 'wall', name: t.builder.tool('wall'), picture: drawn('wall'), size: t.builder.sizes.wall },
  { tab: 'walls', tool: 'door', name: t.builder.tool('door'), picture: drawn('door'), size: t.builder.sizes.door },
  { tab: 'things', tool: 'reserve', name: t.builder.thing('reserve'), picture: { image: reserve }, size: t.builder.thingSize },
  { tab: 'things', tool: 'printer', name: t.builder.thing('printer'), picture: { image: printer }, size: t.builder.thingSize },
  { tab: 'things', tool: 'capsule', name: t.builder.thing('capsule'), picture: { image: capsule }, size: t.builder.thingSize },
  { tab: 'paint', tool: 'arrow', name: t.builder.paints.arrow, picture: drawn('arrow', 'floor'), size: t.builder.sizes.arrow },
  { tab: 'paint', tool: 'line', name: t.builder.paints.line, picture: drawn('line', 'floor', 'paint-yellow'), size: t.builder.sizes.line },
  { tab: 'paint', tool: 'walkway', name: t.builder.paints.walkway, picture: drawn('walkway', 'floor'), size: t.builder.sizes.walkway },
  { tab: 'paint', tool: 'landing', name: t.builder.paints.landing, picture: drawn('landing', 'floor', 'paint-yellow'), size: t.builder.sizes.landing },
]
export const toolsOf = (tab: Tab): readonly Card[] => TOOLS.filter((card) => card.tab === tab)

/** What the player has in hand: a tab, the last tool of each one that was opened, and whether they clear instead. */
export interface InHand {
  readonly tab: Tab
  readonly last: Partial<Readonly<Record<Tab, Tool>>>
  readonly clears: boolean
}
export const EMPTY_HAND: InHand = { tab: TABS[0].tab, last: {}, clears: false }

/** The tool that draws. In a tab never opened, its first one. */
export function toolOf({ tab, last, clears }: InHand): Tool {
  const clearing = TABS.find((one) => one.tab === tab)?.clears ?? 'corridor'
  return clears ? clearing : (last[tab] ?? toolsOf(tab)[0]?.tool ?? clearing)
}
/** Another tab finds its last tool again: one never clears without having asked for it there. */
export const turnedTo = (hand: InHand, tab: Tab): InHand => ({ ...hand, tab, clears: false })
export const taken = ({ tab, last }: InHand, tool: Tool): InHand => ({ tab, last: { ...last, [tab]: tool }, clears: false })
export const clearing = (hand: InHand): InHand => ({ ...hand, clears: true })
