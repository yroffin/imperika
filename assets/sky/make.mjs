// Makes web/src/render/skies/, the stars seen from the ark in each system (ADR 0022, ADR 0038). See README.md beside.
import { createHash } from 'node:crypto'
import { mkdirSync, readdirSync, readFileSync, unlinkSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { pathToFileURL } from 'node:url'
import { isDeepStrictEqual } from 'node:util'

const { parse } = createRequire(new URL('../../web/package.json', import.meta.url))('yaml') // there after `make setup`

const CONFIG = new URL('../../config/systems.yaml', import.meta.url)
/** One file for each system, named by its id, and nothing else: all that is there is under the licence of the catalogue. */
const SKIES = new URL('../../web/src/render/skies/', import.meta.url)
/** The values that each was made with: see sky.test.ts. */
const MADE = new URL('../../web/src/render/skies.json', import.meta.url)

const CATALOGUE = 'https://raw.githubusercontent.com/astronexus/HYG-Database/c7f7f883fe678cc7680169a50ccd7dcc49b060ce/hyg/CURRENT/hygdata_v41.csv'
const SHA_256 = 'd9f69fd86bbf90a4e4d52b4c5c53eacfa6dfc0bfdef85bfd94f095e0bebe4ebd'

/** Places are in parsecs from the Sun, on the axes of the catalogue: x and y on the equator of the Earth, z to its north. */
export const SUN = [0, 0, 0]
const place = (right, up, parsecs) => {
  const [ascension, declination] = [right, up].map((degrees) => (degrees * Math.PI) / 180)
  return [Math.cos(declination) * Math.cos(ascension), Math.cos(declination) * Math.sin(ascension), Math.sin(declination)].map((one) => one * parsecs)
}

/** The systems the ark may be in, as config/systems.yaml has them (ADR 0038): their id, the place of their star, and `made`, all the values that
 * their sky is made with, kept beside the skies.
 * - The Sun is in the plane of the orbits, which is the one of the deck. How that plane is turned around it is not known: `turned`, in degrees,
 *   is ours to choose. The view of the opening looks down, so the best of the sky is under the ship: by eye for the first, the most light for the second.
 * - `hip` is the number of its star in the catalogue, null when it is not there. Its distance differs a little: it would be a dazzling false star.
 * - `sun` tells whether the Sun must be seen from there. */
export function systemsOf(file) {
  return parse(file).systems.map(({ id, star: { parsecs }, sky: { ascension, declination, turned, hip, sun } }) => ({
    id, ark: place(ascension, declination, parsecs), turned, hip: hip === null ? null : String(hip), sun, made: { parsecs, ascension, declination, turned, hip, sun },
  }))
}

/** What is wrong with the skies there are: one for each system, made with the values that its file has now, and no other. */
export function wrongIn(systems, made, files) {
  const again = 'run `node assets/sky/make.mjs`'
  return [
    ...systems.filter(({ id }) => !files.includes(`${id}.bin`)).map(({ id }) => `${id} has no sky: ${again}`),
    ...systems.filter((system) => files.includes(`${system.id}.bin`) && !isDeepStrictEqual(made[system.id], system.made)).map(({ id }) => `the sky of ${id} was made with other values: ${again}`),
    ...files.filter((file) => !systems.some(({ id }) => file === `${id}.bin`)).map((file) => `${file} is the sky of no system: ${again}`),
  ]
}

/** What a naked eye sees. Magnitudes go down as stars get brighter. */
export const FAINTEST = 6.5
const BRIGHTEST = -1.5
const NO_DISTANCE = 100_000

/** Tints of the catalogue (B-V): the bluest, white, and the most orange. */
const [BLUE, WHITE, ORANGE] = [-0.3, 0.4, 1.8]

const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2]
const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]]
const unit = (a) => a.map((one) => one / Math.hypot(...a))
const clamp = (value, low, high) => Math.min(Math.max(value, low), high)

/** The rows of the catalogue whose distance is known. */
export function readCatalogue(csv) {
  const [head, ...lines] = csv.trim().split('\n').map((line) => line.trim().split(',').map((cell) => cell.replaceAll('"', '')))
  const column = (name) => {
    const at = head.indexOf(name)
    if (at < 0) throw new Error(`The catalogue has no column ${name}`)
    return at
  }
  const [hip, x, y, z, absmag, ci, dist, proper] = ['hip', 'x', 'y', 'z', 'absmag', 'ci', 'dist', 'proper'].map(column)
  return lines.filter((cells) => Number(cells[dist]) < NO_DISTANCE).map((cells) => ({
    name: cells[proper],
    hip: cells[hip],
    place: [Number(cells[x]), Number(cells[y]), Number(cells[z])],
    absolute: Number(cells[absmag]),
    colour: cells[ci] === '' ? null : Number(cells[ci]),
  }))
}

/** The stars a naked eye sees from a place, the brightest first, with their direction from there. */
export function seenFrom(place, stars) {
  return stars.flatMap(({ name, place: at, absolute, colour }) => {
    const way = at.map((one, i) => one - place[i])
    const distance = Math.hypot(...way)
    if (distance < 0.001) return [] // the Sun, seen from itself
    const magnitude = absolute + 5 * Math.log10(distance / 10)
    return magnitude < FAINTEST ? [{ name, direction: unit(way), magnitude, colour }] : []
  }).sort((a, b) => a.magnitude - b.magnitude)
}

/** The same from a system, without its own star. */
export function skyOf({ id, ark, hip, sun }, stars) {
  if (hip !== null && !stars.some((star) => star.hip === hip)) throw new Error(`The star of ${id} is not in the catalogue: HIP ${hip}`)
  const seen = seenFrom(ark, stars.filter((star) => hip === null || star.hip !== hip))
  if (seen.some((star) => star.name === 'Sol') !== sun) throw new Error(`From ${id}, the Sun ${sun ? 'cannot' : 'can'} be seen`)
  return seen
}

/** A direction of the catalogue on the axes of a system: x to the Sun, y up from the orbits. A turn, never a mirror. The page
 * turns them with the bow. */
export function aboard(direction, { ark, turned }) {
  const sun = unit(ark.map((one) => -one))
  const side = unit(cross(sun, [0, 0, 1]))
  const other = cross(sun, side)
  const [cos, sin] = [Math.cos((turned * Math.PI) / 180), Math.sin((turned * Math.PI) / 180)]
  const up = side.map((one, i) => one * cos + other[i] * sin)
  return [dot(direction, sun), dot(direction, up), dot(direction, cross(sun, up))]
}

/** From 0, blue, to 1, orange. White is in the middle, and for the stars whose tint is unknown. */
export function tintOf(colour) {
  if (colour === null) return 0.5
  return colour < WHITE ? 0.5 * clamp((colour - BLUE) / (WHITE - BLUE), 0, 1) : 0.5 + 0.5 * clamp((colour - WHITE) / (ORANGE - WHITE), 0, 1)
}

/** The file, little-endian: "STAR", how many, then all the directions (3 x 16 bits), all the lights and all the tints (8 bits). */
export function pack(stars, system) {
  const count = stars.length
  const file = Buffer.alloc(8 + 8 * count)
  file.write('STAR', 'latin1')
  file.writeUInt32LE(count, 4)
  stars.forEach(({ direction, magnitude, colour }, i) => {
    aboard(direction, system).forEach((one, axis) => file.writeInt16LE(Math.round(one * 32767), 8 + 6 * i + 2 * axis))
    file.writeUInt8(Math.round(255 * clamp((FAINTEST - magnitude) / (FAINTEST - BRIGHTEST), 0, 1)), 8 + 6 * count + i)
    file.writeUInt8(Math.round(255 * tintOf(colour)), 8 + 7 * count + i)
  })
  return file
}

/** Refuses any other file than the one of the ADR. */
export function verify(file) {
  const found = createHash('sha256').update(file).digest('hex')
  if (found !== SHA_256) throw new Error(`This is not the catalogue expected: its SHA-256 is ${found}`)
}

async function download() {
  const answer = await fetch(CATALOGUE)
  if (!answer.ok) throw new Error(`The catalogue did not come: ${answer.status}`)
  return Buffer.from(await answer.arrayBuffer())
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const catalogue = process.argv[2] ? readFileSync(process.argv[2]) : await download()
  verify(catalogue)
  const stars = readCatalogue(catalogue.toString('utf8'))
  const [brightest] = seenFrom(SUN, stars)
  if (brightest?.name !== 'Sirius') throw new Error(`From the Sun, the brightest star is ${brightest?.name}, and not Sirius`)
  const systems = systemsOf(readFileSync(CONFIG, 'utf8'))
  // All of them before the first is written: a mistake leaves the skies as they were.
  const skies = systems.map((system) => {
    const seen = skyOf(system, stars)
    return { ...system, count: seen.length, file: pack(seen, system) }
  })
  mkdirSync(SKIES, { recursive: true })
  for (const { id, count, file } of skies) {
    writeFileSync(new URL(`${id}.bin`, SKIES), file)
    console.log(`${id}: ${count} stars, ${file.length} bytes`)
  }
  for (const old of readdirSync(SKIES).filter((name) => name.endsWith('.bin') && !skies.some(({ id }) => name === `${id}.bin`))) {
    unlinkSync(new URL(old, SKIES))
    console.log(`${old} is gone: no system has this id any more`)
  }
  writeFileSync(MADE, `${JSON.stringify(Object.fromEntries(systems.map(({ id, made }) => [id, made])), null, 2)}\n`)
}
