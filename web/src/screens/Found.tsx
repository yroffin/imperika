import type { ForgottenWorld } from '../api/contract'
import { t } from '../i18n'

/** What a capsule just found on a forgotten world, for all those who play (ADR 0035). It never takes the keyboard from what they do. */
export function Found({ found, onClose }: { found: ForgottenWorld; onClose: () => void }) {
  return (
    <section className="panel found" role="status" aria-label={t.found.title(found)}>
      <header>
        <h2>{t.found.title(found)}</h2>
        <button type="button" onClick={onClose}>{t.found.close}</button>
      </header>
      <p>{t.found.makes(found)}</p>
      <p className="quiet">{t.found.left}</p>
      <blockquote>{t.found.words(found)}</blockquote>
    </section>
  )
}
