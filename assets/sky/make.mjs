// Makes web/src/render/sky*.bin, the stars seen from the ark in each system (ADR 0022). See README.md beside.
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { pathToFileURL } from 'node:url'

const CATALOGUE = 'https://raw.githubusercontent.com/astronexus/HYG-Database/c7f7f883fe678cc7680169a50ccd7dcc49b060ce/hyg/CURRENT/hygdata_v41.csv'
const SHA_256 = 'd9f69fd86bbf90a4e4d52b4c5c53eacfa6dfc0bfdef85bfd94f095e0bebe4ebd'

/** Places are in parsecs from the Sun, on the axes of the catalogue: x and y on the equator of the Earth, z to its north. */
export const SUN = [0, 0, 0]
const place = (hours, degrees, parsecs) => {
  const [ascension, declination] = [(hours * Math.PI) / 12, (degrees * Math.PI) / 180]
  return [Math.cos(declination) * Math.cos(ascension), Math.cos(declination) * Math.sin(ascension), Math.sin(declination)].map((one) => one * parsecs)
}

/** The systems the ark may be in (ADR 0027): the file of each, the place of its star, by its right ascension, declination and distance,
 * and what the catalogue has there.
 * - The Sun is in the plane of the orbits, which is the one of the deck. How that plane is turned around it is not known: `turned`, in degrees,
 *   is ours to choose. The view of the opening looks down, so the best of the sky is under the ship: by eye for the first, the most light for the second.
 * - `hip` is the number of its star in the catalogue, null when it is not there. Its distance differs a little: it would be a dazzling false star.
 * - `sun` tells whether the Sun must be seen from there. */
export const SYSTEMS = [
  { name: 'hd110067', file: 'sky.bin', ark: place(12 + 39 / 60 + 21.504 / 3600, 20 + 1 / 60 + 40.04 / 3600, 32.1585), turned: 300, hip: null, sun: false },
  { name: 'hd136352', file: 'sky-hd136352.bin', ark: place(15 + 21 / 60 + 45.63 / 3600, -(48 + 19 / 60 + 7.74 / 3600), 14.682), turned: 320, hip: '75181', sun: true },
]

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
export function skyOf({ name, ark, hip, sun }, stars) {
  if (hip !== null && !stars.some((star) => star.hip === hip)) throw new Error(`The star of ${name} is not in the catalogue: HIP ${hip}`)
  const seen = seenFrom(ark, stars.filter((star) => hip === null || star.hip !== hip))
  if (seen.some((star) => star.name === 'Sol') !== sun) throw new Error(`From ${name}, the Sun ${sun ? 'cannot' : 'can'} be seen`)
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
  for (const system of SYSTEMS) {
    const seen = skyOf(system, stars)
    const file = pack(seen, system)
    writeFileSync(new URL(`../../web/src/render/${system.file}`, import.meta.url), file)
    console.log(`${system.name}: ${seen.length} stars, ${file.length} bytes`)
  }
}
