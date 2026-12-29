import { expect, it } from 'vitest'
import { planetOf, systemOf, targetOf } from './systems'
import { systems, wider } from './systems.test.data'

it('finds a system and its planets by the ids of the server', () => {
  expect(systemOf(systems, 'hd136352')?.name).toBe('HD 136352')
  expect(planetOf(systems, 'hd110067', 'b')?.name).toBe('HD 110067 b')
  expect(planetOf(systems, 'hd136352', 'b')?.name).toBe('HD 136352 b') // the same id, another planet
  expect(planetOf(wider, 'hd110067', 'far_one')?.name).toBe('Lointaine')
})
it('finds nothing during a jump, nor for what the server does not know', () => {
  expect([systemOf(systems, null), planetOf(systems, null, 'b'), planetOf(systems, 'hd110067', null), planetOf(systems, 'hd136352', 'g')]).toEqual([undefined, undefined, undefined, undefined])
})
it('jumps to the system picked, as long as it may be', () => {
  const open = ['hd136352', 'tertia']
  expect(targetOf({ to: null, open }, null)).toBe('hd136352')
  expect(targetOf({ to: null, open }, 'tertia')).toBe('tertia')
  expect(targetOf({ to: null, open: ['hd136352'] }, 'tertia')).toBe('hd136352')
  expect(targetOf({ to: 'hd136352', open: [] }, 'tertia')).toBe('hd136352')
  expect(targetOf({ to: null, open: [] }, null)).toBeUndefined()
})
