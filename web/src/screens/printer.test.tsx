import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { Recipe, SeenPrinter, SeenSoftware, SeenStock } from '../api/contract'
import { Printer } from './Printer'
import { StockTable } from './Stock'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const recipes: Recipe[] = [{ kind: 'steel', takes: ['iron_ore', 'coal'], gives: 'steel', lasts: 30 }]
const plastic: Recipe = { kind: 'plastic', takes: ['coal', 'ice'], gives: 'plastic', lasts: 30 }
const NONE = { of: null, cubes: 0 }
const page = (more: Partial<SeenPrinter> = {}, software: Partial<SeenSoftware> = {}) => {
  const printer: SeenPrinter = { at: { x: 4, z: 8 }, recipe: 'steel', held: false, inputs: [{ of: 'iron_ore', cubes: 3 }, { of: 'coal', cubes: 0 }, NONE, NONE], output: ['steel', 'steel'], state: 'lacks', lacks: 'coal', left: null, ...more }
  return renderToStaticMarkup(<Printer printer={printer} software={{ recipes, toFind: 4, searched: [], ...software }} onClose={() => {}} onRefused={() => {}} />)
}
/** The recipes offered: whether each is the one followed, and may be chosen. */
const offered = (html: string) => [...html.matchAll(/<button type="button" aria-pressed="(\w+)"([^>]*)>([^<]+)</g)].map(([, followed, how = '', text]) => [text, followed === 'true', !how.includes('disabled')])
/** What is read under a title. */
const under = (html: string, title: string) => html.split(`<h3>${title}</h3>`)[1]?.split('<h3>')[0]?.replace(/<p role="alert">.*/, '').replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, '')

it('shows what a printer holds, its recipe, and why it waits', () => {
  const html = page()
  expect(html).toContain('Attend : il manque du charbon')
  expect(offered(html)).toEqual([['Aucune', false, true], ['Acier : 1 minerai de fer et 1 charbon, 30 s', true, true]])
  expect(under(html, 'Entrées')).toBe('Minerai de fer|3 / 4|Charbon|0 / 4') // what the recipe wants, also when there is none
  expect(under(html, 'Sortie')).toBe('Acier|2 / 4')
  for (const material of ['iron_ore', 'coal', 'steel']) expect(html).toContain(`background:var(--color-cube-${material})`)
})
it('offers the recipes known, and only counts the others', () => {
  const few = page()
  expect(few).toContain('4 logiciels restent à trouver, sur des mondes oubliés.')
  expect(few).not.toMatch(/plasti|moteur|batterie|perceuse/i)
  const more = page({}, { recipes: [...recipes, plastic], toFind: 1 })
  expect(offered(more).at(-1)).toEqual(['Plastique : 1 charbon et 1 glace, 30 s', false, true])
  expect(more).toContain('1 logiciel reste à trouver')
  expect(page({}, { toFind: 0 })).not.toContain('à trouver')
})
it('shows the time left, and a printer without a recipe', () => {
  expect(page({ state: 'works', lacks: null, left: 12 })).toContain('Imprime, encore 12 s<')
  const html = page({ recipe: null, inputs: [NONE, NONE, NONE, NONE], output: [], state: 'none', lacks: null })
  expect(html).toContain('Sans recette')
  expect(offered(html).map(([, followed]) => followed)).toEqual([true, false])
  expect([under(html, 'Entrées'), under(html, 'Sortie')]).toEqual(['Vide', 'Vide'])
})
it('lets nobody change the recipe of a printer that is to be taken away', () => {
  const html = page({ held: true, state: 'leaving', lacks: null })
  expect(html).toContain('Se vide avant d’être démontée')
  expect(offered(html).map(([, , may]) => may)).toEqual([false, false])
  expect(html).toContain('>Fermer</button>')
})

it('shows where the cubes of each material are, with its colour, also when there is none', () => {
  const stock: SeenStock[] = [{ material: 'iron_ore', stock: 1234, printers: 5, capsules: 16, robots: 2, total: 1257 }, { material: 'steel', stock: 0, printers: 0, capsules: 0, robots: 0, total: 0 }]
  const html = renderToStaticMarkup(<StockTable stock={stock} />)
  const lines = [...html.matchAll(/<tr>(.*?)<\/tr>/g)].map(([, line = '']) => [...line.matchAll(/<t[hd][^>]*>(.*?)<\/t[hd]>/g)].map(([, cell = '']) => cell.replace(/<[^>]+>/g, '').replace(/\s/g, ' ')))
  expect(lines).toEqual([['Matière', 'Dans le stock', 'Dans les imprimantes', 'Dans les capsules', 'Sur les robots', 'Total à bord'], ['Minerai de fer', '1 234', '5', '16', '2', '1 257'], ['Acier', '0', '0', '0', '0', '0']])
  expect(html).toContain('background:var(--color-cube-iron_ore)')
})
