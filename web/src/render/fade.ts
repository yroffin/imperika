import type { System } from '../api/contract'

/** Seconds for a sky to go, or to come. */
export const FADES = 1.5

/** Which system is shown, and how much of it: during a jump the ark is in none (ADR 0028). It only changes once nothing of the
 * other is seen, so that two are never shown together. */
export class Fade {
  /** The one shown, or that was shown last. Null before the first. */
  system: System | null = null
  /** From 0, nothing, to 1. */
  seen = 0
  /** Whether the last news put all in place at once, without fading. */
  placed = false
  #tick: number | null = null

  /** Takes the system of the last news, null during a jump. After missed ticks, all is as it should be at once. Called for each image. */
  follow(tick: number, system: System | null, seconds: number): void {
    const missed = this.#tick === null || tick < this.#tick || tick > this.#tick + 1
    this.#tick = tick
    this.placed = missed
    if (missed) {
      this.system = system ?? this.system
      this.seen = system ? 1 : 0
      return
    }
    if (system && system !== this.system && this.seen === 0) this.system = system
    const step = seconds / FADES
    this.seen = system && system === this.system ? Math.min(1, this.seen + step) : Math.max(0, this.seen - step)
  }
}
