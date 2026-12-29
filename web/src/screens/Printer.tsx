import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { Material, RecipeKind, SeenPrinter, SeenSoftware } from '../api/contract'
import { t } from '../i18n'

/** What a printer does, and the recipe it follows: a choice shows once the server has it. */
export function Printer({ printer, software, onClose, onRefused }: {
  printer: SeenPrinter
  software: SeenSoftware
  onClose: () => void
  onRefused: () => void
}) {
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const choose = (recipe: RecipeKind | null) => {
    decide('set_recipe', { at: printer.at, recipe })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  const inputs = printer.inputs.flatMap(({ of, cubes }) => (of ? [[of, cubes] as const] : []))
  const output = [...new Set(printer.output)].map((of) => [of, printer.output.filter((made) => made === of).length] as const)
  return (
    <section ref={panel} className="panel sheet" tabIndex={-1} aria-label={t.printer.title}>
      <header>
        <h2>{t.printer.title}</h2>
        <button type="button" onClick={onClose}>{t.printer.close}</button>
      </header>
      <p className="figures">{t.printer.state(printer)}</p>
      <h3>{t.printer.recipe}</h3>
      <div className="recipes" role="group" aria-label={t.printer.recipe}>
        <button type="button" aria-pressed={printer.recipe === null} disabled={printer.held} onClick={() => choose(null)}>{t.printer.none}</button>
        {software.recipes.map((recipe) => (
          <button key={recipe.kind} type="button" aria-pressed={printer.recipe === recipe.kind} disabled={printer.held} onClick={() => choose(recipe.kind)}>{t.printer.makes(recipe)}</button>
        ))}
      </div>
      <p className="quiet">{t.printer.toFind(software.toFind)}</p>
      <h3>{t.printer.inputs}</h3>
      <Cubes piles={inputs} />
      <h3>{t.printer.output}</h3>
      <Cubes piles={output} />
      <p role="alert">{failed && t.printer.failed}</p>
    </section>
  )
}

function Cubes({ piles }: { piles: readonly (readonly [of: Material, cubes: number])[] }) {
  if (piles.length === 0) return <p className="quiet">{t.printer.empty}</p>
  return (
    <ul className="cubes">
      {piles.map(([of, cubes]) => (
        <li key={of} className="matter"><span className="swatch" style={{ background: `var(--color-cube-${of})` }} />{t.material(of)}<span className="figures">{t.printer.cubes(cubes)}</span></li>
      ))}
    </ul>
  )
}
