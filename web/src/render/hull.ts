import { BufferGeometry, type Color, Float32BufferAttribute } from 'three'
import { CELLS_PER_TILE, type Deck, SIGNS } from '../api/contract'
import { type Finish, LIGHT, type Paint } from './shine'

// The hull (ADR 0020): a profile swept along the outline of the plan. In tiles, like the deck.

export interface Point {
  readonly x: number
  readonly z: number
}

/** The smallest shape without hollows that holds every point. It sorts the points given. */
export function enclose(points: Point[]): Point[] {
  points.sort((a, b) => a.x - b.x || a.z - b.z)
  const half = (points: Point[]) => {
    const kept: Point[] = []
    for (const point of points) {
      for (;;) {
        const [a, b] = [kept.at(-2), kept.at(-1)]
        if (!a || !b || (b.x - a.x) * (point.z - a.z) - (b.z - a.z) * (point.x - a.x) > 1e-9) break
        kept.pop()
      }
      kept.push(point)
    }
    return kept.slice(0, -1)
  }
  return [...half(points), ...half(points.reverse())]
}

/** The outline of what is built, without its steps. */
export function outline(deck: Deck): Point[] {
  const corners = deck.rows.flatMap((row, z) => {
    const built = Array.from(row, (sign) => (SIGNS[sign] ?? 'void') !== 'void')
    const [first, last] = [built.indexOf(true), built.lastIndexOf(true) + 1]
    return first < 0 ? [] : [[first, z], [first, z + 1], [last, z], [last, z + 1]]
  }).map(([x = 0, z = 0]) => ({ x: x / CELLS_PER_TILE, z: z / CELLS_PER_TILE }))
  return enclose(corners)
}

/** One line of the profile: how far out of the outline, how high, and how much the prow draws it out. */
type Line = readonly [out: number, height: number, prow: number]
type Look = 'rim' | 'plate' | 'dark' | 'portholes'
/** From the inside of the rim, over the walls, down to the keel. Each band between two lines has a look. */
const PROFILE: readonly { line: Line; below?: Look }[] = [
  { line: [-0.27, 0.88, 0], below: 'rim' },
  { line: [-0.2, 0.98, 0], below: 'rim' },
  { line: [0.06, 1, 0.02], below: 'rim' },
  { line: [0.16, 0.92, 0.06], below: 'rim' },
  { line: [0.17, 0.84, 0.08], below: 'dark' },
  { line: [0.12, 0.81, 0.09], below: 'dark' },
  { line: [0.13, 0.75, 0.11], below: 'dark' },
  { line: [0.22, 0.72, 0.14], below: 'plate' },
  { line: [0.42, 0.42, 0.55], below: 'plate' },
  { line: [0.5, 0.16, 0.9], below: 'dark' },
  { line: [0.47, 0.13, 0.9], below: 'portholes' },
  { line: [0.47, 0.03, 0.92], below: 'dark' },
  { line: [0.52, 0, 1], below: 'plate' },
  { line: [0.42, -0.38, 0.9], below: 'plate' },
  { line: [0.08, -0.85, 0.6], below: 'dark' },
  { line: [0.02, -0.9, 0.58], below: 'plate' },
  { line: [-0.9, -1.4, 0.3], below: 'plate' },
  { line: [-2.2, -1.7, 0], below: 'dark' },
]
/** Then the bottom, almost flat, which closes on a line along the ship: how much of the way to it is made, and how high. */
const BOTTOM: readonly { share: number; height: number; below?: Look }[] = [
  { share: 0.08, height: -1.72, below: 'plate' },
  { share: 0.54, height: -1.78, below: 'plate' },
  { share: 1, height: -1.8 },
]
/** How far the prow goes, and the stern. */
const PROW = 2.1
const STERN = 0.35
/** The outline is cut in pieces at most this long: a plate has several, a porthole one. */
const PIECE = 0.25
const PLATE = 7

export function hullGeometry(deck: Deck, paint: Paint): BufferGeometry {
  const [metal, dark, light] = ['hull', 'hull-dark', 'hull-light'].map(paint) as [Color, Color, Color]
  const around = pieces(outline(deck))
  const [width, depth] = [deck.width / CELLS_PER_TILE, deck.depth / CELLS_PER_TILE]
  const count = around.length
  const rings = PROFILE.map(({ line: [out, height, prow] }) => around.map(({ x, z, outX, outZ }) => {
    const aside = Math.min(1, Math.abs(z - depth / 2) / (depth / 2))
    const drawn = prow * (1 - aside ** 2) * (x > width / 2 ? PROW : -STERN)
    return [x + outX * out + drawn, height, z + outZ * out] as const
  }))
  const edge = rings.at(-1) ?? []
  for (const { share, height } of BOTTOM)
    rings.push(edge.map(([x, , z]) => {
      // The line in the middle stops before the ends, half the depth from them.
      const middle = Math.min(Math.max(x, depth / 2), width - depth / 2)
      return [x + (middle - x) * share, height, z + (depth / 2 - z) * share] as const
    }))

  const positions: number[] = []
  const normals: number[] = []
  const colours: number[] = []
  const finishes: number[] = []
  ;[...PROFILE, ...BOTTOM].forEach(({ below: look }, band) => {
    const [upper, lower] = [rings[band], rings[band + 1]]
    if (!look || !upper || !lower) return
    // Plates of one band do not end where those of the next do.
    const shift = band * 3
    for (let i = 0; i < count; i++) {
      const next = (i + 1) % count
      const plate = Math.floor(((i + shift) % count) / PLATE)
      const [colour, finish] = dress(look, plate * 31 + band * 7, i)
      // At the bottom, many plates end at the same point: they have one triangle only.
      const [here, there] = [lower[i], lower[next]]
      const pointed = here && there && Math.hypot(there[0] - here[0], there[2] - here[2]) < 1e-9
      const corners = [[upper, i], [upper, next], [lower, next], [upper, i], [lower, next], [lower, i]] as const
      for (const [ring, at] of pointed ? corners.slice(0, 3) : corners) {
        positions.push(...(ring[at] ?? [0, 0, 0]))
        normals.push(...facing(upper, lower, at))
        colours.push(colour.r, colour.g, colour.b)
        finishes.push(...finish)
      }
    }
  })

  function dress(look: Look, plate: number, piece: number): readonly [Color, Finish] {
    const own = (Math.sin(plate * 12.9898) * 43758.5453) % 1 // always the same for a plate, from -1 to 1
    if (look === 'portholes') return piece % 3 === 0 ? [light, LIGHT] : [dark, SEAM]
    if (look === 'dark') return [dark, SEAM]
    if (look === 'rim') return [metal, [0.3, 0.75, 0]]
    return [metal.clone().multiplyScalar(0.84 + 0.16 * own), [0.42 + 0.14 * own, 0.8, 0]]
  }

  const three = (values: number[]) => new Float32BufferAttribute(values, 3)
  return new BufferGeometry().setAttribute('position', three(positions)).setAttribute('normal', three(normals))
    .setAttribute('color', three(colours)).setAttribute('finish', three(finishes))
}

const SEAM: Finish = [0.6, 0.5, 0]

/** The outline cut in pieces. Each point knows the way out, a little further at the corners, so that sides stay parallel. */
function pieces(corners: readonly Point[]): (Point & { outX: number; outZ: number })[] {
  const at = <T>(all: readonly T[], i: number) => all[(i + all.length) % all.length] as T
  /** The way out of a side, for an outline that turns from x to z. */
  const out = (a: Point, b: Point) => {
    const long = Math.hypot(b.x - a.x, b.z - a.z)
    return { x: (b.z - a.z) / long, z: (a.x - b.x) / long }
  }
  const ways = corners.map((corner, i) => {
    const [before, after] = [out(at(corners, i - 1), corner), out(corner, at(corners, i + 1))]
    const share = 1 + before.x * after.x + before.z * after.z
    return { x: (before.x + after.x) / share, z: (before.z + after.z) / share }
  })
  return corners.flatMap((corner, i) => {
    const [end, way, endWay] = [at(corners, i + 1), at(ways, i), at(ways, i + 1)]
    const cuts = Math.ceil(Math.hypot(end.x - corner.x, end.z - corner.z) / PIECE)
    return Array.from({ length: cuts }, (_, cut) => {
      const between = (a: number, b: number) => a + ((b - a) * cut) / cuts
      return { x: between(corner.x, end.x), z: between(corner.z, end.z), outX: between(way.x, endWay.x), outZ: between(way.z, endWay.z) }
    })
  })
}

type Place = readonly [x: number, y: number, z: number]

/** Where a band faces at a point: smooth along the hull, with an edge between two bands. */
function facing(upper: readonly Place[], lower: readonly Place[], at: number): Place {
  const count = upper.length
  const [a, b] = [upper[(at + count - 1) % count] ?? ORIGIN, upper[(at + 1) % count] ?? ORIGIN]
  const [c, d] = [upper[at] ?? ORIGIN, lower[at] ?? ORIGIN]
  const [ax, ay, az] = [b[0] - a[0], b[1] - a[1], b[2] - a[2]]
  const [dx, dy, dz] = [d[0] - c[0], d[1] - c[1], d[2] - c[2]]
  const [x, y, z] = [dz * ay - dy * az, dx * az - dz * ax, dy * ax - dx * ay]
  const long = Math.hypot(x, y, z) || 1
  return [x / long, y / long, z / long]
}
const ORIGIN: Place = [0, 0, 0]
