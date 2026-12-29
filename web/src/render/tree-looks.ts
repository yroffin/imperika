import type { KnownTechnology, SeenProgress, SeenStudy } from '../api/contract'

// What the light of each technology tells (ADR 0037). Plain numbers, tested without WebGL.

/** How a technology shows. Its state is a shape, and not a colour alone. */
export interface Look {
  /** A full solid, its edges alone, a ring around, or a point: from 0, not there, to 1. */
  readonly solid: number
  readonly outline: number
  readonly ring: number
  readonly point: number
  /** The share of the ring that its trials fill. */
  readonly filled: number
  /** Whether a light goes along the ring: trials are being made. Without it, the ring is still. */
  readonly runs: boolean
  /** Whether it flickers: a software that nobody found. */
  readonly flickers: boolean
}

const NOTHING: Look = { solid: 0, outline: 0, ring: 0, point: 0, filled: 0, runs: false, flickers: false }

/** What is told of one, by where the ark is with it. Studying is whether trials are being made. */
export function lookOf(about: KnownTechnology['about'], { standing, made, left }: SeenProgress, studying: boolean): Look {
  if (!about) return { ...NOTHING, point: 1, flickers: true }
  if (standing === 'known') return { ...NOTHING, solid: 1, outline: 1 }
  // One begun keeps its ring while it waits, as it keeps its trials.
  const begun = standing === 'studied' || made > 0 ? { ring: 1, filled: made / Math.max(1, made + left), runs: standing === 'studied' && studying } : {}
  return standing === 'later' ? { ...NOTHING, point: 1, ...begun } : { ...NOTHING, outline: 1, ...begun }
}

/** All of them. The study waits without a printer. */
export const looksOf = (technologies: readonly KnownTechnology[], { progress, printers }: Pick<SeenStudy, 'progress' | 'printers'>): readonly Look[] =>
  technologies.map(({ about }, i) => lookOf(about, progress[i] ?? { standing: 'later', made: 0, left: 0 }, printers > 0))

/** The light that goes from those just known to those that they bring within reach: by the need, then by what builds on it. */
export function spreads(technologies: readonly Pick<KnownTechnology, 'needs'>[], before: readonly SeenProgress[], after: readonly SeenProgress[]): readonly (readonly [need: number, to: number])[] {
  const standing = (all: readonly SeenProgress[], i: number) => all[i]?.standing
  return technologies.flatMap(({ needs }, to) => {
    if (standing(before, to) !== 'later' || !['reach', 'studied'].includes(standing(after, to) ?? '')) return []
    return needs.flatMap((need) => (standing(before, need) !== 'known' && standing(after, need) === 'known' ? [[need, to] as const] : []))
  })
}
