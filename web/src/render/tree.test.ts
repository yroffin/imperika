import { Color, InstancedMesh, Mesh, type Object3D, type Scene, type WebGLRenderer } from 'three'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { KnownLore, KnownTechnology, SeenStudy } from '../api/contract'
import { after, busy, idle, lore } from '../api/lore.test.data'
import { TreeScene, type TreeShown } from './tree'
import { curve, SPREADS } from './tree-links'
import { type Label, packed } from './tree-names'
import { NOTHING_OVER } from './tree-turn'
import { grown } from './tree.test.data'

const paint = () => new Color()
/** What is listened to in the window, by its name, and what was written in pictures. */
let ears: Map<string, Set<(event: object) => void>>
let written: string[]
let still = false

const listening = (all: Map<string, Set<(event: object) => void>>) => ({
  addEventListener: (name: string, listener: (event: object) => void, { signal }: { signal?: AbortSignal } = {}) => {
    const set = all.get(name) ?? new Set()
    all.set(name, set.add(listener))
    signal?.addEventListener('abort', () => set.delete(listener))
  },
})
beforeEach(() => {
  ears = new Map()
  written = []
  still = false
  const pen = { measureText: (text: string) => ({ width: text.length * 20 }), fillText: (text: string) => written.push(text), strokeText() {}, fillRect() {}, strokeRect() {} }
  vi.stubGlobal('document', { createElement: () => ({ width: 0, height: 0, getContext: () => pen }), documentElement: {} })
  vi.stubGlobal('getComputedStyle', () => ({ getPropertyValue: () => 'serif' }))
  vi.stubGlobal('matchMedia', () => ({ get matches() { return still } }))
  vi.stubGlobal('addEventListener', listening(ears).addEventListener)
})
afterEach(() => { vi.unstubAllGlobals() })

const labelled = (technologies: readonly KnownTechnology[]): Label[] => technologies.map(({ about }, i) => ({ name: about?.name ?? `T${i}`, line: [{ text: `R${i}`, colour: null }] }))
function made(more: Partial<TreeShown> = {}) {
  const heard = new Map<string, Set<(event: object) => void>>()
  const canvas = { clientWidth: 1400, clientHeight: 850, getBoundingClientRect: () => ({ left: 0, top: 0, width: 1400, height: 850 }), setPointerCapture() {}, ...listening(heard) } as unknown as HTMLCanvasElement
  let shown: TreeShown = { lore, study: idle, labels: labelled(lore.technologies), picked: null, flat: false, over: NOTHING_OVER, ...more }
  const picks: (number | null)[] = []
  const tree = new TreeScene(canvas, shown, paint, (picked) => { picks.push(picked); shown = { ...shown, picked } })
  let images = 0
  const renderer = { clear() {}, render: (scene: Scene) => { images++; scene.updateMatrixWorld() } } as unknown as WebGLRenderer
  const live = (seconds: number, next: Partial<TreeShown> = {}) => {
    shown = { ...shown, ...next }
    for (let i = 0; i < Math.max(1, Math.round(seconds * 50)); i++) tree.show(renderer, shown, 0.02)
  }
  const send = (name: string, event: object, all = heard) => { for (const listener of [...(all.get(name) ?? [])]) listener({ isPrimary: true, button: 0, preventDefault() {}, ...event }) }
  const press = (key: string) => send('keydown', { key }, ears)
  const nodes = tree.scene.children.find((child) => child instanceof InstancedMesh) as InstancedMesh
  /** The shape of one: solid, outline, ring, point. */
  const shape = (i: number) => [0, 1, 2, 3].map((k) => Number(nodes.geometry.getAttribute('shape').array[4 * i + k]?.toFixed(2)))
  const at = (i: number) => [12, 13, 14].map((k) => nodes.instanceMatrix.array[16 * i + k] as number)
  return { tree, live, send, press, picks, shape, at, nodes, heard, images: () => images }
}
const meshes = (scene: Object3D) => scene.children.filter((child): child is Mesh => child instanceof Mesh)
const sixty = (): KnownLore => ({ ...lore, technologies: grown(60, 8).map((one, i) => ({ ...one, about: { id: `t${i}`, name: `Technologie ${i}`, description: '', recipe: null, changes: [], takes: ['steel'], trials: 16 } })) })
const begun = (count: number): SeenStudy => ({ goal: null, studied: null, open: [], misses: false, printers: 0, progress: Array.from({ length: count }, () => ({ standing: 'later', made: 0, left: 16 })) })

it('draws 60 technologies in three meshes: the nodes, the links and the names', () => {
  const all = sixty()
  const { tree, nodes, live } = made({ lore: all, study: begun(60), labels: labelled(all.technologies) })
  live(0.1)
  expect(meshes(tree.scene)).toHaveLength(3)
  expect(nodes.count).toBe(60)
  expect(tree.scene.children).toHaveLength(3)
  tree.dispose()
})
it('writes the names once, and again only when a name or a recipe changes', () => {
  const { live, tree } = made()
  live(1)
  const once = written.length
  expect(written).toEqual(['Acier', 'T1', 'Outillage', 'Grande soute', 'Impression rapide', 'R0', 'R1', 'R2', 'R3', 'R4'])
  live(1, { study: busy, picked: 2 })
  live(1, { lore: { ...lore }, labels: labelled(lore.technologies) }) // the same ones, sent again
  expect(written).toHaveLength(once)
  live(0.1, { labels: labelled(lore.technologies).map((label, i) => (i === 1 ? { ...label, name: 'Plastique' } : label)) })
  expect(written.slice(once)).toContain('Plastique')
  tree.dispose()
})
it('gives back all that the graphics card holds, 20 times', () => {
  let [held, most] = [0, 0]
  for (let i = 0; i < 20; i++) {
    const { tree, live, heard } = made()
    live(0.1)
    const names = meshes(tree.scene).map(({ material }) => (material as unknown as { uniforms?: { written?: { value: { addEventListener: (name: 'dispose', listener: () => void) => void } } } }).uniforms?.written?.value).filter((value) => value !== undefined)
    const all = [...meshes(tree.scene).flatMap(({ geometry, material }) => [geometry, material as { addEventListener: (name: 'dispose', listener: () => void) => void }]), ...names]
    held += all.length
    most = Math.max(most, held)
    for (const one of all) one.addEventListener('dispose', () => { held-- })
    tree.dispose()
    expect([...heard.values(), ...ears.values()].every((set) => set.size === 0)).toBe(true) // and it listens to nobody
  }
  expect([held, most]).toEqual([0, 7])
})
it('goes up all along a link, and joins what it links', () => {
  const at = (slot: number) => ({ ring: [slot * 2, slot * 3, -slot] as const, flat: [-slot, slot * 3, 0] as const })
  for (const form of ['ring', 'flat'] as const) {
    const points = curve({ need: 0, to: 2, by: [1] }, at, form)
    for (let i = 1; i < points.length; i++) expect(points[i]?.at[1]).toBeGreaterThan(points[i - 1]?.at[1] as number)
    expect([points[0]?.at[0], points.at(-1)?.at[0]]).toEqual([at(0)[form][0], at(2)[form][0]])
    expect(points.every(({ way }) => way[1] > 0)).toBe(true)
  }
})
it('shows the states by their shapes, and lets the light come before what it brings', () => {
  const { live, shape, tree } = made({ study: busy })
  live(2)
  expect([0, 1, 2, 3].map(shape)).toEqual([[1, 1, 0, 0], [0, 0, 0, 1], [0, 1, 1, 0], [0, 0, 0, 1]])
  live(SPREADS / 2, { study: after }) // the tools are known: the larger hold waits for their light
  expect(shape(2)[0]).toBeGreaterThan(0.9)
  expect(shape(3)).toEqual([0, 0, 0, 1])
  live(2.5)
  expect(shape(3)).toEqual([0, 1, 1, 0])
  tree.dispose()
})
it('has nothing that moves by itself with reduced motion, and shows a change at once', () => {
  still = true
  const { live, shape, at, tree, nodes } = made({ study: busy, flat: true })
  live(0.02)
  const before = [0, 1, 2].map(at)
  live(20)
  expect([0, 1, 2].map(at)).toEqual(before)
  expect(before.every(([, , z]) => Math.abs(z as number) < 1e-6)).toBe(true) // it opens flat
  const uniforms = meshes(tree.scene).map(({ material }) => (material as unknown as { uniforms: Record<string, { value: number }> }).uniforms)
  expect(uniforms.map(({ time }) => time?.value ?? 0)).toEqual([0, 0, 0])
  expect([uniforms.find(({ rises }) => rises)?.rises?.value, uniforms.find(({ moves }) => moves)?.moves?.value]).toEqual([0, 0])
  live(0.02, { study: after })
  expect(shape(3)).toEqual([0, 1, 1, 0])
  live(0.02, { flat: false })
  expect(nodes.instanceMatrix.array.some((value, i) => i % 16 === 14 && Math.abs(value) > 0.5)).toBe(true) // round at once
  tree.dispose()
})
it('chooses the one clicked, which comes to the front, and nobody after a drag', () => {
  const { live, send, press, picks, at, tree } = made()
  press('ArrowUp')
  live(3)
  const [first] = picks
  expect(first).not.toBeNull()
  const [x = 0, , z = 0] = at(first as number)
  expect(Math.abs(x)).toBeLessThan(0.1)
  expect(z).toBeGreaterThan(1.5)
  // It is in the middle of the window, at some height: a click there finds it.
  const found = Array.from({ length: 170 }, (_, i) => i * 5).some((y) => {
    send('pointerdown', { clientX: 700, clientY: y })
    send('pointerup', { clientX: 700, clientY: y })
    return picks.at(-1) === first
  })
  expect(found).toBe(true)
  const count = picks.length
  send('pointerdown', { clientX: 700, clientY: 400 })
  send('pointermove', { clientX: 900, clientY: 400 })
  send('pointerup', { clientX: 900, clientY: 400 })
  expect(picks).toHaveLength(count)
  send('pointerdown', { clientX: 5, clientY: 5 })
  send('pointerup', { clientX: 5, clientY: 5 })
  expect(picks.at(-1)).toBeNull() // nothing there
  tree.dispose()
})
it('is another tree only with another graph', () => {
  const { tree } = made()
  expect(tree.fits(lore.technologies.map((one) => ({ ...one, about: null })))).toBe(true)
  expect(tree.fits([...lore.technologies, { column: 0, needs: [], about: null }])).toBe(false)
  tree.dispose()
})
it('packs the names in one picture, none over another', () => {
  const boxes = Array.from({ length: 40 }, (_, i) => ({ wide: 100 + ((i * 37) % 300), high: i < 20 ? 60 : 40 }))
  const { places, high } = packed(boxes, 1000)
  boxes.forEach((box, i) => {
    const place = places[i] as { x: number; y: number }
    expect(place.x + box.wide).toBeLessThanOrEqual(1000)
    expect(place.y + box.high).toBeLessThanOrEqual(high)
    places.slice(0, i).forEach((other, j) => {
      const beside = place.x >= other.x + (boxes[j]?.wide ?? 0) || other.x >= place.x + box.wide
      expect(beside || place.y >= other.y + (boxes[j]?.high ?? 0) || other.y >= place.y + box.high).toBe(true)
    })
  })
})
