// Generated from the Go types by `make contract`. Do not edit.

export const CELLS_PER_TILE = 4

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

export interface Seen {
  readonly tick: number
  readonly time: ShipTime
  readonly vigil: SeenVigil
  readonly watched: boolean
}

export type Tile = 'void' | 'wall' | 'door' | 'corridor' | 'dormitory' | 'greenhouse' | 'infirmary' | 'engines'

export interface Deck {
  readonly width: number
  readonly depth: number
  readonly tiles: readonly Tile[]
}

export interface Who {
  readonly name: string
  readonly robot: number
}

export interface Cell {
  readonly x: number
  readonly z: number
}

export interface SeenPerson {
  readonly who: Who
  readonly walking: boolean
  readonly room: Tile
  readonly place: Tile
  readonly since: ShipTime
  readonly at: Cell
  readonly walked: readonly Cell[]
}

export interface Welcome {
  readonly seen: Seen
  readonly deck: Deck
  readonly crew: readonly SeenPerson[]
}

export type EventKind = 'world_born' | 'day_began' | 'player_arrived' | 'player_left' | 'vigil_went' | 'vigil_came' | 'vigil_lifted' | 'vigil_restored' | 'room_chosen'

export type Cause = 'time' | 'presence' | 'absence' | 'order'

export interface Choice {
  readonly who: Who
  readonly room: Tile
}

export interface Told {
  readonly seq: number
  readonly time: ShipTime
  readonly kind: EventKind
  readonly why: Cause
  readonly by: string
  readonly choice: Choice | null
}

export interface News {
  readonly seen: Seen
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
