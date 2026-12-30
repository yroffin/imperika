import { ARROW_LONG, ARROW_WIDE, type Cell, type Gesture, LANDING_WIDE, type Mark, PAD_AROUND, type Paint, type Place, SHORTEST_MARK, type Thing, THING_WIDE, type ThingKind, type Way, ZONES } from './contract'

// What the tools of the builder draw. The server judges it: here is only what follows the pointer.

/** A tool puts a place, places a thing, paints a mark, or rubs marks out. */
export type Tool = Exclude<Place, 'thing'> | ThingKind | Paint | 'rub'

/** The zones, then what separates them, then what clears all of it. */
export const PLACES: readonly Exclude<Place, 'thing'>[] = [...ZONES.filter((zone) => zone !== 'corridor'), 'wall', 'door', 'corridor']
const NONE: Gesture = { stroke: null, mark: null, rub: null, thing: null }
export const PAINTS: readonly Paint[] = ['arrow', 'line', 'walkway', 'landing']
export const THINGS: readonly ThingKind[] = ['reserve', 'printer', 'capsule']
export const isThing = (tool: Tool): tool is ThingKind => THINGS.some((kind) => kind === tool)
const isPaint = (tool: Tool): tool is Paint => PAINTS.some((paint) => paint === tool)

/** The ways of an arrow or of a printer, by quarters of a turn. */
const WAYS: readonly Way[] = ['bow', 'starboard', 'stern', 'port']
export const turned = (way: Way): Way => WAYS[(WAYS.indexOf(way) + 1) % WAYS.length] ?? 'bow'
/** The tools that have a way. */
export const turns = (tool: Tool): boolean => tool === 'arrow' || tool === 'printer'

/** What a stroke covers: a rectangle, a line one cell thick, a single cell, or a block of a given size around the pointer. */
export type Shape = 'rectangle' | 'line' | 'cell' | { readonly wide: number; readonly deep: number }

export function shapeOf(tool: Tool, way: Way): Shape {
  if (tool === 'wall' || tool === 'line') return 'line'
  if (tool === 'door') return 'cell'
  if (isThing(tool)) return { wide: THING_WIDE, deep: THING_WIDE }
  if (tool === 'landing') return { wide: LANDING_WIDE, deep: LANDING_WIDE }
  if (tool !== 'arrow') return 'rectangle'
  return way === 'bow' || way === 'stern' ? { wide: ARROW_LONG, deep: ARROW_WIDE } : { wide: ARROW_WIDE, deep: ARROW_LONG }
}

/** The mark that a tool paints on some cells, from the first corner to the last. Null for the other tools, and for a line or a
 * walkway too short. */
export function markOf(tool: Tool, way: Way, from: Cell, to: Cell): Mark | null {
  if (!isPaint(tool)) return null
  const [wide, deep] = [to.x - from.x + 1, to.z - from.z + 1]
  if (tool === 'line' && Math.max(wide, deep) < SHORTEST_MARK) return null
  if (tool === 'walkway' && Math.min(wide, deep) < SHORTEST_MARK) return null
  return { kind: tool, from, to, way: tool === 'arrow' ? way : '' }
}

/** The thing that a tool places from a corner. Null for the other tools. */
export const thingOf = (tool: Tool, way: Way, at: Cell): Thing | null => (isThing(tool) ? { kind: tool, at, way: tool === 'printer' ? way : '' } : null)

/** The corners where a tool may place a capsule: in the middle of each landing pad that has none. None for the other tools. */
export function berths(tool: Tool, things: readonly Thing[], marks: readonly Mark[]): readonly Cell[] {
  if (tool !== 'capsule') return []
  return marks.filter(({ kind }) => kind === 'landing').map(({ from }) => ({ x: from.x + PAD_AROUND, z: from.z + PAD_AROUND }))
    .filter(({ x, z }) => !things.some(({ kind, at }) => kind === 'capsule' && at.x === x && at.z === z))
}

/** The one whose pad has a cell, the last painted first. Undefined beside them all. */
export const berthAt = (all: readonly Cell[], { x, z }: Cell): Cell | undefined =>
  all.findLast((at) => [x - at.x, z - at.z].every((away) => away >= -PAD_AROUND && away < THING_WIDE + PAD_AROUND))

/** What to add to the draft, null when there is nothing. */
export function gestureOf(tool: Tool, way: Way, from: Cell, to: Cell): Gesture | null {
  if (tool === 'rub') return { ...NONE, rub: { from, to } }
  const thing = thingOf(tool, way, from)
  if (thing) return { ...NONE, thing }
  if (!isPaint(tool) && !isThing(tool)) return { ...NONE, stroke: { as: tool, from, to } }
  const mark = markOf(tool, way, from, to)
  return mark && { ...NONE, mark }
}

/** Whether two lists of marks are the same, in the same order. */
export const sameMarks = (one: readonly Mark[], other: readonly Mark[]): boolean =>
  one === other || (one.length === other.length && one.every((mark, i) => {
    const { kind, way, from, to } = other[i] as Mark
    return mark.kind === kind && mark.way === way && mark.from.x === from.x && mark.from.z === from.z && mark.to.x === to.x && mark.to.z === to.z
  }))

/** The marks that come after a cut, or those there were when they are the same. */
export const keptMarks = (last: readonly Mark[], next: readonly Mark[]): readonly Mark[] => (sameMarks(last, next) ? last : next)
