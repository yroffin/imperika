import type { Ref } from 'react'
import type { KnownLore, SeenStudy } from '../api/contract'
import { t } from '../i18n'
import { Chosen } from './Technologies'

/** What is around the tree of light, which the 3D view draws in place of the ship (ADR 0037): the way back, how it is shown, and what there is to read of the one chosen. */
export function TreeOfLight({ lore, study, picked, flat, side, onFlat, onList, onBack, onRefused }: {
  lore: KnownLore
  study: SeenStudy
  picked: number | null
  flat: boolean
  side: Ref<HTMLElement>
  onFlat: () => void
  onList: () => void
  onBack: () => void
  onRefused: () => void
}) {
  return (
    <>
      <section className="panel tree-tools" aria-label={t.technologies.tree.name}>
        <button type="button" onClick={onBack}>{t.technologies.tree.back}</button>
        <button type="button" aria-pressed={flat} onClick={onFlat}>{t.technologies.tree.flat}</button>
        <button type="button" onClick={onList}>{t.technologies.tree.list}</button>
      </section>
      {picked !== null && lore.technologies[picked] && <Chosen lore={lore} study={study} of={picked} side={side} onRefused={onRefused} />}
    </>
  )
}
