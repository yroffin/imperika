import { useEffect, useRef } from 'react'
import type { SeenStock } from '../api/contract'
import { t } from '../i18n'

/** Where the cubes are, a line for each material. The server counts them. */
export function StockTable({ stock }: { stock: readonly SeenStock[] }) {
  return (
    <table className="stock">
      <thead>
        <tr><th>{t.stock.material}</th><th>{t.stock.kept}</th><th>{t.stock.printers}</th><th>{t.stock.capsules}</th><th>{t.stock.robots}</th><th>{t.stock.total}</th></tr>
      </thead>
      <tbody>
        {stock.map((line) => (
          <tr key={line.material}>
            <th scope="row"><span className="matter"><span className="swatch" style={{ background: `var(--color-cube-${line.material})` }} />{t.material(line.material)}</span></th>
            {([line.stock, line.printers, line.capsules, line.robots, line.total] as const).map((cubes, i) => <td key={i} className="figures">{t.stock.cubes(cubes)}</td>)}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

/** The stock of the ark, with a reserve aboard or not. */
export function Stock({ stock, onClose }: { stock: readonly SeenStock[]; onClose: () => void }) {
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  return (
    <section ref={panel} className="panel sheet" tabIndex={-1} aria-label={t.stock.title}>
      <header>
        <h2>{t.stock.title}</h2>
        <button type="button" onClick={onClose}>{t.stock.close}</button>
      </header>
      <StockTable stock={stock} />
    </section>
  )
}
