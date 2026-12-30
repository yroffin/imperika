// Generated from the Go types by `make contract`. Do not edit.

export const CELLS_PER_TILE = 4

/** The most strokes in a draft, and what they may paint: the last one clears. */
export const LONGEST_DRAFT = 100
export const ZONES = ['dormitory', 'greenhouse', 'infirmary', 'engines', 'common', 'brig', 'corridor'] as const

/** The most marks on a deck, and their sizes in cells. */
export const MOST_MARKS = 500
export const ARROW_LONG = 4
export const ARROW_WIDE = 2
export const LANDING_WIDE = 12
export const SHORTEST_MARK = 2

/** The most things on a deck, and the cells each takes both ways. */
export const MOST_THINGS = 32
export const THING_WIDE = 4

/** The most cubes at each input of a printer, and at its output. */
export const MOST_CUBES = 4

/** The most planets of a system. */
export const MOST_PLANETS = 8

/** The cells of the landing pad of a capsule on each side of it. */
export const PAD_AROUND = 4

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
  'H': 'hull',
  'C': 'common',
  'P': 'brig',
  'T': 'thing',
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

export interface SeenVoyage {
  readonly planet: string
  readonly left: number | null
}

export type Leaving = 'ready' | 'under_way' | 'no_course' | 'too_soon' | 'jump' | 'recalling'

export type Speed = 'slow' | 'cruise' | 'fast' | 'ultra'

export type Throttle = 'free' | 'same' | 'bow_turns' | 'engines_rest' | 'nears_arrival' | 'jump'

export interface SeenSpeed {
  readonly speed: Speed
  readonly throttle: Throttle
  readonly wait: number
}

export interface SeenCourse {
  readonly stop: number
  readonly next: string | null
  readonly open: readonly string[]
  readonly held: boolean
  readonly departs: number | null
  readonly recall: number
  readonly leaving: Leaving
  readonly wait: number
  readonly speed: Speed
  readonly speeds: readonly SeenSpeed[]
}

export type Jumping = 'ready' | 'under_way' | 'engines_rest' | 'preparing' | 'jumping'

export interface SeenJump {
  readonly can: Jumping
  readonly wait: number
  readonly to: string | null
  readonly open: readonly string[]
}

export interface SeenWorks {
  readonly left: number
  readonly hands: number
}

export interface Seen {
  readonly tick: number
  readonly time: ShipTime
  readonly vigil: SeenVigil
  readonly watched: boolean
  readonly system: string | null
  readonly voyage: SeenVoyage | null
  readonly course: SeenCourse
  readonly jump: SeenJump
  readonly works: SeenWorks | null
}

export type ThingKind = 'reserve' | 'printer' | 'capsule'

export interface Cell {
  readonly x: number
  readonly z: number
}

export type Way = '' | 'bow' | 'starboard' | 'stern' | 'port'

export interface Thing {
  readonly kind: ThingKind
  readonly at: Cell
  readonly way: Way
}

export interface Deck {
  readonly width: number
  readonly depth: number
  readonly rows: readonly string[]
  readonly things: readonly Thing[]
}

export type Paint = 'arrow' | 'line' | 'walkway' | 'landing'

export interface Mark {
  readonly kind: Paint
  readonly from: Cell
  readonly to: Cell
  readonly way: Way
}

export interface Clouds {
  readonly color: string
  readonly band: string
  readonly bands: number
  readonly waves: number
  readonly start: number
}

export interface KnownPlanet {
  readonly planet: string
  readonly name: string
  readonly rank: number
  readonly size: number
  readonly holds: readonly string[]
  readonly forgotten: boolean
  readonly clouds: Clouds
}

export interface KnownSystem {
  readonly system: string
  readonly name: string
  readonly color: string
  readonly lightYears: number
  readonly sunSeen: boolean
  readonly planets: readonly KnownPlanet[]
}

export interface KnownSpeed {
  readonly speed: Speed
  readonly lasts: number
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
  readonly planet: string
  readonly body: SeenBody
  readonly light: Direction
}

export interface SeenSky {
  readonly system: string
  readonly bow: number
  readonly bound: number
  readonly star: SeenBody
  readonly planets: readonly SeenPlanet[]
}

export interface Who {
  readonly name: string
  readonly robot: number
}

export type Activity = 'stays' | 'walks' | 'eats' | 'sleeps' | 'works' | 'carries'

export type Place = 'void' | 'wall' | 'door' | 'corridor' | 'dormitory' | 'greenhouse' | 'infirmary' | 'engines' | 'hull' | 'common' | 'brig' | 'thing'

export interface SeenNeeds {
  readonly hunger: number
  readonly fatigue: number
  readonly morale: number
}

export interface SeenPerson {
  readonly who: Who
  readonly doing: Activity
  readonly room: Place | null
  readonly site: Cell | null
  readonly thing: ThingKind | null
  readonly load: string | null
  readonly place: Place
  readonly since: ShipTime
  readonly at: Cell
  readonly walked: readonly Cell[]
  readonly needs: SeenNeeds | null
}

export interface SeenPile {
  readonly of: string | null
  readonly cubes: number
}

export type Printing = 'works' | 'none' | 'leaving' | 'full' | 'lacks' | 'no_goal' | 'no_software' | 'last_trials'

export interface SeenPrinter {
  readonly at: Cell
  readonly recipe: string | null
  readonly held: boolean
  readonly studies: boolean
  readonly trial: boolean
  readonly technology: number | null
  readonly inputs: readonly SeenPile[]
  readonly output: readonly string[]
  readonly state: Printing
  readonly lacks: string | null
  readonly left: number | null
}

export type Gathering = 'goes' | 'loads' | 'searches' | 'comes_back' | 'unloads' | 'ready' | 'leaving' | 'stopped' | 'jump' | 'under_way' | 'too_late'

export type Searching = 'ready' | 'none' | 'searched' | 'leaving' | 'asked' | 'other'

export interface SeenCapsule {
  readonly at: Cell
  readonly state: Gathering
  readonly stopped: boolean
  readonly held: boolean
  readonly search: Searching
  readonly searching: boolean
  readonly planet: string | null
  readonly left: number | null
  readonly flight: number | null
  readonly material: string | null
  readonly cubes: number
  readonly hold: number
}

export interface SeenStock {
  readonly material: string
  readonly stock: number
  readonly printers: number
  readonly capsules: number
  readonly robots: number
  readonly total: number
}

export interface KnownMaterial {
  readonly id: string
  readonly name: string
  readonly color: string
}

export interface KnownRecipe {
  readonly id: string
  readonly name: string
  readonly description: string
  readonly role: string
  readonly takes: readonly (string | null)[]
  readonly gives: string | null
  readonly lasts: number
}

export type NumberName = 'wall_make_minutes' | 'wall_away_minutes' | 'capsule_cubes' | 'capsule_way_minutes' | 'recipe_speed_percent' | 'jump_rest_hours'

export interface KnownChange {
  readonly number: NumberName
  readonly before: number
  readonly after: number
}

export interface AboutTechnology {
  readonly id: string
  readonly name: string
  readonly description: string
  readonly recipe: KnownRecipe | null
  readonly changes: readonly KnownChange[]
  readonly takes: readonly (string | null)[]
  readonly trials: number
}

export interface KnownTechnology {
  readonly column: number
  readonly needs: readonly number[]
  readonly about: AboutTechnology | null
}

export interface SearchedWorld {
  readonly system: string
  readonly planet: string
  readonly technology: number
  readonly words: string
}

export interface KnownLore {
  readonly materials: readonly KnownMaterial[]
  readonly recipes: readonly KnownRecipe[]
  readonly technologies: readonly KnownTechnology[]
  readonly toFind: number
  readonly searched: readonly SearchedWorld[]
}

export type Standing = 'known' | 'studied' | 'reach' | 'later'

export interface SeenProgress {
  readonly standing: Standing
  readonly made: number
  readonly left: number
}

export interface SeenStudy {
  readonly goal: number | null
  readonly studied: number | null
  readonly open: readonly number[]
  readonly misses: boolean
  readonly printers: number
  readonly progress: readonly SeenProgress[]
}

export type Undecided = 'course' | 'search' | 'recipe' | 'goal' | 'study'

export interface SeenDecision {
  readonly kind: Undecided
  readonly count: number
  readonly at: Cell | null
  readonly zone: Place | null
  readonly planet: string | null
  readonly technology: number | null
}

export interface Welcome {
  readonly seen: Seen
  readonly deck: Deck
  readonly target: Deck
  readonly marks: readonly Mark[]
  readonly painted: readonly Mark[]
  readonly systems: readonly KnownSystem[]
  readonly speeds: readonly KnownSpeed[]
  readonly sky: SeenSky | null
  readonly crew: readonly SeenPerson[]
  readonly printers: readonly SeenPrinter[]
  readonly capsules: readonly SeenCapsule[]
  readonly stock: readonly SeenStock[]
  readonly lore: KnownLore
  readonly study: SeenStudy
  readonly decisions: readonly SeenDecision[]
}

export type EventKind = 'world_born' | 'day_began' | 'player_arrived' | 'player_left' | 'vigil_went' | 'vigil_came' | 'vigil_lifted' | 'vigil_restored' | 'room_chosen' | 'morale_low' | 'morale_back' | 'ark_left' | 'ark_arrived' | 'course_chosen' | 'course_dropped' | 'speed_set' | 'jump_prepared' | 'jump_called_off' | 'jump_began' | 'jump_ended' | 'works_ordered' | 'works_done' | 'work_taken' | 'recipe_set' | 'recipe_dropped' | 'printer_began' | 'printer_stopped' | 'carrying_taken' | 'departure_asked' | 'capsule_stopped' | 'capsule_freed' | 'capsule_back' | 'search_asked' | 'software_found' | 'study_set' | 'study_dropped' | 'goal_chosen' | 'goal_dropped' | 'technology_studied' | 'technologies_changed' | 'systems_changed'

export type Cause = 'time' | 'presence' | 'absence' | 'order' | 'player' | 'hunger' | 'fatigue' | 'morale' | 'loneliness' | 'company' | 'works' | 'printing' | 'lack' | 'full' | 'gathering' | 'recall' | 'study' | 'software' | 'file'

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
  readonly planet: string | null
  readonly system: string | null
  readonly speed: Speed | null
  readonly cells: number | null
  readonly added: number | null
  readonly rubbed: number | null
  readonly at: Cell | null
  readonly recipe: string | null
  readonly material: string | null
  readonly cubes: number | null
  readonly software: string | null
  readonly technology: string | null
  readonly file: string | null
}

export interface Strip {
  readonly x: number
  readonly z: number
  readonly long: number
  readonly as: Place
}

export interface News {
  readonly seen: Seen
  readonly sky: SeenSky | null
  readonly events: readonly Told[]
  readonly crew: readonly SeenPerson[]
  readonly printers: readonly SeenPrinter[]
  readonly gone: readonly Cell[]
  readonly capsules: readonly SeenCapsule[]
  readonly dismantled: readonly Cell[]
  readonly stock: readonly SeenStock[] | null
  readonly lore: KnownLore | null
  readonly study: SeenStudy | null
  readonly decisions: readonly SeenDecision[] | null
  readonly built: readonly Strip[]
  readonly things: readonly Thing[] | null
  readonly target: Deck | null
  readonly marks: readonly Mark[] | null
  readonly painted: readonly Mark[] | null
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

export type OrderKind = 'lift_vigil' | 'restore_vigil' | 'choose_course' | 'drop_course' | 'leave_now' | 'set_speed' | 'prepare_jump' | 'call_off_jump' | 'order_works' | 'set_recipe' | 'stop_capsule' | 'free_capsule' | 'search_world' | 'set_study' | 'choose_goal' | 'drop_goal'

export interface OrderRequest {
  readonly kind: OrderKind
}

export interface DecisionRequest {
  readonly kind: OrderKind
  readonly planet: string | null
  readonly stop: number
  readonly speed: Speed | null
  readonly system: string | null
  readonly target: Deck | null
  readonly marks: readonly Mark[]
  readonly at: Cell | null
  readonly recipe: string | null
  readonly technology: string | null
}

export interface Stroke {
  readonly as: Place
  readonly from: Cell
  readonly to: Cell
}

export interface Rub {
  readonly from: Cell
  readonly to: Cell
}

export interface Gesture {
  readonly stroke: Stroke | null
  readonly mark: Mark | null
  readonly rub: Rub | null
  readonly thing: Thing | null
}

export interface DraftRequest {
  readonly strokes: readonly Gesture[]
}

export interface Area {
  readonly place: Place
  readonly squareMetres: number
}

export type Refused = 'cut_off' | 'too_small' | 'no_door' | 'no_floor' | 'too_many_marks' | 'no_room' | 'too_many_things' | 'no_access' | 'no_reserve' | 'no_pad' | 'cubes_waiting'

export interface SeenRefusal {
  readonly why: Refused
  readonly room: Place | null
  readonly least: number
  readonly strips: readonly Strip[]
}

export interface Draft {
  readonly target: Deck
  readonly marks: readonly Mark[]
  readonly unchanged: boolean
  readonly changes: readonly Strip[]
  readonly areas: readonly Area[]
  readonly refusal: SeenRefusal | null
}

export interface ForecastRequest {
  readonly days: number
}
