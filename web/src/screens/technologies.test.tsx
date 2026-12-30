import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { KnownLore, SeenStudy } from '../api/contract'
import { after, busy, idle, lore, more } from '../api/lore.test.data'
import { Technologies, Tree } from './Technologies'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const page = (study: SeenStudy, known: KnownLore = lore) => renderToStaticMarkup(<Technologies lore={known} study={study} onClose={() => {}} onRefused={() => {}} />)
const text = (html: string) => html.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, '')
/** The rows, by columns: how each looks, and what is written on it. */
const columns = (html: string) => (html.split('<div class="tree">')[1] ?? '').split('<ul>').slice(1).map((column) =>
  [...column.split('</ul>')[0]?.matchAll(/<button type="button" class="technology (\w+)" aria-pressed="(\w+)">(.*?)<\/button>/g) ?? []].map(([, looks, , row = '']) => [looks, text(row)]))
/** What is read of one: the panel opens on the goal. */
const detail = (technology: number, study: SeenStudy = idle, known: KnownLore = lore) => text(page({ ...study, goal: technology }, known).split('<div class="detail">')[1]?.split('<p role="alert">')[0] ?? '')

it('shows the technologies by columns, after all that they build on', () => {
  expect(columns(page(idle))).toEqual([
    [['known', 'Acier|Connue'], ['later', 'Logiciel inconnu|À trouver sur un monde oublié']],
    [['reach', 'Outillage|À portée'], ['later', 'Impression rapide|Pas encore à portée']],
    [['later', 'Grande soute|Pas encore à portée']],
  ])
})
it('tells apart what is known, studied, within reach or not, by its words too, with the trials of the one begun', () => {
  expect(columns(page(busy))).toEqual([
    [['known', 'Acier|Connue'], ['later', 'Logiciel inconnu|À trouver sur un monde oublié']],
    [['studied', 'Outillage|En cours d’étude|3 / 16 essais'], ['later', 'Impression rapide|Pas encore à portée']],
    [['later', 'Grande soute|Pas encore à portée|Objectif']],
  ])
  // Begun, then left for another goal, or for none: its trials are still there.
  const waits = { ...idle, progress: idle.progress.map((one, i) => (i === 2 ? { ...one, made: 3, left: 13 } : one)) }
  expect(columns(page(waits))[1]?.[0]).toEqual(['reach', 'Outillage|À portée|3 / 16 essais'])
  expect(columns(page(after))[1]?.[0]).toEqual(['known', 'Outillage|Connue'])
})
it('tells nothing of a software that nobody found, but its place', () => {
  const hidden = page({ ...idle, goal: 4, misses: true, open: [2, 3] })
  expect(hidden).not.toMatch(/plasti/i)
  expect(text(hidden)).toContain('S’appuie sur|Logiciel inconnu : à trouver sur un monde oublié')
  expect(detail(1)).toBe('Logiciel inconnu|À trouver sur un monde oublié')
  expect(columns(page(idle, more))[0]?.[1]).toEqual(['later', 'Plastique|Pas encore à portée']) // as the server says
})
it('tells what one does, before and after, its needs, and what is left to try', () => {
  const tools = detail(2, busy)
  for (const part of ['Outillage|En cours d’étude|Outillage, en quelques mots.', 'Ce qu’elle change|Construire une cellule de mur, de porte ou d’équipement : 20 s au lieu de 30 s|Retirer', 'S’appuie sur|Acier : connue', 'Un essai|Il prend 1 acier et 1 charbon. Il en reste 13 à faire.']) expect(tools).toContain(part)
  expect(detail(4)).toContain('Il prend 1 matière inconnue et 1 acier. Il en reste 24 à faire.')
  const steel = detail(0)
  expect(steel).toContain('Sa recette|Acier : 1 minerai de fer et 1 charbon, 30 s|Le minerai de fer fondu avec du charbon. La base de tout ce qui est solide à bord.')
  expect(steel).not.toMatch(/essai|S’appuie|change/)
  expect(detail(2, after)).not.toContain('Il en reste')
})
it('has the goal chosen or taken back, for those that the server allows', () => {
  expect(page(busy)).toContain('>Abandonner l’objectif</button>')
  expect(page(busy)).not.toContain('En faire l’objectif')
  expect(page(idle)).not.toMatch(/objectif<\/button>/) // none is picked
  expect(page(idle)).toContain('Choisissez une technologie pour en savoir plus.')
})
it('tells what is studied for the goal, and why it waits', () => {
  expect(text(page(busy))).toContain('Objectif : grande soute.|Étude en cours : outillage, 3 / 16 essais.')
  expect(page(busy)).not.toMatch(/Il manque un logiciel|Aucune imprimante/)
  const waits = page({ ...busy, goal: 4, studied: null, misses: true, printers: 0 })
  expect(waits).toContain('Il manque un logiciel, à trouver sur un monde oublié.')
  expect(waits).toContain('Aucune imprimante n’étudie')
  expect(page(idle)).toContain('Aucun objectif')
})
it('shows the same to who observes, without the choice', () => {
  const html = renderToStaticMarkup(<Tree lore={lore} study={busy} />)
  expect(columns(html)).toEqual(columns(page(busy)))
  expect(html).toContain('Il prend 1 acier et 1 minerai de cuivre. Il en reste 16 à faire.')
  expect(html).not.toMatch(/l’objectif<\/button>/)
})
