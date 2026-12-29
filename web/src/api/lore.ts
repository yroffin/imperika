import type { KnownLore, KnownMaterial } from './contract'

// The names and the colours of the materials come from the file of the server (ADR 0036).

/** A material by its id. None for one that the players may not know of. */
export const materialOf = (lore: Pick<KnownLore, 'materials'> | null, id: string | null): KnownMaterial | undefined => lore?.materials.find((material) => material.id === id)

/** The names of some materials, null for those that the players may not know of. */
export const namesOf = (lore: Pick<KnownLore, 'materials'> | null, ids: readonly (string | null)[]): readonly (string | null)[] => ids.map((id) => materialOf(lore, id)?.name ?? null)
