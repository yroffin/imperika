import type { AboutTechnology, KnownLore, SearchedWorld, SeenStudy } from './contract'

/** What is told of the technologies at some time. */
export interface Lore {
  readonly lore: KnownLore | null
  readonly study: SeenStudy | null
}

/** A technology just learned, with the world where it was found, null for one studied aboard. */
export interface Learned {
  readonly about: AboutTechnology
  readonly world: SearchedWorld | null
}

/** What was found and studied since what the page knew, also while its link was lost. Nothing when it knew nothing yet: the page just opened. */
export function learnedSince(known: Lore, now: Lore): readonly Learned[] {
  const [before, after] = [known.lore, now.lore]
  if (!before || !after || !known.study || !now.study) return []
  const worlds = after.searched.filter(({ system, planet }) => !before.searched.some((world) => world.system === system && world.planet === planet))
  const found = worlds.flatMap((world) => {
    const about = after.technologies[world.technology]?.about
    return about ? [{ about, world }] : []
  })
  const had = new Set(studied(before, known.study).map(({ id }) => id)) // the file may have another order now
  return [...found, ...studied(after, now.study).filter(({ id }) => !had.has(id)).map((about) => ({ about, world: null }))]
}

/** Those known that took trials. */
function studied(lore: KnownLore, { progress }: SeenStudy): readonly AboutTechnology[] {
  return lore.technologies.flatMap(({ about }, i) => (about && about.trials > 0 && progress[i]?.standing === 'known' ? [about] : []))
}
