import { useEffect, useRef } from 'react'
import type { KnownLore, SeenStock } from '../api/contract'
import { t } from '../i18n'
import { Matter } from './Matter'

/** Where the cubes are, a line for each material. The server counts them. */
export function StockTable({ stock, lore }: { stock: readonly SeenStock[]; lore: KnownLore | null }) {
  return (
    <table className="stock">
      <thead>
        <tr><th>{t.stock.material}</th><th>{t.stock.kept}</th><th>{t.stock.printers}</th><th>{t.stock.capsules}</th><th>{t.stock.robots}</th><th>{t.stock.total}</th></tr>
      </thead>
      <tbody>
        {stock.map((line) => (
          <tr key={line.material}>
            <th scope="row"><Matter lore={lore} of={line.material} /></th>
            {([line.stock, line.printers, line.capsules, line.robots, line.total] as const).map((cubes, i) => <td key={i} className="figures">{t.stock.cubes(cubes)}</td>)}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

/** The stock of the ark, with a reserve aboard or not. */
export function Stock({ stock, lore, onClose }: { stock: readonly SeenStock[]; lore: KnownLore | null; onClose: () => void }) {
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  return (
    <section ref={panel} className="panel sheet" tabIndex={-1} aria-label={t.stock.title}>
      <header>
        <h2>{t.stock.title}</h2>
        <button type="button" onClick={onClose}>{t.stock.close}</button>
      </header>
      <StockTable stock={stock} lore={lore} />
    </section>
  )
}
