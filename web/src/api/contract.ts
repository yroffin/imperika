// Generated from the Go types by `make contract`. Do not edit.

export const CELLS_PER_TILE = 4

/** What each sign of the rows of a deck means. */
export const SIGNS: Readonly<Record<string, Place>> = {
  ' ': 'void',
  '#': 'wall',
  '+': 'door',
  '.': 'corridor',
  'D': 'dormitory',
  'G': 'greenhouse',
  'I': 'infirmary',
  'E': 'engines',
}

export interface Me {
  readonly email: string
  readonly admin: boolean
}

export interface ShipTime {
  readonly day: number
  readonly hour: number
  readonly minute: number
}

export interface SeenVigil {
  readonly guards: boolean
  readonly lifted: boolean
  readonly left: number | null
  readonly strength: number
}

export type Planet = 'b' | 'c' | 'd' | 'e' | 'f' | 'g'

export interface SeenVoyage {
  readonly planet: Planet
  readonly left: number | null
}

export interface Seen {
  readonly tick: number
  readonly time: ShipTime
  readonly vigil: SeenVigil
  readonly watched: boolean
  readonly voyage: SeenVoyage
}

export interface Deck {
  readonly width: number
  readonly depth: number
  readonly rows: readonly string[]
}

export interface Direction {
  readonly x: number
  readonly y: number
  readonly z: number
}

export interface SeenBody {
  readonly at: Direction
  readonly radius: number
  readonly far: number
}

export interface SeenPlanet {
  readonly planet: Planet
  readonly body: SeenBody
  readonly light: Direction
}

export interface SeenSky {
  readonly bow: number
  readonly bound: number
  readonly star: SeenBody
  readonly planets: readonly SeenPlanet[]
}

export interface Who {
  readonly name: string
  readonly robot: number
}

export type Activity = 'stays' | 'walks' | 'eats' | 'sleeps'

export type Place = 'void' | 'wall' | 'door' | 'corridor' | 'dormitory' | 'greenhouse' | 'infirmary' | 'engines'

export interface Cell {
  readonly x: number
  readonly z: number
}

export interface SeenNeeds {
  readonly hunger: number
  readonly fatigue: number
  readonly morale: number
}

export interface SeenPerson {
  readonly who: Who
  readonly doing: Activity
  readonly room: Place
  readonly place: Place
  readonly since: ShipTime
  readonly at: Cell
  readonly walked: readonly Cell[]
  readonly needs: SeenNeeds | null
}

export interface Welcome {
  readonly seen: Seen
  readonly deck: Deck
  readonly sky: SeenSky
  readonly crew: readonly SeenPerson[]
}

export type EventKind = 'world_born' | 'day_began' | 'player_arrived' | 'player_left' | 'vigil_went' | 'vigil_came' | 'vigil_lifted' | 'vigil_restored' | 'room_chosen' | 'morale_low' | 'morale_back' | 'ark_left' | 'ark_arrived'

export type Cause = 'time' | 'presence' | 'absence' | 'order' | 'hunger' | 'fatigue' | 'morale' | 'loneliness' | 'company'

export interface Choice {
  readonly who: Who
  readonly room: Place
}

export interface Told {
  readonly seq: number
  readonly time: ShipTime
  readonly kind: EventKind
  readonly why: Cause
  readonly by: string
  readonly choice: Choice | null
  readonly who: Who | null
  readonly planet: Planet | null
}

export interface News {
  readonly seen: Seen
  readonly sky: SeenSky
  readonly events: readonly Told[]
  readonly crew: readonly SeenPerson[]
}

export interface Count {
  readonly kind: EventKind
  readonly events: number
}

export interface Forecast {
  readonly days: number
  readonly ms: number
  readonly seen: Seen
  readonly counts: readonly Count[]
}

export type OrderKind = 'lift_vigil' | 'restore_vigil'

export interface OrderRequest {
  readonly kind: OrderKind
}

export interface ForecastRequest {
  readonly days: number
}
