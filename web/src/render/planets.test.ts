import { readFileSync } from 'node:fs'
import { Color, type InstancedBufferGeometry, type InterleavedBufferAttribute, Mesh, PerspectiveCamera, Vector3 } from 'three'
import { expect, it } from 'vitest'
import type { KnownSystem, SeenBody, SeenSky } from '../api/contract'
import { SAMPLE, knownOf, systems, wider } from '../api/systems.test.data'
import { aim } from './camera'
import { Drift, NUMBERS } from './drift'
import { type Rect, roomIn } from './framing'
import { hullGeometry } from './hull'
import { frameOpening, shapeOf } from './look'
import { Planets, SMALLEST } from './planets'

const skyOf = ({ system, planets }: KnownSystem, body: SeenBody): SeenSky => ({
  system, bow: 0, bound: 0, star: { ...body, far: 0.1 }, planets: planets.map(({ planet }) => ({ planet, body, light: { x: 1, y: 0, z: 0 } })),
})
const [first, second] = systems as [KnownSystem, KnownSystem]
const knowing = (all: readonly KnownSystem[]) => {
  const planets = new Planets()
  planets.know(all)
  return planets
}
const below: SeenBody = { at: { x: 0, y: -1, z: 0 }, radius: 0.08, far: 0.001 }

// With a planet and a system more, which are only in the file, as with those of the tests.
it.each([['the first ones', systems], ['more of them', wider]])('draws each star and its planets, that all look different, in one draw call, without a picture: %s', (_, all) => {
  const planets = knowing(all)
  const { mesh } = planets
  const colours: Color[] = []
  all.forEach((system, at) => {
    const { color, planets: known } = system
    const drift = new Drift()
    drift.follow(at, skyOf(system, below), false)
    planets.show(drift, 0.001)
    expect(mesh.visible).toBe(true)
    expect(mesh).toBeInstanceOf(Mesh)
    expect(mesh.children).toHaveLength(0)
    const geometry = mesh.geometry as InstancedBufferGeometry
    expect(geometry.instanceCount).toBe(1 + known.length)
    const [cloud, band, looks] = ['cloud', 'band', 'looks'].map((name) => geometry.getAttribute(name))
    const dressed = Array.from({ length: 1 + known.length }, (_, i) => [cloud, band, looks].map((one) => [one?.getX(i), one?.getY(i), one?.getZ(i)].join()).join())
    expect(new Set(dressed).size).toBe(1 + known.length)
    // The star first, then its planets, as the server tells them.
    ;[{ color, band: color, bands: 0, waves: 0, start: 0 }, ...known.map(({ clouds }) => clouds)].forEach((clouds, i) => {
      const [main, other] = [new Color(clouds.color), new Color(clouds.band)]
      expect([cloud?.getX(i), cloud?.getY(i), cloud?.getZ(i)]).toEqual([expect.closeTo(main.r), expect.closeTo(main.g), expect.closeTo(main.b)])
      expect([band?.getX(i), band?.getY(i), band?.getZ(i)]).toEqual([expect.closeTo(other.r), expect.closeTo(other.g), expect.closeTo(other.b)])
      expect([looks?.getX(i), looks?.getY(i), looks?.getZ(i)]).toEqual([expect.closeTo(clouds.bands), expect.closeTo(clouds.waves), expect.closeTo(clouds.start)])
      if (i > 0) colours.push(main)
    })
  })
  expect(`${mesh.material.vertexShader}${mesh.material.fragmentShader}`).not.toContain('sampler')
  if (all !== systems) return
  // The nine of them, by their colour already: far enough from each other, as an eye sees them.
  expect(colours).toHaveLength(9)
  const seen = colours.map((colour) => { const { r, g, b } = colour.clone().convertLinearToSRGB(); return [r, g, b] as const })
  seen.forEach((one, i) => seen.slice(0, i).forEach((other) => expect(Math.hypot(one[0] - other[0], one[1] - other[1], one[2] - other[2])).toBeGreaterThan(0.12)))
})
it('makes nothing when the system changes, and gives all back at the end', () => {
  const planets = knowing(systems)
  const drift = new Drift()
  const worn = systems.map((system, at) => { drift.follow(at, skyOf(system, below), false); planets.show(drift, 0.001); return planets.mesh.geometry })
  drift.follow(9, skyOf(first, below), false)
  planets.show(drift, 0.001)
  expect(planets.mesh.geometry).toBe(worn[0])
  expect(worn[1]).not.toBe(worn[0])
  let gone = 0
  for (const geometry of worn) geometry.addEventListener('dispose', () => { gone++ })
  planets.dispose()
  expect(gone).toBe(2)
})
it('makes nothing for the same systems sent again, and all of them for others', () => {
  const planets = knowing(systems)
  const drift = new Drift()
  const shown = (tick: number) => { drift.follow(tick, skyOf(second, below), false); planets.show(drift, 0.001); return planets.mesh.geometry }
  const worn = shown(1)
  planets.know(systems)
  planets.know(knownOf(SAMPLE)) // a page that comes back gets them again
  expect(shown(2)).toBe(worn)
  let gone = 0
  worn.addEventListener('dispose', () => { gone++ })
  planets.know(knownOf(SAMPLE.replace('#b3473c', '#00ff00'))) // the server started with another file
  expect(gone).toBe(1)
  const cloud = shown(3).getAttribute('cloud')
  expect([cloud.getX(1), cloud.getY(1), cloud.getZ(1)]).toEqual([0, 1, 0])
})
it('shows nothing before it knows the system', () => {
  const planets = new Planets()
  const drift = new Drift()
  drift.follow(1, skyOf(first, below), false)
  planets.show(drift, 0.001)
  expect(planets.mesh.visible).toBe(false)
  planets.know(systems)
  planets.show(drift, 0.001)
  expect(planets.mesh.visible).toBe(true)
})
it('shows them where they are, never smaller than a bright star, and never changes their buffers', () => {
  const planets = knowing(systems)
  const drift = new Drift()
  drift.follow(1, skyOf(first, below), false)
  planets.show(drift, 0.001)
  const attribute = planets.mesh.geometry.getAttribute('at') as InterleavedBufferAttribute
  const { array } = attribute.data
  planets.show(drift, 0.001)
  expect(attribute.data.array).toBe(array)
  expect([attribute.getX(3), attribute.getY(3), attribute.getZ(3)]).toEqual([0, -1, 0])
  expect(array[3 * NUMBERS + 6]).toBeCloseTo(0.08)
  expect(planets.mesh.material.uniforms.smallest?.value).toBeCloseTo(0.001 * SMALLEST)
  expect(planets.mesh.material.vertexShader).toContain('max(size.x, smallest)')
})

// The place the server gives it as the ark comes, before it goes down to its orbit: 25 degrees under the horizon, right on the left of the bow (application/sky.go).
it.each([[1920, 1080], [1920, 940], [1400, 850], [2560, 1080], [1366, 768]])('shows the planet reached whole and clear of the ship, which is between the band and the bar, in the view of the opening on a wide screen, %d by %d', (width, height) => {
  const plan = readFileSync(new URL('../../../internal/domain/deck.go', import.meta.url), 'utf8')
  const rows = [...plan.matchAll(/^\t\t"(.*)",$/gm)].map(([, row = '']) => row)
  expect(rows).toHaveLength(48)
  const hull = hullGeometry({ width: 80, depth: 48, rows, things: [] }, () => new Color()).getAttribute('position')
  // As they are in a browser: the band, the button of the voyage, the bar and the buttons of the view.
  const rect = (left: number, top: number, wide: number, high: number): Rect => ({ left, top, right: left + wide, bottom: top + high })
  const [band, voyage, bar] = [rect(0, 0, width, 58), rect(width / 2 - 145, 0, 290, 72), rect(width / 2 - 224, height - 108, 448, 88)]
  const camera = new PerspectiveCamera()
  aim(camera, frameOpening(20, 12, shapeOf(hull.array), { width, height }, roomIn({ width, height }, [band, voyage, bar])), width / height)
  camera.updateMatrixWorld()
  const [under, around, radius] = [(25 * Math.PI) / 180, -Math.PI / 2, Math.asin(1 / 12)]
  const way = new Vector3(Math.cos(under) * Math.cos(around), -Math.sin(under), Math.cos(under) * Math.sin(around))
  const aside = new Vector3(0, 1, 0).cross(way).normalize()
  const over = new Vector3().crossVectors(way, aside)
  const onScreen = (point: Vector3) => { const { x, y } = point.project(camera); return { x: ((x + 1) * width) / 2, y: ((1 - y) * height) / 2 } }
  const edge = Array.from({ length: 48 }, (_, i) => {
    const angle = (i / 24) * Math.PI
    return onScreen(way.clone().multiplyScalar(Math.cos(radius)).addScaledVector(aside, Math.sin(radius) * Math.cos(angle)).addScaledVector(over, Math.sin(radius) * Math.sin(angle)).add(camera.position))
  })
  const view = rect(width - 230, height - 78, 210, 58)
  for (const { x, y } of edge) {
    expect(x > 0 && x < width && y > 0 && y < height, `${x}, ${y}`).toBe(true)
    for (const { left, top, right, bottom } of [band, voyage, bar, view]) expect(x < left || x > right || y < top || y > bottom, `${x}, ${y}`).toBe(true)
  }
  const centre = onScreen(way.clone().add(camera.position))
  expect(centre.x > width / 2 && centre.y < height / 2, `${centre.x}, ${centre.y}`).toBe(true) // at the upper right
  const largest = Math.max(...edge.map(({ x, y }) => Math.hypot(x - centre.x, y - centre.y)))
  let [closest, highest, lowest] = [Infinity, Infinity, 0]
  const point = new Vector3()
  for (let i = 0; i < hull.count; i++) {
    const { x, y } = onScreen(point.fromBufferAttribute(hull, i))
    closest = Math.min(closest, Math.hypot(x - centre.x, y - centre.y))
    highest = Math.min(highest, y)
    lowest = Math.max(lowest, y)
    expect(x > 0 && x < width, `${x}`).toBe(true)
  }
  expect([highest > voyage.bottom, lowest < bar.top], `${highest} to ${lowest}`).toEqual([true, true])
  expect(closest - largest).toBeGreaterThan(40)
})
