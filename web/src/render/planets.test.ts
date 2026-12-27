import { readFileSync } from 'node:fs'
import { Color, type InstancedBufferGeometry, type InterleavedBufferAttribute, Mesh, PerspectiveCamera, Vector3 } from 'three'
import { expect, it } from 'vitest'
import type { SeenSky } from '../api/contract'
import { aim } from './camera'
import { Drift, NUMBERS } from './drift'
import { frameDeck } from './framing'
import { hullGeometry } from './hull'
import { Planets, SMALLEST } from './planets'

const theme = readFileSync(new URL('../theme.css', import.meta.url), 'utf8')
const paint = (name: string) => {
  const [, value] = new RegExp(`--color-${name}: (#[0-9a-f]{6});`).exec(theme) ?? []
  if (!value) throw new Error(`${name} is not in the theme`)
  return new Color(value)
}

it('draws the star and six planets that all look different in one draw call, without a picture', () => {
  const { mesh } = new Planets(paint)
  expect(mesh).toBeInstanceOf(Mesh)
  expect(mesh.children).toHaveLength(0)
  const geometry = mesh.geometry as InstancedBufferGeometry
  expect(geometry.instanceCount).toBe(7)
  const [cloud, band, looks] = ['cloud', 'band', 'looks'].map((name) => geometry.getAttribute(name))
  const dressed = Array.from({ length: 7 }, (_, i) => [cloud, band, looks].map((one) => [one?.getX(i), one?.getY(i), one?.getZ(i)].join()).join())
  expect(new Set(dressed).size).toBe(7)
  expect(new Set(dressed.map((one) => one.split(',').slice(0, 3).join())).size).toBe(7) // by their colour already
  expect(`${mesh.material.vertexShader}${mesh.material.fragmentShader}`).not.toContain('sampler')
})
it('shows them where they are, never smaller than a bright star, and never changes their buffers', () => {
  const planets = new Planets(paint)
  const drift = new Drift()
  const at = { x: 0, y: -1, z: 0 }
  const body = { at, radius: 0.08, far: 0.001 }
  const sky: SeenSky = { bow: 0, bound: 0, star: { ...body, far: 0.1 }, planets: (['b', 'c', 'd', 'e', 'f', 'g'] as const).map((planet) => ({ planet, body, light: { x: 1, y: 0, z: 0 } })) }
  drift.follow(1, sky, false)
  const attribute = planets.mesh.geometry.getAttribute('at') as InterleavedBufferAttribute
  const { array } = attribute.data
  planets.show(drift, 0.001)
  expect(attribute.data.array).toBe(array)
  expect([attribute.getX(3), attribute.getY(3), attribute.getZ(3)]).toEqual([0, -1, 0])
  expect(array[3 * NUMBERS + 6]).toBeCloseTo(0.08)
  expect(planets.mesh.material.uniforms.smallest?.value).toBeCloseTo(0.001 * SMALLEST)
  expect(planets.mesh.material.vertexShader).toContain('max(size.x, smallest)')
})

// The place the server gives it: 40 degrees under the horizon, 163 on the left of the bow (application/sky.go).
it.each([[1920, 1080], [1920, 940], [1400, 850], [2560, 1080]])('shows the planet beside whole and clear of the ship when the game opens on a wide screen, %d by %d', (width, height) => {
  const plan = readFileSync(new URL('../../../internal/domain/deck.go', import.meta.url), 'utf8')
  const rows = [...plan.matchAll(/^\t\t"(.*)",$/gm)].map(([, row = '']) => row)
  expect(rows).toHaveLength(48)
  const camera = new PerspectiveCamera()
  aim(camera, frameDeck(20, 12, width / height), width / height)
  camera.updateMatrixWorld()
  const [under, around, radius] = [(40 * Math.PI) / 180, (-163 * Math.PI) / 180, Math.asin(1 / 12)]
  const way = new Vector3(Math.cos(under) * Math.cos(around), -Math.sin(under), Math.cos(under) * Math.sin(around))
  const aside = new Vector3(0, 1, 0).cross(way).normalize()
  const over = new Vector3().crossVectors(way, aside)
  const onScreen = (point: Vector3) => { const { x, y } = point.project(camera); return { x: ((x + 1) * width) / 2, y: ((1 - y) * height) / 2 } }
  const edge = Array.from({ length: 48 }, (_, i) => {
    const angle = (i / 24) * Math.PI
    return onScreen(way.clone().multiplyScalar(Math.cos(radius)).addScaledVector(aside, Math.sin(radius) * Math.cos(angle)).addScaledVector(over, Math.sin(radius) * Math.sin(angle)).add(camera.position))
  })
  // Under the title, above the keys.
  for (const { x, y } of edge) expect(x > 0 && x < width && y > 75 && y < height - 40, `${x}, ${y}`).toBe(true)
  const centre = onScreen(way.clone().add(camera.position))
  const largest = Math.max(...edge.map(({ x, y }) => Math.hypot(x - centre.x, y - centre.y)))
  const hull = hullGeometry({ width: 80, depth: 48, rows }, () => new Color()).getAttribute('position')
  let closest = Infinity
  const point = new Vector3()
  for (let i = 0; i < hull.count; i++) {
    const { x, y } = onScreen(point.fromBufferAttribute(hull, i))
    closest = Math.min(closest, Math.hypot(x - centre.x, y - centre.y))
  }
  expect(closest).toBeGreaterThan(largest)
})
