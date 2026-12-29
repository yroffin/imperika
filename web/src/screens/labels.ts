import type { KnownLore, KnownTechnology } from '../api/contract'
import { materialOf } from '../api/lore'
import { t } from '../i18n'
import type { Label, Piece } from '../render/tree-names'

/** What is written beside each technology of the tree: its name, and in one line its recipe, or what is needed to study it. Nothing of a software that nobody found. */
export const labelsOf = (lore: Pick<KnownLore, 'materials' | 'technologies'>): readonly Label[] =>
  lore.technologies.map(({ about }) => (about ? { name: about.name, line: lineOf(lore, about) } : { name: t.technologies.unknown, line: [] }))

function lineOf(lore: Pick<KnownLore, 'materials'>, { recipe, takes, trials }: NonNullable<KnownTechnology['about']>): readonly Piece[] {
  const matter = (id: string | null): Piece => {
    const known = materialOf(lore, id)
    return { text: t.material(known?.name ?? null), colour: known?.color ?? null }
  }
  const plain = (text: string): Piece => ({ text, colour: null })
  const all = (ids: readonly (string | null)[]) => ids.flatMap((id, i) => (i === 0 ? [matter(id)] : [plain(t.technologies.tree.and), matter(id)]))
  if (recipe) return [...all(recipe.takes), plain(t.technologies.tree.gives), matter(recipe.gives), plain(t.technologies.tree.lasts(recipe.lasts))]
  return trials > 0 ? [...all(takes), plain(t.technologies.tree.times(trials))] : []
}
