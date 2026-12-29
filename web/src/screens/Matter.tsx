import type { ReactNode } from 'react'
import type { KnownLore } from '../api/contract'
import { materialOf } from '../api/lore'
import { t } from '../i18n'

/** The colour and the name of a material, as the server has them, then what is told of it. */
export function Matter({ lore, of, children }: { lore: Pick<KnownLore, 'materials'> | null; of: string; children?: ReactNode }) {
  const known = materialOf(lore, of)
  return <span className="matter"><span className="swatch" style={{ background: known?.color }} />{t.material(known?.name ?? null)}{children}</span>
}
