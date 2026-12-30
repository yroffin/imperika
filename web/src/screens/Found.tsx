import type { AboutTechnology, KnownSystem } from '../api/contract'
import type { Learned } from '../api/found'
import { planetOf } from '../api/systems'
import { t } from '../i18n'
import { Close } from './Close'

/** What the ark just learned, for all those who play: found on a forgotten world by a capsule (ADR 0035), or studied aboard (ADR 0036). It never
 * takes the keyboard from what they do. */
export function Found({ learned: { about, world }, systems, onClose }: { learned: Learned; systems: readonly KnownSystem[]; onClose: () => void }) {
  const title = world ? t.found.title(planetOf(systems, world.system, world.planet)?.name ?? world.planet) : t.technologies.learned(about.name)
  return (
    <section className="panel found" data-over="" role="status" aria-label={title}>
      <header>
        <h2>{title}</h2>
        <Close onClose={onClose} />
      </header>
      {world && <p>{t.found.makes(about)}</p>}
      <Changes about={about} />
      {!world && about.recipe && <p>{t.technologies.newRecipe}</p>}
      {world && (
        <>
          <p className="quiet">{t.found.left}</p>
          <blockquote>{t.found.words(world)}</blockquote>
        </>
      )}
    </section>
  )
}

/** The numbers that a technology changes, before and after. */
export function Changes({ about: { changes } }: { about: Pick<AboutTechnology, 'changes'> }) {
  return changes.length === 0 ? null : <ul className="changes figures">{changes.map((change) => <li key={change.number}>{t.technologies.change(change)}</li>)}</ul>
}
