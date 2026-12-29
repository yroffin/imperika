import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { ForgottenWorld } from '../api/contract'
import { Found } from './Found'

it.each([
  [{ system: 'hd110067', planet: 'd', recipe: 'plastic' }, 'HD 110067 d', 'fabriquer du plastique.', '« Nous étions trois cents. Le fer ne manquait pas, le reste si. Prenez ce qui tourne encore. »'],
  [{ system: 'hd110067', planet: 'g', recipe: 'motor' }, 'HD 110067 g', 'fabriquer un moteur électrique.', '« Les moteurs ont tenu plus longtemps que nous. Si vous rentrez, dites que nous avions essayé. »'],
  [{ system: 'hd136352', planet: 'c', recipe: 'battery' }, 'HD 136352 c', 'fabriquer une batterie au lithium.', '« Les derniers sont partis ce matin. Nous laissons les machines allumées, au cas où quelqu’un reviendrait. »'],
  [{ system: 'hd136352', planet: 'd', recipe: 'drill' }, 'HD 136352 d', 'fabriquer une perceuse sans fil.', '« On nous a dit que la Terre n’existait pas. Nous avons gardé la carte quand même. »'],
] as const)('tells the world, what can now be made, and the words left there: %o', (found: ForgottenWorld, ...texts: string[]) => {
  const html = renderToStaticMarkup(<Found found={found} onClose={() => {}} />)
  for (const text of texts) expect(html).toContain(text)
})
