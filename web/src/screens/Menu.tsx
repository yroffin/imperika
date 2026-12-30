import { useEffect, useRef } from 'react'
import { t } from '../i18n'
import { Close } from './Close'
import { entriesFor, VIEWS } from './entries'

/** The name of the game, its version, its keys, and the page of an admin. */
export function Menu({ version, admin, finger, onClose }: { version: string; admin: boolean; finger: boolean; onClose: () => void }) {
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const keys = [...entriesFor(finger), ...VIEWS].map(({ key, name }) => [key.toUpperCase(), name] as const)
  return (
    <section ref={panel} className="panel sheet menu" data-over="" tabIndex={-1} aria-label={t.band.menu}>
      <header>
        <h2>{t.title} <span className="quiet version">{t.version(version)}</span></h2>
        <Close onClose={onClose} />
      </header>
      {admin && <a href="/admin">{t.toAdmin}</a>}
      {!finger && (
        <>
          <h3>{t.menu.keys}</h3>
          <dl>{[...keys, ...t.menu.others].map(([key, does]) => <div key={key}><dt><kbd>{key}</kbd></dt><dd>{does}</dd></div>)}</dl>
        </>
      )}
      <h3>{finger ? t.menu.finger : t.menu.pointer}</h3>
      <dl>{(finger ? t.menu.fingers : t.menu.pointers).map(([how, does]) => <div key={how}><dt>{how}</dt><dd>{does}</dd></div>)}</dl>
    </section>
  )
}
