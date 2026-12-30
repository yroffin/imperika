import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, KnownLore, KnownPlanet, SeenCapsule } from '../api/contract'
import { t } from '../i18n'
import { Close } from './Close'
import { Matter } from './Matter'

/** What a capsule does and brings, and whether it goes again: a choice shows once the server has it (ADR 0034). */
export function Capsule({ capsule, lore, planet, onClose, onRefused }: {
  capsule: SeenCapsule
  lore: KnownLore | null
  /** Where it goes or comes back from, undefined when it is there. */
  planet: KnownPlanet | undefined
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
  const { material, search } = capsule
  return (
    <section ref={panel} className="panel sheet" data-over="" tabIndex={-1} aria-label={t.capsule.title}>
      <header>
        <h2>{t.capsule.title}</h2>
        <Close onClose={onClose} />
      </header>
      <p className="figures">{t.capsule.state(capsule)}</p>
      <p className="quiet">{t.capsule.then(capsule)}</p>
      {planet && <p><span className="matter"><span className="ball" style={{ background: planet.clouds.color }} />{planet.name}</span></p>}
      <h3>{t.capsule.brings}</h3>
      {material
        ? <ul className="cubes"><li><Matter lore={lore} of={material}><span className="figures">{t.capsule.cubes(capsule)}</span></Matter></li></ul>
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
