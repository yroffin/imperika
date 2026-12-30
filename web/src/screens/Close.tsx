import { t } from '../i18n'
import { Icon } from './Icon'

/** Closes a panel, as Escape does. */
export function Close({ onClose }: { onClose: () => void }) {
  return <button type="button" className="close" aria-label={t.close} title={t.close} onClick={onClose}><Icon of="close" /></button>
}
