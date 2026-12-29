import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, SeenCapsule, System } from '../api/contract'
import { t } from '../i18n'

/** What a capsule does and brings, and whether it goes again: a choice shows once the server has it (ADR 0034). */
export function Capsule({ capsule, system, onClose, onRefused }: {
  capsule: SeenCapsule
  /** The one the ark is in, null during a jump. */
  system: System | null
  onClose: () => void
  onRefused: () => void
}) {
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const send = (kind: DecisionRequest['kind']) => {
    decide(kind, { at: capsule.at })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  const { planet, material, cubes, search } = capsule
  return (
    <section ref={panel} className="panel sheet" tabIndex={-1} aria-label={t.capsule.title}>
      <header>
        <h2>{t.capsule.title}</h2>
        <button type="button" onClick={onClose}>{t.capsule.close}</button>
      </header>
      <p className="figures">{t.capsule.state(capsule)}</p>
      <p className="quiet">{t.capsule.then(capsule)}</p>
      {planet && system && <p><span className="matter"><span className="ball" style={{ background: `var(--color-planet-${system}-${planet})` }} />{t.planet(system, planet)}</span></p>}
      <h3>{t.capsule.brings}</h3>
      {material
        ? <ul className="cubes"><li className="matter"><span className="swatch" style={{ background: `var(--color-cube-${material})` }} />{t.material(material)}<span className="figures">{t.capsule.cubes(cubes)}</span></li></ul>
        : <p className="quiet">{t.capsule.empty}</p>}
      <div className="actions">
        <button type="button" disabled={capsule.held} onClick={() => send(capsule.stopped ? 'free_capsule' : 'stop_capsule')}>{capsule.stopped ? t.capsule.free : t.capsule.stop}</button>
        {search !== 'none' && <button type="button" disabled={search !== 'ready'} onClick={() => send('search_world')}>{t.capsule.search}</button>}
      </div>
      <p className="quiet">{t.capsule.cannot(capsule)}</p>
      <p role="alert">{failed && t.capsule.failed}</p>
    </section>
  )
}
