import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { KnownLore, SeenStudy } from '../api/contract'
import { busy, idle, lore, MATERIALS, more } from '../api/lore.test.data'
import { t } from '../i18n'
import { buttonsOf } from './buttons.test.data'
import { labelsOf } from './labels'
import { Technologies } from './Technologies'
import { TreeOfLight, TreeTools } from './TreeOfLight'

vi.mock('../api/client', () => ({ decide: () => { throw new Error('nothing may be sent') }, isRefused: () => false }))

const nothing = () => {}
const page = (picked: number | null, study: SeenStudy = idle, flat = false, known: KnownLore = lore) =>
  renderToStaticMarkup(<TreeOfLight lore={known} study={study} picked={picked} flat={flat} goal={null} side={null} onList={nothing} onBack={nothing} onRefused={nothing} />)
const text = (html: string) => html.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, '')
const lines = (known: KnownLore) => labelsOf(known).map(({ name, line }) => [name, line.map((piece) => piece.text).join('')])

it('has the plane and the list one button away, and the way back to the ship', () => {
  const tools = (flat: boolean) => renderToStaticMarkup(<TreeTools flat={flat} onFlat={nothing} onList={nothing} />)
  expect(text(tools(false))).toBe('À plat|Liste')
  expect(tools(false)).toContain('aria-pressed="false">À plat')
  expect(tools(true)).toContain('aria-pressed="true">À plat') // the same one folds it again
  expect(buttonsOf(page(null))).toEqual([['Fermer', true], ['Choisir un objectif', true]])
  expect(t.technologies.tree.help).toMatch(/A et E.*R :.*flèches.*F :.*G ou Échap/)
  expect([page(null), page(null, idle, true)].map((html) => [t.technologies.tree.help, t.technologies.tree.helpFlat].map((help) => html.includes(help)))).toEqual([[true, false], [false, true]])
})
it('tells at the left the goal, what it changes, what is studied and why it waits', () => {
  const html = page(null, busy)
  expect(text(html)).toContain('Technologies|Objectif|Grande soute|Cubes par trajet d’une capsule : 24 au lieu de 16|Étude en cours|Outillage|, 3 / 16 essais|Changer d’objectif|')
  expect(html).toMatch(/class="studied" style="width:18\.75%"/)
  expect(text(page(null))).toContain('Aucun objectif : choisissez une technologie à étudier.|Aucune imprimante n’étudie')
  expect(text(page(null, { ...busy, misses: true }))).toContain('Il manque un logiciel, à trouver sur un monde oublié.')
})
it('tells at the side the same as the list of the one chosen, with the choice of the goal', () => {
  for (const [picked, study] of [[2, idle], [3, busy], [1, idle], [0, idle]] as const) {
    const list = renderToStaticMarkup(<Technologies lore={lore} study={{ ...study, goal: picked }} onClose={nothing} onRefused={nothing} />)
    const detail = (html: string) => html.split('<div class="detail">')[1]?.split('<p role="alert">')[0]
    expect(detail(page(picked, { ...study, goal: picked }))).toBe(detail(list))
  }
  expect(page(2)).toContain('>En faire l’objectif</button>')
  expect(page(3, busy)).toContain('>Abandonner l’objectif</button>')
})
it('writes each recipe in one line, with the names of the file and the real time of today', () => {
  const materials = [...MATERIALS, { id: 'plastic', name: 'Plastique', color: '#f0e27a' }, { id: 'battery', name: 'Batterie au lithium', color: '#5fc46b' }, { id: 'motor', name: 'Moteur électrique', color: '#e07a3a' }, { id: 'drill', name: 'Perceuse sans fil', color: '#d94f70' }]
  const recipe = { id: 'drill', name: 'Perceuse sans fil', description: '', role: '', takes: ['plastic', 'battery', 'motor'], gives: 'drill', lasts: 60 }
  const drill = { column: 0, needs: [], about: { id: 'drill', name: 'Perceuse sans fil', description: '', recipe, changes: [], takes: [], trials: 0 } }
  const known = { ...lore, materials, technologies: [drill] }
  expect(lines(known)).toEqual([['Perceuse sans fil', 'Plastique + Batterie au lithium + Moteur électrique → Perceuse sans fil · 1 min']])
  // A faster printing: the time changes, and nothing else.
  expect(lines({ ...known, technologies: [{ ...drill, about: { ...drill.about, recipe: { ...recipe, lasts: 40 } } }] })[0]?.[1]).toMatch(/ · 40 s$/)
  expect([60, 90, 3600, 45].map(t.technologies.tree.lasts)).toEqual([' · 1 min', ' · 1 min 30', ' · 1 h', ' · 45 s'])
})
it('writes what a study takes, and names nothing that players cannot know of', () => {
  expect(lines(lore)).toEqual([
    ['Acier', 'Minerai de fer + Charbon → Acier · 30 s'],
    ['Logiciel inconnu', ''],
    ['Outillage', 'Acier + Charbon × 16'],
    ['Grande soute', 'Acier + Minerai de cuivre × 16'],
    ['Impression rapide', 'Matière inconnue + Acier × 24'],
  ])
  expect(lines(more)[1]).toEqual(['Plastique', 'Charbon + Glace → Plastique · 30 s']) // once it is found
})
it('gives the materials the colours of the file', () => {
  const [steel] = labelsOf(lore)
  expect(steel?.line.map(({ colour }) => colour)).toEqual(['#a63a2c', null, '#30333d', null, '#bccad8', null])
  expect(labelsOf(lore)[4]?.line[0]).toEqual({ text: 'Matière inconnue', colour: null })
})
