import { t } from '../i18n'
import { type Does, entriesFor, VIEWS } from './entries'
import { Icon } from './Icon'
import type { Opened } from './panel'

/** What one does, at the bottom of the screen (ADR 0041). The one that is open is in gold, and says so. */
export function Bar({ open, finger, buttons, onOpen }: { open: Opened | null; finger: boolean; buttons: (opens: Opened) => (button: HTMLButtonElement | null) => void; onOpen: (which: Opened) => void }) {
  return (
    <nav className="bar" data-over="edge" aria-label={t.entries.name}>
      {entriesFor(finger).map(({ opens, name, key, icon }) => (
        <button key={opens} ref={buttons(opens)} type="button" aria-expanded={open === opens} aria-keyshortcuts={finger ? undefined : key} onClick={() => onOpen(opens)}>
          <Icon of={icon} />
          <strong>{name}</strong>
          {!finger && <kbd aria-hidden="true">{key.toUpperCase()}</kbd>}
        </button>
      ))}
    </nav>
  )
}

/** What turns the view of the ship, for those who have no key too. */
export function Camera({ finger, onDo }: { finger: boolean; onDo: (does: Does) => void }) {
  return (
    <div className="camera" data-over="" role="group" aria-label={t.camera.name}>
      {VIEWS.map(({ does, name, key, icon }) => (
        <button key={does} type="button" aria-label={name} title={name} aria-keyshortcuts={finger ? undefined : key} onClick={() => onDo(does)}>
          <Icon of={icon} />
          {!finger && <kbd aria-hidden="true">{key.toUpperCase()}</kbd>}
        </button>
      ))}
    </div>
  )
}
