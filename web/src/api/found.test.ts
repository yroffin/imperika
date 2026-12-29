import { expect, it } from 'vitest'
import type { ForgottenWorld, SeenSoftware } from './contract'
import { foundSince } from './found'

const [one, other]: [ForgottenWorld, ForgottenWorld] = [{ system: 'hd110067', planet: 'd', recipe: 'plastic' }, { system: 'hd136352', planet: 'd', recipe: 'drill' }]
const software = (...searched: ForgottenWorld[]): SeenSoftware => ({ recipes: [], toFind: 4 - searched.length, searched })

it('tells what was found since, whatever the order', () => {
  expect(foundSince(software(), software(one))).toEqual([one])
  expect(foundSince(software(other), software(one, other))).toEqual([one])
  expect(foundSince(software(), software(one, other))).toEqual([one, other]) // while the link was lost
  expect(foundSince(software(one), software(one))).toEqual([])
})
it('tells nothing when the page opens: those are in the course', () => {
  expect(foundSince(null, software(one))).toEqual([])
  expect(foundSince(null, null)).toEqual([])
})
