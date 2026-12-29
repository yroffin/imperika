import type { KnownPlanet, KnownSystem, SeenJump } from './contract'

// The server names the systems and the planets by their ids. What there is to show of them is in the welcome, once for all (ADR 0038).

/** A system by its id. There is none during a jump. */
export const systemOf = (systems: readonly KnownSystem[], id: string | null | undefined): KnownSystem | undefined => systems.find(({ system }) => system === id)

/** A planet by its id and the one of its system: another system may have the same. */
export const planetOf = (systems: readonly KnownSystem[], system: string | null | undefined, id: string | null | undefined): KnownPlanet | undefined =>
  systemOf(systems, system)?.planets.find(({ planet }) => planet === id)

/** Where a jump would go: where one is asked for, or the system picked among those that may be, or the first of them. */
export const targetOf = ({ to, open }: Pick<SeenJump, 'to' | 'open'>, picked: string | null): string | undefined =>
  to ?? (picked !== null && open.includes(picked) ? picked : open[0])
