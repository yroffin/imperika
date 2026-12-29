import { readdirSync, readFileSync, statSync } from 'node:fs'
import { Color, Points } from 'three'
import { expect, it, vi } from 'vitest'
import { SAMPLE } from '../api/systems.test.data'
import { bringSky, readSky, starry } from './sky'

type Three = [number, number, number]
interface Star { name: string; hip: string; place: Three; absolute: number; colour: number | null }
interface Seen { name: string; direction: Three; magnitude: number; colour: number | null }
interface SkySystem { id: string; ark: Three; turned: number; hip: string | null; sun: boolean; made: unknown }
interface Script {
  SUN: Three
  systemsOf(file: string): SkySystem[]
  wrongIn(systems: SkySystem[], made: Record<string, unknown>, files: string[]): string[]
  skyOf(system: SkySystem, stars: Star[]): Seen[]
  FAINTEST: number
  readCatalogue(csv: string): Star[]
  seenFrom(place: Three, stars: Star[]): Seen[]
  aboard(direction: Three, system: SkySystem): Three
  tintOf(colour: number | null): number
  pack(stars: Seen[], system: SkySystem): Uint8Array
  verify(file: Uint8Array): void
}
// By its address, for TypeScript not to look for it: the image is built without assets/.
const script = await import(/* @vite-ignore */ new URL('../../../assets/sky/make.mjs', import.meta.url).href) as Script

// A few rows of the HYG Database (see CREDITS.md), with the columns used.
const EXCERPT = `hip,proper,dist,absmag,ci,x,y,z
,Sol,0.0,4.85,0.656,0.000005,0.0,0.0
32349,Sirius,2.6371,1.454,0.009,-0.494323,2.476731,-0.758485
30438,Canopus,94.7867,-5.504,0.164,-5.992679,57.132034,-75.396105
69673,Arcturus,11.2575,-0.307,1.239,-8.823448,-5.932531,3.698938
91262,Vega,7.6787,0.604,-0.001,0.960565,-5.908009,4.809731
24436,Rigel,264.5503,-6.933,-0.03,51.601106,256.709905,-37.740051
27989,Betelgeuse,152.6718,-5.469,1.5,3.189296,151.364387,19.682142
26727,Alnitak,225.7336,-5.028,-0.199,18.918488,224.809409,-7.651875
26311,Alnilam,606.0606,-7.223,-0.184,62.775122,602.66691,-12.712683
25930,Mintaka,212.3142,-4.385,-0.175,25.868117,210.729667,-1.108306
0,,100000.0,-11.2,1.128,92324.548321,67.196978,-38421.000273
75181,,14.8126,4.797,0.639,-6.271902,-7.595081,-11.06222`
const stars = script.readCatalogue(EXCERPT)
const named = (seen: Seen[], name: string) => {
  const found = seen.find((one) => one.name === name)
  if (!found) throw new Error(`no ${name}`)
  return found
}
const dot = (a: Three, b: Three) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2]
const cross = (a: Three, b: Three): Three => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]]
const degrees = (a: Three, b: Three) => (Math.acos(Math.min(1, dot(a, b))) * 180) / Math.PI
const belt = ['Alnitak', 'Alnilam', 'Mintaka'] as const

// The two of the tests, whose place and light are known, and all those of the game, which may change.
const samples = script.systemsOf(SAMPLE)
const [first, second] = samples as [SkySystem, SkySystem]
const systems = script.systemsOf(readFileSync(new URL('../../../config/systems.yaml', import.meta.url), 'utf8'))
const open = (name: string) => {
  const read = readFileSync(new URL(name, import.meta.url))
  return read.buffer.slice(read.byteOffset, read.byteOffset + read.byteLength) as ArrayBuffer
}
const file = open(`skies/${systems[0]?.id}.bin`)

it('sees Sirius as the brightest star from the Sun, and the belt of Orion almost in line', () => {
  const seen = script.seenFrom(script.SUN, stars)
  expect(seen[0]?.name).toBe('Sirius')
  expect(seen[0]?.magnitude).toBeCloseTo(-1.44, 1)
  const [one, middle, other] = belt.map((name) => named(seen, name).direction) as [Three, Three, Three]
  expect(degrees(one, other)).toBeGreaterThan(2)
  expect(degrees(one, middle) + degrees(middle, other) - degrees(one, other)).toBeLessThan(0.05)
})
// As the NASA Exoplanet Archive gives them, in degrees and parsecs.
it.each([['hd110067', 189.8396, 20.0278, 32.1585], ['hd136352', 230.4401, -48.3188, 14.682]])('puts the ark at %s', (name, ascension, declination, parsecs) => {
  const [x, y, z] = samples.find(({ id }) => id === name)?.ark ?? [0, 0, 0]
  expect(Math.hypot(x, y, z)).toBeCloseTo(parsecs, 6)
  expect((Math.atan2(y, x) * 180) / Math.PI + 360).toBeCloseTo(ascension, 3)
  expect((Math.asin(z / parsecs) * 180) / Math.PI).toBeCloseTo(declination, 3)
})
it('sees the Sun from HD 136352 only, as a faint star', () => {
  const names = script.skyOf(first, stars).map(({ name }) => name)
  expect(names).toContain('Rigel')
  expect(names).not.toContain('Sol')
  expect(named(script.skyOf(second, stars), 'Sol').magnitude).toBeCloseTo(5.7, 1)
  expect(() => script.skyOf({ ...first, sun: true }, stars)).toThrow('the Sun cannot be seen')
  expect(() => script.skyOf({ ...second, sun: false }, stars)).toThrow('the Sun can be seen')
})
it('leaves out the star of the system by its number, and says when it is not there', () => {
  expect(script.seenFrom(second.ark, stars)[0]?.magnitude).toBeLessThan(-4) // a dazzling false star
  expect(script.skyOf(second, stars)).toHaveLength(script.seenFrom(second.ark, stars).length - 1)
  expect(script.skyOf(second, stars)[0]?.magnitude).toBeGreaterThan(-2)
  expect(() => script.skyOf(second, stars.filter(({ hip }) => hip !== '75181'))).toThrow('HIP 75181')
})
it('leaves out a star without a known distance', () => {
  expect(EXCERPT.trim().split('\n')).toHaveLength(stars.length + 2)
  expect(stars.every(({ place }) => Math.hypot(...place) < 100_000)).toBe(true)
})
it('refuses another catalogue', () => {
  expect(() => script.verify(new TextEncoder().encode(EXCERPT))).toThrow('not the catalogue')
})
it.each(systems)('turns the sky of $id with the ark, without a mirror', (system) => {
  const [a, b, c] = ['Rigel', 'Betelgeuse', 'Canopus'].map((name) => named(script.seenFrom(system.ark, stars.map((star) => ({ ...star, absolute: -20 }))), name).direction) as [Three, Three, Three]
  const [d, e, f] = [a, b, c].map((way) => script.aboard(way, system)) as [Three, Three, Three]
  expect(degrees(d, e)).toBeCloseTo(degrees(a, b), 5)
  expect(dot(cross(d, e), f)).toBeCloseTo(dot(cross(a, b), c), 5)
})
it.each(systems)('has the Sun in the plane of the orbits of $id, along x', (system) => {
  const sun = script.aboard(system.ark.map((one) => -one / Math.hypot(...system.ark)) as Three, system)
  expect(sun[0]).toBeCloseTo(1, 9)
  expect(sun[1]).toBeCloseTo(0, 9)
})
it('has a sky for each system of the game, made with the values of its file', () => {
  const made = JSON.parse(readFileSync(new URL('skies.json', import.meta.url), 'utf8')) as Record<string, unknown>
  expect(script.wrongIn(systems, made, readdirSync(new URL('skies/', import.meta.url)))).toEqual([])
  expect(Object.keys(made)).toEqual(systems.map(({ id }) => id))
})
it('says to run the script for a sky that is missing, made with other values, or of no system', () => {
  const made = Object.fromEntries(samples.map((system) => [system.id, system.made]))
  const files = ['hd110067.bin', 'hd136352.bin']
  expect(script.wrongIn(samples, made, files)).toEqual([])
  const third = script.systemsOf(`${SAMPLE.trimEnd()}\n  - { id: tertia, star: { parsecs: 20 }, sky: { ascension: 10, declination: 20, turned: 30, hip: null, sun: true } }\n`)
  expect(script.wrongIn(third, made, files)).toEqual(['tertia has no sky: run `node assets/sky/make.mjs`'])
  for (const [was, now] of [['turned: 300', 'turned: 301'], ['declination: 20.0', 'declination: 21.0'], ['ascension: 189', 'ascension: 188'], ['parsecs: 32.1585', 'parsecs: 32.2'], ['hip: null, sun: false', 'hip: 5, sun: false']] as const) {
    const changed = SAMPLE.replace(was, now)
    expect(changed).not.toBe(SAMPLE)
    expect(script.wrongIn(script.systemsOf(changed), made, files)).toEqual(['the sky of hd110067 was made with other values: run `node assets/sky/make.mjs`'])
  }
  expect(script.wrongIn(script.systemsOf(SAMPLE.replace('color: "#ffdcb0"', 'color: "#000000"')), made, files)).toEqual([]) // the sky has nothing to do with it
  expect(script.wrongIn(samples.slice(0, 1), made, files)).toEqual(['hd136352.bin is the sky of no system: run `node assets/sky/make.mjs`'])
})
it('goes from blue to orange, white when the tint is unknown', () => {
  expect([-0.4, 0.4, 2.5, null].map(script.tintOf)).toEqual([0, 0.5, 1, 0.5])
  expect(script.tintOf(1)).toBeGreaterThan(script.tintOf(0.6))
})
it.each(systems)('holds in the file of $id the stars a naked eye sees, in less than 150 KB', (system) => {
  expect(statSync(new URL(`skies/${system.id}.bin`, import.meta.url)).size).toBeLessThan(150_000)
  const sky = readSky(open(`skies/${system.id}.bin`))
  const [position, light, tint] = ['position', 'light', 'tint'].map((name) => sky.getAttribute(name)) as [ReturnType<typeof sky.getAttribute>, ReturnType<typeof sky.getAttribute>, ReturnType<typeof sky.getAttribute>]
  expect(position.count).toBeGreaterThan(samples.some(({ id }) => id === system.id) ? 8000 : 0)
  const seen = script.seenFrom(system.ark, stars.filter(({ hip }) => system.hip === null || hip !== system.hip))
  const packed = readSky(new Uint8Array(script.pack(seen, system)).buffer)
  // The known stars are in it, as the script makes them today: the file is not an old one.
  seen.forEach((_, i) => {
    const near = Array.from({ length: position.count }, (_, k) => k).filter((k) =>
      ['getX', 'getY', 'getZ'].every((axis) => position[axis as 'getX'](k) === packed.getAttribute('position')[axis as 'getX'](i))
      && light.getX(k) === packed.getAttribute('light').getX(i) && tint.getX(k) === packed.getAttribute('tint').getX(i))
    expect(near).toHaveLength(1)
  })
  for (let k = 0; k < position.count; k += 97) expect(Math.hypot(position.getX(k), position.getY(k), position.getZ(k))).toBeCloseTo(1, 3)
  for (let k = 1; k < light.count; k++) expect(light.getX(k)).toBeLessThanOrEqual(light.getX(k - 1)) // the brightest first
})
it('is one draw call in the colours of the theme, where light makes a star larger and brighter', () => {
  const asked: string[] = []
  const sky = starry(readSky(file), (name) => { asked.push(name); return new Color() })
  expect(sky).toBeInstanceOf(Points)
  expect(sky.children).toHaveLength(0)
  expect(asked).toEqual(['star-blue', 'star-white', 'star-orange'])
  const theme = readFileSync(new URL('../theme.css', import.meta.url), 'utf8')
  for (const name of asked) expect(theme).toContain(`--color-${name}:`)
  expect(sky.material.vertexShader).toMatch(/gl_PointSize = [^;]*\+[^;]*light/)
  expect(sky.material.vertexShader).toMatch(/vColour = vec4\([^;]*\+[^;]*light/)
  expect(Object.keys(sky.material.uniforms)).toEqual(['ratio', 'seen', 'blue', 'white', 'orange']) // no time: it never moves by itself
})
it('refuses a file that is missing, cut or something else', async () => {
  expect(() => readSky(new TextEncoder().encode('<!doctype html>').buffer as ArrayBuffer)).toThrow('not a file of stars')
  expect(() => readSky(file.slice(0, 1000))).toThrow('cut')
  vi.stubGlobal('fetch', async () => new Response('', { status: 503 }))
  await expect(bringSky('/sky.bin', () => new Color(), new AbortController().signal)).rejects.toThrow('503')
  vi.stubGlobal('fetch', async () => new Response(file))
  expect((await bringSky('/sky.bin', () => new Color(), new AbortController().signal)).geometry.getAttribute('position').count).toBe(readSky(file).getAttribute('position').count)
  vi.unstubAllGlobals()
})
