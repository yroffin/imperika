import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, KnownLore, SeenPrinter, SeenStudy } from '../api/contract'
import { materialOf, namesOf } from '../api/lore'
import { t } from '../i18n'
import { Close } from './Close'
import { Matter } from './Matter'

/** What a printer does, and the recipe it follows, or the study: a choice shows once the server has it. */
export function Printer({ printer, lore, study, onClose, onRefused }: {
  printer: SeenPrinter
  lore: KnownLore
  study: SeenStudy | null
  onClose: () => void
  onRefused: () => void
}) {
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const send = (kind: DecisionRequest['kind'], recipe: string | null = null) => {
    decide(kind, { at: printer.at, recipe })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  const inputs = printer.inputs.flatMap(({ of, cubes }) => (of ? [[of, cubes] as const] : []))
  const output = [...new Set(printer.output)].map((of) => [of, printer.output.filter((made) => made === of).length] as const)
  const about = printer.technology === null ? null : lore.technologies[printer.technology]?.about
  const progress = printer.technology === null ? null : study?.progress[printer.technology]
  return (
    <section ref={panel} className="panel sheet" data-over="" tabIndex={-1} aria-label={t.printer.title}>
      <header>
        <h2>{t.printer.title}</h2>
        <Close onClose={onClose} />
      </header>
      <p className="figures">{t.printer.state(printer, materialOf(lore, printer.lacks)?.name ?? null)}</p>
      {about && progress && (
        <>
          <h3>{t.printer.study}</h3>
          <p className="figures">{t.printer.tries(about.name, progress)}</p>
        </>
      )}
      <h3>{t.printer.recipe}</h3>
      <div className="recipes" role="group" aria-label={t.printer.recipe}>
        <button type="button" aria-pressed={printer.recipe === null && !printer.studies} disabled={printer.held} onClick={() => send('set_recipe')}>{t.printer.none}</button>
        {lore.recipes.map((recipe) => (
          <button key={recipe.id} type="button" aria-pressed={printer.recipe === recipe.id} disabled={printer.held} onClick={() => send('set_recipe', recipe.id)}>{t.printer.makes(recipe, namesOf(lore, recipe.takes))}</button>
        ))}
        <button type="button" aria-pressed={printer.studies} disabled={printer.held} onClick={() => send('set_study')}>{t.printer.study}</button>
      </div>
      <p className="quiet">{t.printer.toFind(lore.toFind)}</p>
      <h3>{t.printer.inputs}</h3>
      <Cubes lore={lore} piles={inputs} />
      <h3>{t.printer.output}</h3>
      <Cubes lore={lore} piles={output} />
      <p role="alert">{failed && t.printer.failed}</p>
    </section>
  )
}

function Cubes({ lore, piles }: { lore: KnownLore; piles: readonly (readonly [of: string, cubes: number])[] }) {
  if (piles.length === 0) return <p className="quiet">{t.printer.empty}</p>
  return (
    <ul className="cubes">
      {piles.map(([of, cubes]) => <li key={of}><Matter lore={lore} of={of}><span className="figures">{t.printer.cubes(cubes)}</span></Matter></li>)}
    </ul>
  )
}
