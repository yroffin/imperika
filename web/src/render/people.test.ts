import { readFileSync } from 'node:fs'
import { Color, DataUtils, MeshStandardMaterial, PerspectiveCamera, ShaderLib, Texture, type WebGLProgramParametersWithUniforms, type WebGLRenderer } from 'three'
import { expect, it, vi } from 'vitest'
import type { SeenPerson } from '../api/contract'
import { keyOf, SUITS } from '../api/crew'
import { CrewMesh } from './crew-mesh'
import { bringPeople, HAIRCUT_OF, HAIRS, HUMAN, insist, readPeople, seenAs, seenFrom, SKINS, TONE } from './people'
import { Portrait } from './portrait'
import { TWO_STEPS } from './walk'

const theme = readFileSync(new URL('../theme.css', import.meta.url), 'utf8')
const inTheme = (name: string) => new Color(theme.match(new RegExp(`--color-${name}: (#[0-9a-f]{6})`))?.[1] ?? `no ${name}`)
vi.mock('./palette', () => ({ themeColour: (name: string) => inTheme(name) }))

const read = readFileSync(new URL('crew.glb', import.meta.url))
const file = read.buffer.slice(read.byteOffset, read.byteOffset + read.byteLength) as ArrayBuffer
const people = readPeople(file)
const json = JSON.parse(new TextDecoder().decode(new Uint8Array(file, 20, new DataView(file).getUint32(12, true)))) as { asset: { extras: { haircuts: number[] } } }
/** The rows of the rest, the first one again at the end. */
const rests = Array.from({ length: people.resting + 1 }, (_, i) => people.steps + 1 + i)
const attribute = (who: number, name: string) => {
  const found = people.bodies[who]?.getAttribute(name)
  if (!found) throw new Error(`no ${name}`)
  return found
}
const everyone = people.bodies.map((_, who) => who)
const points = Array.from({ length: attribute(0, 'position').count }, (_, i) => i)

/** Where a point is at a moment, in tiles: what the shader does. */
function placed(who: number, point: number, moment: number): [number, number, number] {
  const [at, joints, weights] = [attribute(who, 'position'), attribute(who, 'joints'), attribute(who, 'weights')]
  const whole = [at.getX(point), at.getY(point), at.getZ(point), 1]
  const out: [number, number, number] = [0, 0, 0]
  for (let i = 0; i < 4; i++)
    for (let row = 0; row < 3; row++)
      for (let k = 0; k < 4; k++) {
        const bone = moment * people.bones.length + joints.getComponent(point, i)
        out[row] = (out[row] ?? 0) + weights.getComponent(point, i) * DataUtils.fromHalfFloat(people.moves[who]?.[bone * 12 + row * 4 + k] ?? NaN) * (whole[k] ?? 0)
      }
  return out
}

it('gives the 12 humans aboard 12 looks, always the same, and to 60 a body, a skin and a hair that exist', () => {
  const crew = Array.from({ length: SUITS }, (_, place) => JSON.stringify(seenAs(place)))
  expect(new Set(crew).size).toBe(SUITS)
  expect(json.asset.extras.haircuts).toEqual([...HAIRCUT_OF])
  for (let place = 0; place < 60; place++) {
    const look = seenAs(place)
    expect(seenAs(place)).toEqual(look)
    expect(HAIRCUT_OF[look.haircut]).toBe(look.body)
    expect(look.skin >= 1 && look.skin <= SKINS && look.hair >= 1 && look.hair <= HAIRS).toBe(true)
  }
  expect(people.bodies).toHaveLength(4)
  expect(people.hairs).toHaveLength(HAIRCUT_OF.length)
})
it('has suits that can be told apart, and none that is lost on the ivory of the cloth', () => {
  const seen = (name: string) => { // evenly spaced for the eye: Oklab
    const { r, g, b } = inTheme(name)
    const [l, m, s] = [[0.4122, 0.5363, 0.0515], [0.2119, 0.6807, 0.1074], [0.0883, 0.2817, 0.63]].map(([x = 0, y = 0, z = 0]) => Math.cbrt(x * r + y * g + z * b)) as [number, number, number]
    return [0.2105 * l + 0.7936 * m - 0.0041 * s, 1.978 * l - 2.4286 * m + 0.4506 * s, 0.0259 * l + 0.7828 * m - 0.8087 * s]
  }
  const colours = ['uniform', 'charcoal', ...Array.from({ length: SUITS }, (_, i) => `suit-${i + 1}`)]
  colours.forEach((one, i) => colours.slice(i + 1).forEach((other) => {
    const [a, b] = [seen(one), seen(other)]
    expect(Math.hypot(...a.map((value, k) => value - (b[k] ?? 0))), `${one} and ${other}`).toBeGreaterThan(0.08)
  }))
})
it('is about as tall as a human aboard, on the floor, and holds in a cell but for its hands', () => {
  people.hairs.forEach((hair, i) => {
    const at = hair.getAttribute('position')
    const top = Math.max(...Array.from({ length: at.count }, (_, k) => at.getY(k)))
    expect(Math.abs(top / HUMAN - 1), `haircut ${i}`).toBeLessThan(0.05)
  })
  for (const who of everyone) {
    for (const rest of rests.filter((_, i) => i % 6 === 0)) {
      const at = points.map((i) => placed(who, i, rest))
      expect(Math.min(...at.map(([, y]) => y))).toBeCloseTo(0, 2)
      expect(Math.max(...at.map(([x]) => Math.abs(x)))).toBeLessThan(0.18)
    }
  }
})
it('has 20 000 triangles at most each, 5 000 from afar, and weighs 3 MB at most in all', () => {
  const triangles = (one: (typeof people.bodies)[number] | undefined, afar: boolean) => {
    if (!one?.index) return NaN
    seenFrom(one, afar)
    const { start, count } = one.drawRange
    seenFrom(one, false)
    expect(count).toBeGreaterThan(0)
    expect(start + count).toBeLessThanOrEqual(one.index.count)
    return count / 3
  }
  HAIRCUT_OF.forEach((body, haircut) => {
    for (const [afar, most] of [[false, 20_000], [true, 5000]] as const)
      expect(triangles(people.bodies[body], afar) + triangles(people.hairs[haircut], afar)).toBeLessThanOrEqual(most)
  })
  expect(file.byteLength).toBeLessThan(3_000_000)
  expect(new Set(points.map((i) => attribute(0, 'tone').getX(i)))).toEqual(new Set(Object.values(TONE).filter((one) => one !== TONE.hair)))
})
it('has faces and clothes in common: only the shape is someone\'s own', () => {
  for (const who of everyone.slice(1)) {
    for (const name of ['uv', 'joints', 'weights', 'tone']) expect(attribute(who, name)).toBe(attribute(0, name))
    expect(attribute(who, 'position')).not.toBe(attribute(0, 'position'))
  }
})
it('does not slide on the floor: less than 5 cm for as long as a foot is on it, and it never goes under', () => {
  for (const who of everyone)
    for (const side of [-1, 1]) {
      const at = attribute(who, 'position')
      const toes = points.filter((i) => at.getX(i) * side > 0 && at.getY(i) < 0.004)
      expect(toes.length).toBeGreaterThan(5)
      for (const i of toes) {
        const path = Array.from({ length: people.steps }, (_, moment) => {
          const [, y, z] = placed(who, i, moment)
          // The other foot is half of two steps later: both are followed from the moment they land.
          return { y, z, moment: (moment + (side > 0 ? 0 : people.steps / 2)) % people.steps }
        })
        // On the floor from the end of the landing to the push of the toes, flat until the heel rises: assets/crew/walk.py.
        const down = path.filter(({ moment }) => moment >= 0.1 * people.steps && moment <= 0.54 * people.steps)
        for (const { y, moment } of down) if (moment <= 0.33 * people.steps) expect(Math.abs(y - at.getY(i))).toBeLessThan(0.001)
        const deck = down.map(({ z, moment }) => z + (moment / people.steps) * (TWO_STEPS / 4))
        expect(Math.max(...deck) - Math.min(...deck)).toBeLessThan(0.025)
        expect(Math.min(...path.map(({ y }) => y))).toBeGreaterThan(-0.003)
      }
    }
})
it('comes back to its first moment without a jump', () => {
  const size = people.bones.length * 12
  for (const moves of people.moves) {
    expect(moves).toHaveLength(size * (people.steps + people.resting + 2))
    const row = (moment: number) => moves.slice(moment * size, (moment + 1) * size)
    expect(row(people.steps)).toEqual(row(0))
    expect(row(rests.at(-1) ?? NaN)).toEqual(row(rests[0] ?? NaN))
  }
})
it('breathes and shifts its weight at rest, with its feet still', () => {
  for (const who of everyone) {
    const at = attribute(who, 'position')
    const moved = (i: number) => {
      const seen = rests.map((rest) => placed(who, i, rest))
      return Math.max(...[0, 1, 2].map((k) => Math.max(...seen.map((one) => one[k] ?? NaN)) - Math.min(...seen.map((one) => one[k] ?? NaN))))
    }
    const every = (from: number, to: number) => points.filter((i) => at.getY(i) >= from && at.getY(i) < to).filter((_, k) => k % 10 === 0).map(moved)
    expect(Math.max(...every(0, 0.02))).toBeLessThan(0.0025) // 5 mm
    const chest = Math.max(...every(0.55, 0.7))
    expect(chest).toBeGreaterThan(0.0015)
    expect(chest).toBeLessThan(0.05) // slow and small
  }
})
it('says so when the file is not one of ours', () => {
  expect(() => readPeople(new ArrayBuffer(64))).toThrow('not a glTF file')
})
it('is dressed by the shader of this version of Three.js', async () => {
  vi.stubGlobal('fetch', async () => new Response(file))
  vi.stubGlobal('createImageBitmap', async () => ({}))
  const clothed = await bringPeople('crew', new Texture(), inTheme, new AbortController().signal)
  const keys = [clothed.bodies[0], clothed.hairs[0]].map((part) => {
    const shader = { vertexShader: ShaderLib.standard.vertexShader, fragmentShader: ShaderLib.standard.fragmentShader, uniforms: {} } as WebGLProgramParametersWithUniforms
    part?.material.onBeforeCompile(shader, null as unknown as WebGLRenderer)
    expect(shader.vertexShader).toContain('transformed = carried;')
    expect(shader.fragmentShader).toContain('roughnessFactor = vShine.x;')
    return part?.material.customProgramCacheKey()
  })
  expect(new Set(keys).size).toBe(2) // a body is not drawn as hair
  clothed.dispose()
})

const human = (name: string, x: number): SeenPerson => ({ who: { name, robot: 0 }, doing: 'stays', room: 'engines', place: 'engines', since: { day: 1, hour: 0, minute: 0 }, at: { x, z: 0 }, walked: [], needs: null })
function deck(count: number) {
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
  const crew = new CrewMesh(new Texture())
  const parts = (many: typeof people.bodies) => many.map((geometry) => ({ geometry: geometry.clone(), material: new MeshStandardMaterial() }))
  const meshes = crew.wear({ bodies: parts(people.bodies), hairs: parts(people.hairs), dispose() {} })
  const humans = Array.from({ length: count }, (_, i) => human(`human ${i}`, 3 * i))
  crew.show(humans, null, true, 0.1)
  return { crew, meshes, humans }
}
it('shows each human once, as one of the people with their own haircut, skin and suit', () => {
  const { crew, meshes } = deck(12)
  expect(meshes.slice(0, 4).reduce((sum, mesh) => sum + mesh.count, 0)).toBe(12)
  expect(meshes.slice(4).reduce((sum, mesh) => sum + mesh.count, 0)).toBe(12)
  for (let place = 0; place < 12; place++) {
    const look = seenAs(place)
    const worn = crew.worn(place)
    expect(worn.map(({ mesh }) => meshes.indexOf(mesh))).toEqual([look.body, 4 + look.haircut])
    for (const { mesh, slot } of worn) {
      expect(mesh.instanceMatrix.getComponent(slot, 12)).toBeCloseTo((3 * place + 0.5) / 4) // where they are
      expect(mesh.instanceColor?.getX(slot)).toBeCloseTo(inTheme(`suit-${place + 1}`).r)
      expect(mesh.geometry.getAttribute('skinTone').getX(slot)).toBeCloseTo(inTheme(`skin-${look.skin}`).r)
      expect(mesh.geometry.getAttribute('hairTone').getX(slot)).toBeCloseTo(inTheme(`hair-${look.hair}`).r)
    }
  }
})
it('rests at a moment of their own, and stands still with reduced motion', () => {
  const { crew, humans } = deck(12)
  const rest = (place: number) => crew.worn(place).map(({ mesh, slot }) => mesh.geometry.getAttribute('stride').getZ(slot))
  const all = humans.map((_, place) => rest(place)[0])
  expect(new Set(all).size).toBe(12)
  humans.forEach((_, place) => expect(new Set(rest(place)).size).toBe(1)) // hair follows its body
  crew.show(humans, null, true, 1)
  expect(rest(0)[0]).not.toBe(all[0])
  crew.show(humans, null, false, 1)
  humans.forEach((_, place) => expect(rest(place)).toEqual([0, 0]))
})
it('has fewer triangles from afar, without hesitating at the edge, and all of them in the portrait', () => {
  const { crew, meshes } = deck(12)
  const camera = new PerspectiveCamera(35, 16 / 9, 0.1, 1000)
  camera.rotation.x = -Math.PI / 2
  const afar = (far: number) => {
    camera.position.set(4, far, 0)
    crew.detail(camera, 850)
    return meshes.map(({ geometry }) => geometry.drawRange.start > 0)
  }
  expect(afar(60)).not.toContain(false)
  expect(afar(4)).toContain(false)
  const near = afar(1)
  let changes = 0
  for (let far = 1, last = near; far < 40; far += 0.05) {
    const now = afar(far)
    afar(far - 0.1)
    expect(afar(far)).toEqual(now) // a small step back changes nothing
    if (String(now) !== String(last)) changes++
    last = now
  }
  expect(changes).toBeLessThanOrEqual(meshes.length)
  afar(60)
  camera.rotation.x = Math.PI / 2 // nobody is in sight: nobody needs details
  expect(afar(4)).not.toContain(false)
})
it('takes as many draw calls for 60 humans as for 12', () => {
  expect(deck(60).meshes).toHaveLength(deck(12).meshes.length)
})
it('shows in the portrait the one of the deck', () => {
  const { crew, meshes, humans } = deck(12)
  const box = { left: 0, bottom: 98, width: 98, height: 98 }
  const canvas = { getBoundingClientRect: () => box, clientWidth: 100, clientHeight: 100 } as HTMLCanvasElement
  const frame = { parentElement: null, getBoundingClientRect: () => box, addEventListener() {} } as unknown as HTMLElement
  const portrait = new Portrait(canvas, crew, () => {})
  portrait.wear(meshes)
  portrait.through(frame)
  const renderer = { setViewport() {}, setScissor() {}, setScissorTest() {}, clear() {}, render() {} } as unknown as WebGLRenderer
  humans.forEach(({ who }, place) => {
    crew.show(humans, keyOf(who), true, 0.1)
    portrait.draw(renderer, keyOf(who))
    const seen = portrait.scene.children.filter((one) => one.visible && 'isInstancedMesh' in one) as typeof meshes[number][]
    const worn = crew.worn(place)
    expect(seen.map(({ geometry }) => geometry.getAttribute('position'))).toEqual(worn.map(({ mesh }) => mesh.geometry.getAttribute('position')))
    seen.forEach((mesh, i) => {
      const { mesh: there, slot } = worn[i] ?? { mesh, slot: 0 }
      expect(mesh.instanceColor?.getX(0)).toBe(there.instanceColor?.getX(slot))
      for (const name of ['skinTone', 'hairTone', 'stride']) expect(mesh.geometry.getAttribute(name).getX(0)).toBe(there.geometry.getAttribute(name).getX(slot))
    })
  })
})
it('tries again until the people are there, waiting longer each time, and stops when the view closes', async () => {
  vi.useFakeTimers()
  const failed = vi.fn()
  const bring = vi.fn<() => Promise<string>>().mockRejectedValueOnce('one').mockRejectedValueOnce('two').mockResolvedValue('there')
  const came = insist(bring, failed, new AbortController().signal)
  await vi.advanceTimersByTimeAsync(999)
  expect(bring).toHaveBeenCalledTimes(1)
  await vi.advanceTimersByTimeAsync(1)
  expect(bring).toHaveBeenCalledTimes(2)
  await vi.advanceTimersByTimeAsync(2000)
  expect(await came).toBe('there')
  expect(failed).toHaveBeenCalledTimes(2)
  const closed = new AbortController()
  const never = vi.fn(async () => { throw new Error('no') })
  const nothing = insist(never, failed, closed.signal)
  await vi.advanceTimersByTimeAsync(10)
  closed.abort()
  await vi.advanceTimersByTimeAsync(60_000)
  expect(await nothing).toBeNull()
  expect(never).toHaveBeenCalledTimes(1)
  vi.useRealTimers()
})
