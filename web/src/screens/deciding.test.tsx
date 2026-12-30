import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { SeenDecision, SeenStudy } from '../api/contract'
import { lore } from '../api/lore.test.data'
import { systems } from '../api/systems.test.data'
import type { Rect } from '../render/framing'
import { buttonsOf } from './buttons.test.data'
import { Deciding, folds } from './Deciding'

const nothing = () => {}
const line = (kind: SeenDecision['kind'], more: Partial<SeenDecision> = {}): SeenDecision => ({ kind, count: 1, at: null, zone: null, planet: null, technology: null, ...more })
const tools = lore.technologies.findIndex(({ about }) => about?.id === 'tools')
const progress = lore.technologies.map((_, i) => ({ standing: i === tools ? 'studied' : 'later', made: i === tools ? 14 : 0, left: i === tools ? 2 : 16 }) as const)
const studying: SeenStudy = { goal: tools, studied: tools, open: [], misses: false, printers: 1, progress }
const all: SeenDecision[] = [line('course'), line('search', { at: { x: 4, z: 8 }, planet: 'd' }), line('recipe', { at: { x: 20, z: 8 }, zone: 'engines' }), line('goal', { count: 2 }), line('study', { technology: tools })]
const page = (decisions: readonly SeenDecision[], study: SeenStudy | null = null, { small = false, open = false } = {}) => renderToStaticMarkup(
  <Deciding decisions={decisions} study={study} lore={lore} systems={systems} system="hd110067" small={small} open={open} button={nothing} onDecide={nothing} onStudy={nothing} onOpen={nothing} />)
const lines = (html: string) => buttonsOf(html).map(([name]) => name)

it('tells each choice in its own line, in the order of the server, with what it is about', () => {
  expect(page(all)).toContain('<h2>À décider</h2>')
  expect(lines(page(all))).toEqual(['Choisir le prochain cap|Sinon, une planète sera tirée au sort.', 'Un monde oublié à fouiller|HD 110067 d', 'Une imprimante est sans recette|Moteurs', 'Choisir un objectif d’étude', 'Aucune imprimante n’étudie|Objectif : outillage'])
  expect(lines(page([line('recipe', { count: 3 })]))).toEqual(['3 imprimantes sont sans recette'])
  expect(buttonsOf(page(all)).every(([, may]) => may)).toBe(true)
})
it('tells under them what is studied, with its trials and a bar, and does not count it as a choice', () => {
  const html = page([line('course')], studying)
  expect(lines(html)).toEqual(['Choisir le prochain cap|Sinon, une planète sera tirée au sort.', 'Étude : outillage|14 / 16 essais'])
  expect(html).toMatch(/class="studied" style="width:87\.5%"/)
  expect(lines(page([line('course')], studying, { small: true }))).toEqual(['À décider (1)'])
  // Nothing is studied without a goal, nor without a printer.
  for (const study of [{ ...studying, goal: null, studied: null }, { ...studying, printers: 0 }]) expect(lines(page([], study))).toEqual([])
})
it('says nothing when there is nothing to decide', () => {
  expect(page([])).toBe('')
  expect(page([], studying)).not.toContain('décider')
  expect(lines(page([], studying))).toEqual(['Étude : outillage|14 / 16 essais'])
  expect(page([], studying, { small: true, open: true })).not.toContain('<button')
})
it('is one button in a small window, which opens the same lines in a panel', () => {
  const [shut, open] = [page(all, studying, { small: true }), page(all, studying, { small: true, open: true })]
  expect(lines(shut)).toEqual(['À décider (5)'])
  expect([shut, open].map((html) => /class="to-decide"[^>]*aria-expanded="(\w+)"/.exec(html)?.[1])).toEqual(['false', 'true'])
  expect(lines(open)).toEqual(['À décider (5)', 'Fermer', ...lines(page(all, studying))])
})
it('never flashes nor speaks by itself, and marks its place over the view', () => {
  expect(page(all, studying)).not.toMatch(/role="(alert|status)"|aria-live/)
  expect(page(all)).toMatch(/class="deciding" data-over=""/)
})
it('folds when it would touch the panel beside', () => {
  const rect = (left: number, top: number, wide: number, high: number): Rect => ({ left, top, right: left + wide, bottom: top + high })
  const list = rect(20, 84, 320, 254)
  // Someone, over the bar: there is room at 1366 x 768, not at 1024 x 640.
  expect([768, 640].map((high) => folds(list, [rect(20, high - 310, 400, 194)]))).toEqual([false, true])
  // What opens at the right: there is room at 1024 pixels, not at 700.
  expect([1024, 700].map((wide) => folds(list, [rect(wide - 420, 84, 400, 300)]))).toEqual([false, true])
  expect(folds(list, [])).toBe(false)
})
