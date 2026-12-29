import type { ForgottenWorld, SeenSoftware } from './contract'

/** The worlds searched since the last software the page knew, also while its link was lost. None when it knew nothing yet: the page just opened. */
export function foundSince(known: SeenSoftware | null, now: SeenSoftware | null): readonly ForgottenWorld[] {
  if (!known || !now) return []
  return now.searched.filter(({ system, planet }) => !known.searched.some((world) => world.system === system && world.planet === planet))
}
