import type { Ref } from 'react'
import type { KnownLore, SeenStudy } from '../api/contract'
import { t } from '../i18n'
import { Chosen, Goal } from './Technologies'

/** What is around the tree of light, which the 3D view draws in place of the ship (ADR 0037): the goal at the left, what there is to read of the one chosen at the right, and how the tree is shown. */
export function TreeOfLight({ lore, study, picked, flat, goal, side, onList, onBack, onRefused }: {
  lore: KnownLore
  study: SeenStudy
  picked: number | null
  flat: boolean
  goal: Ref<HTMLElement>
  side: Ref<HTMLElement>
  onList: () => void
  onBack: () => void
  onRefused: () => void
}) {
  return (
    <>
      <Goal lore={lore} study={study} side={goal} chosen={picked !== null} help={flat ? t.technologies.tree.helpFlat : t.technologies.tree.help} onList={onList} onClose={onBack} />
      {picked !== null && lore.technologies[picked] && <Chosen lore={lore} study={study} of={picked} side={side} onRefused={onRefused} />}
    </>
  )
}

/** How the tree is shown: after the bar, as the buttons of the view of the ship. */
export function TreeTools({ flat, onFlat, onList }: { flat: boolean; onFlat: () => void; onList: () => void }) {
  return (
    <div className="tree-tools" data-over="" role="group" aria-label={t.technologies.tree.name}>
      <button type="button" aria-pressed={flat} onClick={onFlat}>{t.technologies.tree.flat}</button>
      <button type="button" onClick={onList}>{t.technologies.tree.list}</button>
    </div>
  )
}
