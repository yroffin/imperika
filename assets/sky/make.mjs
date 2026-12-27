// Makes web/src/render/sky.bin, the stars seen from the ark (ADR 0022). See README.md beside.
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { pathToFileURL } from 'node:url'

const CATALOGUE = 'https://raw.githubusercontent.com/astronexus/HYG-Database/c7f7f883fe678cc7680169a50ccd7dcc49b060ce/hyg/CURRENT/hygdata_v41.csv'
const SHA_256 = 'd9f69fd86bbf90a4e4d52b4c5c53eacfa6dfc0bfdef85bfd94f095e0bebe4ebd'

/** Places are in parsecs from the Sun, on the axes of the catalogue: x and y on the equator of the Earth, z to its north. */
export const SUN = [0, 0, 0]
/** Where the ark is: the star HD 110067 (ADR 0023), by its right ascension, declination and distance. */
const ASCENSION = ((12 + 39 / 60 + 21.504 / 3600) * Math.PI) / 12
const DECLINATION = ((20 + 1 / 60 + 40.04 / 3600) * Math.PI) / 180
const PARSECS = 32.1585
export const ARK = [Math.cos(DECLINATION) * Math.cos(ASCENSION), Math.cos(DECLINATION) * Math.sin(ASCENSION), Math.sin(DECLINATION)].map((one) => one * PARSECS)

/** The Sun is in the plane of the orbits, which is the one of the deck. How that plane is turned around it is not known: in
 * degrees, chosen by eye. The view of the opening looks down, so the best of the sky is under the ship. */
const TURNED = 300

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
  const [x, y, z, absmag, ci, dist, proper] = ['x', 'y', 'z', 'absmag', 'ci', 'dist', 'proper'].map(column)
  return lines.filter((cells) => Number(cells[dist]) < NO_DISTANCE).map((cells) => ({
    name: cells[proper],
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

/** A direction of the catalogue on the axes of the system: x to the Sun, y up from the orbits. A turn, never a mirror. The page
 * turns them with the bow. */
export function aboard(direction) {
  const sun = unit(ARK.map((one) => -one))
  const side = unit(cross(sun, [0, 0, 1]))
  const other = cross(sun, side)
  const [cos, sin] = [Math.cos((TURNED * Math.PI) / 180), Math.sin((TURNED * Math.PI) / 180)]
  const up = side.map((one, i) => one * cos + other[i] * sin)
  return [dot(direction, sun), dot(direction, up), dot(direction, cross(sun, up))]
}

/** From 0, blue, to 1, orange. White is in the middle, and for the stars whose tint is unknown. */
export function tintOf(colour) {
  if (colour === null) return 0.5
  return colour < WHITE ? 0.5 * clamp((colour - BLUE) / (WHITE - BLUE), 0, 1) : 0.5 + 0.5 * clamp((colour - WHITE) / (ORANGE - WHITE), 0, 1)
}

/** The file, little-endian: "STAR", how many, then all the directions (3 x 16 bits), all the lights and all the tints (8 bits). */
export function pack(stars) {
  const count = stars.length
  const file = Buffer.alloc(8 + 8 * count)
  file.write('STAR', 'latin1')
  file.writeUInt32LE(count, 4)
  stars.forEach(({ direction, magnitude, colour }, i) => {
    aboard(direction).forEach((one, axis) => file.writeInt16LE(Math.round(one * 32767), 8 + 6 * i + 2 * axis))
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
  const seen = seenFrom(ARK, stars)
  if (seen.some(({ name }) => name === 'Sol')) throw new Error('The Sun can be seen from the ark')
  const file = pack(seen)
  writeFileSync(new URL('../../web/src/render/sky.bin', import.meta.url), file)
  console.log(`${seen.length} stars, ${file.length} bytes`)
}
