import { waitAfter } from '../retry'
import { type Deck, type Draft, type Gesture, LONGEST_DRAFT, type Mark, type Refused, type SeenRefusal } from './contract'
import { same } from './deck'
import { sameMarks } from './tools'

/** Ticks to wait for the target ordered to come in the news. Past them, it was refused, or replaced. */
const COMES_WITHIN = 3
/** Why the last thing drawn does not fit: nothing drawn later can mend it, so it goes. */
const MISSES: readonly Refused[] = ['no_door', 'no_floor', 'too_many_marks', 'no_room', 'too_many_things']
const NONE: readonly Mark[] = []

/** The draft of a player, as the page shows it. The same object until something changes. */
export interface Drafted {
  readonly strokes: readonly Gesture[]
  /** The last answer of the server, null before the first one. */
  readonly answer: Draft | null
  /** Why the last door, mark or thing drawn does not fit, until the next move. Its stroke is already out: kept, it would stop those after it. */
  readonly missed: SeenRefusal | null
  /** Whether that answer is the one of these strokes, on the present target. */
  readonly known: boolean
  /** An order is leaving. */
  readonly ordering: boolean
  /** The last order did not leave. */
  readonly failed: boolean
}

export interface DraftCalls {
  /** Asks the server what the strokes give. */
  readonly bring: (strokes: readonly Gesture[]) => Promise<Draft>
  readonly order: (target: Deck, marks: readonly Mark[]) => Promise<void>
  /** Says when the session is no longer worth anything, and does what is to be done then. */
  readonly refused: (error: unknown) => boolean
}

/** Holds the strokes, and asks the server what they give: one question at a time, and always about the last ones. It knows
 * neither the page nor the 3D view. */
export class Drafting {
  #state: Drafted = { strokes: [], answer: null, missed: null, known: false, ordering: false, failed: false }
  readonly #calls: DraftCalls
  readonly #followers = new Set<() => void>()
  #open = false
  #target: Deck | null = null
  #marks: readonly Mark[] = NONE
  #tick = 0
  /** The tick after which the target ordered is no longer waited for, null when none is. */
  #awaited: number | null = null
  /** The strokes or the target changed since the last question. */
  #stale = false
  #asking = false
  #failures = 0
  #again: ReturnType<typeof setTimeout> | undefined

  constructor(calls: DraftCalls) {
    this.#calls = calls
  }

  readonly state = (): Drafted => this.#state
  readonly subscribe = (onChange: () => void): (() => void) => {
    this.#followers.add(onChange)
    return () => this.#followers.delete(onChange)
  }

  /** What goes on around the draft: whether the builder is open, the target there is with its marks, and the tick. Works going on ask nothing. */
  follow(open: boolean, target: Deck | null, marks: readonly Mark[], tick: number): void {
    const opens = open && !this.#open
    const another = target !== this.#target || marks !== this.#marks
    this.#open = open
    this.#target = target
    this.#marks = marks
    this.#tick = tick
    const waited = this.#awaited !== null && (another || tick >= this.#awaited)
    if (waited) this.#awaited = null
    // What was drawn before is still there, but the deck went on: the last answer is worth nothing.
    if (opens) this.#set({ answer: null, missed: null, failed: false })
    if (opens || another || waited) this.#ask()
  }

  draw(stroke: Gesture): void {
    if (this.#state.strokes.length >= LONGEST_DRAFT) return
    this.#change([...this.#state.strokes, stroke])
  }

  undo(): void {
    this.#change(this.#state.strokes.slice(0, -1))
  }

  drop(): void {
    this.#change([])
  }

  #change(strokes: readonly Gesture[]): void {
    this.#set({ strokes, missed: null, failed: false })
    this.#ask()
  }

  /** Sends the target of the last answer, with its marks. Its strokes go once it is taken: they are the target of the world now. */
  async order(): Promise<void> {
    const { answer, known, ordering, strokes } = this.#state
    if (!answer || !known || ordering) return
    this.#set({ ordering: true, missed: null, failed: false })
    try {
      await this.#calls.order(answer.target, answer.marks)
    } catch (error) {
      return this.#set({ ordering: false, failed: !this.#calls.refused(error) })
    }
    this.#set({ ordering: false, strokes: this.#state.strokes.slice(strokes.length), known: false })
    // The news may have been quicker than the answer.
    if (this.#target && same(this.#target, answer.target) && sameMarks(this.#marks, answer.marks)) this.#ask()
    else this.#awaited = this.#tick + COMES_WITHIN
  }

  /** Takes the last door, mark or thing asked about out of the draft when it does not fit, and asks again: what was there stays shown. */
  #withoutLast(asked: readonly Gesture[], { refusal }: Draft): boolean {
    const at = asked.length - 1
    const { strokes } = this.#state
    const last = asked[at]
    if (!refusal || !MISSES.includes(refusal.why) || !(last?.mark || last?.thing || last?.stroke?.as === 'door') || strokes[at] !== last) return false
    this.#stale = true
    this.#set({ strokes: strokes.filter((_, i) => i !== at), missed: refusal, known: false })
    return true
  }

  #set(changes: Partial<Drafted>): void {
    this.#state = { ...this.#state, ...changes }
    for (const follower of this.#followers) follower()
  }

  #ask(): void {
    this.#stale = true
    if (this.#state.known) this.#set({ known: false })
    void this.#send()
  }

  async #send(): Promise<void> {
    // Until the target ordered is there, an answer would show the one before.
    if (!this.#stale || this.#asking || !this.#open || this.#awaited !== null) return
    clearTimeout(this.#again)
    this.#stale = false
    this.#asking = true
    try {
      const { strokes } = this.#state
      const answer = await this.#calls.bring(strokes)
      this.#failures = 0
      if (this.#awaited === null && !this.#withoutLast(strokes, answer)) this.#set({ answer, known: !this.#stale })
    } catch (error) {
      this.#stale = true
      if (!this.#calls.refused(error)) this.#again = setTimeout(() => void this.#send(), waitAfter(++this.#failures))
      return
    } finally {
      this.#asking = false
    }
    void this.#send()
  }
}
