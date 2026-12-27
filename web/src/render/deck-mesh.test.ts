import { Color, Matrix4, Vector3 } from 'three'
import { expect, it, vi } from 'vitest'
import type { Deck } from '../api/contract'
import { cellLines, deckMesh } from './deck-mesh'

vi.mock('./palette', () => ({ themeColour: () => new Color() }))

const deck: Deck = { width: 4, depth: 2, rows: [' ###', '#D+#'] }

it('draws one box per cell, void excepted, walls above the floor', () => {
  const mesh = deckMesh(deck)
  expect(mesh.count).toBe(7)
  const matrix = new Matrix4()
  const boxes = Array.from({ length: mesh.count }, (_, i) => {
    mesh.getMatrixAt(i, matrix)
    const middle = new Vector3().setFromMatrixPosition(matrix)
    const size = new Vector3().setFromMatrixScale(matrix)
    return { x: middle.x, z: middle.z, wide: size.x, top: middle.y + size.y / 2 }
  })
  expect(boxes[0]).toMatchObject({ x: 0.375, z: 0.125, wide: 0.25 }) // a quarter of a tile
  expect(boxes.filter(({ top }) => top > 0.5)).toHaveLength(5)
  for (const { top } of boxes.filter(({ top }) => top <= 0.5)) expect(top).toBeCloseTo(0)
})

it('draws lines on the floors only, stronger every tile', () => {
  const lengths = (rows: string[]) =>
    cellLines({ width: rows[0]?.length ?? 0, depth: rows.length, rows }).map((lines) => lines.geometry.getAttribute('position').count / 2)
  expect(lengths(['##'])).toEqual([0, 0])
  expect(lengths(['.....'])).toEqual([3, 7]) // five strong ones along the edge of a tile, and two across
})
