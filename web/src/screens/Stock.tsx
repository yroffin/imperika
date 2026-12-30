import { type CSSProperties, useEffect, useRef } from 'react'
import type { KnownLore, SeenStock } from '../api/contract'
import { materialOf } from '../api/lore'
import { t } from '../i18n'
import { Close } from './Close'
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

const PLACES = ['stock', 'printers', 'capsules', 'robots'] as const

/** The stock of the ark, with a reserve aboard or not: how much of each material, and where. */
export function Stock({ stock, lore, onClose }: { stock: readonly SeenStock[]; lore: KnownLore | null; onClose: () => void }) {
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const most = Math.max(1, ...stock.map(({ total }) => total))
  return (
    <section ref={panel} className="panel sheet holds-all" data-over="" tabIndex={-1} aria-label={t.entries.stock}>
      <header>
        <h2>{t.entries.stock}</h2>
        <Close onClose={onClose} />
      </header>
      <ul>
        {stock.map((line) => (
          <li key={line.material}>
            <Matter lore={lore} of={line.material}><span className="total figures">{t.stock.cubes(line.total)}</span></Matter>
            {line.total > 0 && (
              <span className="parts" aria-hidden="true" style={{ width: `${(100 * line.total) / most}%` }}>
                {PLACES.map((place) => line[place] > 0 && <span key={place} className={place} style={{ flexGrow: line[place], '--of': materialOf(lore, line.material)?.color } as CSSProperties} />)}
              </span>
            )}
            <p className="quiet figures">{t.stock.parts(line)}</p>
          </li>
        ))}
      </ul>
    </section>
  )
}
