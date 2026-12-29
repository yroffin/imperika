import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Learned } from '../api/found'
import { FAST, more, PLASTICS, TOOLS } from '../api/lore.test.data'
import { systems } from '../api/systems.test.data'
import { Found } from './Found'

const page = (learned: Learned) => renderToStaticMarkup(<Found learned={learned} systems={systems} onClose={() => {}} />)
const [world = null] = more.searched

it('tells the world, what can now be made, and the words left there', () => {
  const html = page({ about: PLASTICS, world })
  for (const text of ['Trouvé sur HD 110067 d', 'Un logiciel oublié : « Plastique ». Les imprimantes ont maintenant sa recette.', '« Nous étions trois cents. Prenez ce qui tourne encore. »']) expect(html).toContain(text)
  // One that gives no recipe has something to tell too.
  const other = page({ about: { ...PLASTICS, recipe: null, changes: FAST.changes }, world })
  expect(other).toContain('Vitesse des recettes : 150 % au lieu de 100 %')
  expect(other).not.toContain('recette.')
})
it('tells the name of what was studied, and what it changes', () => {
  const html = page({ about: TOOLS, world: null })
  for (const text of ['Technologie étudiée : outillage', 'Construire une cellule de mur, de porte ou d’équipement : 20 s au lieu de 30 s', 'Retirer une cellule de mur, de porte ou d’équipement : 10 s au lieu de 15 s']) expect(html).toContain(text)
  expect(html).not.toMatch(/oublié|mots/)
  expect(page({ about: { ...PLASTICS, trials: 3 }, world: null })).toContain('Les imprimantes ont maintenant sa recette.')
})
