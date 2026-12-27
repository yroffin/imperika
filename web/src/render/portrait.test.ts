import { Color, Texture, Vector3, type WebGLRenderer } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import type { SeenPerson } from '../api/contract'
import { keyOf } from '../api/crew'
import { CrewMesh } from './crew-mesh'
import { HUMAN } from './human'
import { distanceFor, HIGHEST, OPENING, Portrait, turn } from './portrait'
import { ROBOT } from './robot'

vi.mock('./palette', () => ({ themeColour: (name: string) => new Color().setScalar([...name].reduce((sum, one) => (sum * 31 + one.charCodeAt(0)) % 997, 7) / 997) }))
beforeEach(() => vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} }))

it('turns without limit to the sides, and from the floor to 60 degrees above', () => {
  expect(turn(OPENING, 10, 0).around).toBeCloseTo(OPENING.around + 15 * Math.PI)
  expect(turn(OPENING, -10, 0).around).toBeCloseTo(OPENING.around - 15 * Math.PI)
  expect(turn(OPENING, 0, 10).over).toBe(HIGHEST)
  expect(turn(OPENING, 0, -10).over).toBe(0)
})
it('sees a whole body in any frame, and a robot as large as a human', () => {
  for (const aspect of [0.3, 1, 3]) expect(distanceFor(HUMAN, aspect)).toBeGreaterThan(HUMAN)
  const share = (height: number) => height / (distanceFor(height, 1) - 0.125)
  expect(share(ROBOT)).toBeCloseTo(share(HUMAN))
})

const person = (who: SeenPerson['who'], x: number): SeenPerson => ({ who, walking: false, room: 'engines', place: 'engines', since: { day: 1, hour: 0, minute: 0 }, at: { x, z: 0 }, walked: [] })
const people = [person({ name: '', robot: 1 }, 0), person({ name: 'Anouk', robot: 0 }, 1), person({ name: '', robot: 2 }, 2), person({ name: 'Basile', robot: 0 }, 3), person({ name: 'Dario', robot: 0 }, 4)]

function studio() {
  const listeners: Record<string, (event: unknown) => void> = {}
  const box = { left: 0, bottom: 98, width: 98, height: 98 } // 100 once drawn
  const frame = { parentElement: null, getBoundingClientRect: () => box, setPointerCapture() {}, addEventListener: (name: string, heard: (event: unknown) => void) => { listeners[name] = heard } } as unknown as HTMLElement
  const canvas = { getBoundingClientRect: () => box, clientWidth: 100, clientHeight: 100 } as HTMLCanvasElement
  const crew = new CrewMesh(new Texture())
  const portrait = new Portrait(canvas, crew, () => {})
  portrait.through(frame)
  const render = vi.fn()
  const renderer = { setViewport() {}, setScissor() {}, setScissorTest() {}, clear() {}, render } as unknown as WebGLRenderer
  const show = (chosen: string | null) => {
    crew.show(people, chosen, true, 0.1)
    portrait.draw(renderer, chosen)
    return portrait.scene.children.filter((one) => one.visible && 'isInstancedMesh' in one)[0] as typeof crew.humans
  }
  const facing = (mesh: typeof crew.humans) => new Vector3(0, 0, 1).applyMatrix4(new (portrait.scene.matrix.constructor as new () => typeof portrait.scene.matrix)().fromArray(mesh.instanceMatrix.array))
  return { crew, show, listeners, render, facing }
}

it('shows each human with their own look, and a robot as a robot', () => {
  const { crew, show } = studio()
  people.filter(({ who }) => who.name).forEach(({ who }, index) => {
    const mesh = show(keyOf(who))
    for (const name of ['skinTone', 'hairTone', 'haircut'] as const)
      expect(mesh.geometry.getAttribute(name).getX(0)).toBe(crew.humans.geometry.getAttribute(name).getX(index))
    expect(mesh.instanceColor?.getX(0)).toBe(crew.humans.instanceColor?.getX(index))
    expect(mesh.geometry.getAttribute('position')).toBe(crew.humans.geometry.getAttribute('position')) // not loaded twice
  })
  expect(show(keyOf({ name: '', robot: 2 })).geometry.getAttribute('position')).toBe(crew.robots.geometry.getAttribute('position'))
})
it('draws nothing when nobody is chosen', () => {
  const { show, render } = studio()
  show(null)
  expect(render).not.toHaveBeenCalled()
})
it('is turned by a drag and by the arrows, and comes back for someone else', () => {
  const { show, listeners, facing } = studio()
  const [one, other] = [keyOf({ name: 'Anouk', robot: 0 }), keyOf({ name: 'Basile', robot: 0 })]
  const first = facing(show(one))
  expect(first.x).toBeCloseTo(Math.sin(OPENING.around))
  listeners.pointerdown?.({ isPrimary: true, pointerId: 1, clientX: 50, clientY: 50 })
  listeners.pointermove?.({ pointerId: 1, clientX: 60, clientY: 50 })
  listeners.pointerup?.({ pointerId: 1 })
  listeners.pointermove?.({ pointerId: 1, clientX: 90, clientY: 50 }) // no longer held
  const dragged = facing(show(one))
  expect(dragged.x).toBeCloseTo(Math.sin(turn(OPENING, 0.1, 0).around))
  listeners.keydown?.({ key: 'ArrowLeft', preventDefault() {} })
  expect(facing(show(one)).x).toBeLessThan(dragged.x)
  expect(facing(show(other)).x).toBeCloseTo(first.x)
})
