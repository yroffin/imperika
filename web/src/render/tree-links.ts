import { AdditiveBlending, BufferAttribute, BufferGeometry, DoubleSide, DynamicDrawUsage, Mesh, ShaderMaterial } from 'three'
import type { Paint } from './shine'
import type { Link } from './tree-places'

/** Pieces of a curve from a level to the next. */
const PIECES = 24
/** Both ends of a link fade into their nodes, in levels: cut, its glow would show. */
const FADES = 0.14
/** Half the width of a link with its glow, in tiles, and how much of it is its core. */
const WIDE = 0.11
/** Seconds for the light of what was just learned to go along a link, and how fast lights rise on the way to the goal, in levels per second. */
export const SPREADS = 1.6
const RISES = 0.55

const VERTEX = `
  attribute vec3 flatAt;
  attribute vec3 way;
  attribute vec3 flatWay;
  attribute vec3 along; // the share of the link, the levels from the foot, and which edge of the ribbon
  attribute vec3 lit; // known, on the way to the goal, and when a light set out
  uniform vec2 turned; // the cosine and the sine of the turn
  uniform float fold;
  uniform float middle;
  uniform float around;
  varying vec3 vAlong;
  varying vec3 vLit;
  varying float vNear;
  vec3 turn(vec3 v) { return vec3(v.x * turned.x + v.z * turned.y, v.y, v.z * turned.x - v.x * turned.y); }
  void main() {
    vAlong = along;
    vLit = lit;
    vec3 here = (viewMatrix * vec4(mix(turn(position), flatAt, fold), 1.0)).xyz;
    vec3 ahead = mat3(viewMatrix) * mix(turn(way), flatWay, fold);
    vNear = mix(clamp((here.z + middle) / around, -1.0, 1.0) * 0.5 + 0.5, 1.0, fold);
    vec3 across = cross(ahead, here); // a ribbon that faces the eye
    here += across / max(length(across), 0.0001) * along.z * ${WIDE.toFixed(3)} * (1.0 + 0.5 * lit.y);
    gl_Position = projectionMatrix * vec4(here, 1.0);
  }`

const FRAGMENT = `
  uniform vec3 link;
  uniform vec3 known;
  uniform vec3 goal;
  uniform float time;
  uniform float rises;
  varying vec3 vAlong;
  varying vec3 vLit;
  varying float vNear;
  void main() {
    float off = abs(vAlong.z);
    float core = 1.0 - smoothstep(0.08, 0.3, off);
    float glow = pow(1.0 - off, 2.5);
    vec3 colour = mix(mix(link, known, vLit.x), goal, vLit.y);
    float light = (core + glow * 0.35) * mix(mix(0.5, 0.62, vLit.x), 0.95, vLit.y);
    // Small lights that rise along the way to the goal.
    float at = fract(vAlong.y - time * ${RISES.toFixed(3)});
    light += rises * vLit.y * glow * 1.6 * smoothstep(0.1, 0.0, abs(at - 0.5));
    // The light of what was just learned.
    float gone = (time - vLit.z) / ${SPREADS.toFixed(3)};
    if (vLit.z >= 0.0 && gone < 1.6) {
      float front = smoothstep(0.16, 0.0, abs(vAlong.x - gone)) + 0.5 * step(vAlong.x, gone) * (1.0 - smoothstep(0.8, 1.6, gone));
      colour = mix(colour, known, min(1.0, front));
      light += front * (core + glow);
    }
    float ends = min(vAlong.x, 1.0 - vAlong.x) * vAlong.y / max(vAlong.x, 0.0001);
    gl_FragColor = vec4(colour, light * mix(0.25, 1.0, vNear) * smoothstep(0.0, ${FADES.toFixed(3)}, ends));
    #include <colorspace_fragment>
  }`

/** Where a slot is: on its ring, then on the plane, to the right, up, and towards the eye. */
export type At = (slot: number) => { readonly ring: readonly [number, number, number]; readonly flat: readonly [number, number, number] }

/** The points of a link: up from its need to what builds on it, straight up at each level that it passes. */
export function curve(link: Link, at: At, form: 'ring' | 'flat'): readonly { readonly at: readonly [number, number, number]; readonly way: readonly [number, number, number] }[] {
  const stops = [link.need, ...link.by, link.to].map((slot) => at(slot)[form])
  return stops.slice(1).flatMap((end, i) => {
    const from = stops[i] as readonly [number, number, number]
    return Array.from({ length: PIECES + (i === stops.length - 2 ? 1 : 0) }, (_, piece) => {
      const share = piece / PIECES
      const [eased, pace] = [share * share * (3 - 2 * share), 6 * share * (1 - share)]
      const [right, up, ahead] = [end[0] - from[0], end[1] - from[1], end[2] - from[2]]
      return { at: [from[0] + right * eased, from[1] + up * share, from[2] + ahead * eased] as const, way: [right * pace, up, ahead * pace] as const }
    })
  })
}

/** All the links, in one mesh. They are made again when the tree is, and only their light changes otherwise: the shader turns and unfolds them. */
export class TreeLinks {
  readonly mesh: Mesh<BufferGeometry, ShaderMaterial>
  readonly #links: readonly Link[]
  /** Where the points of each link begin, and where the last one ends. */
  readonly #starts: readonly number[]
  readonly #lit: BufferAttribute
  readonly #uniforms

  constructor(links: readonly Link[], at: At, paint: Paint) {
    this.#links = links
    const points = links.map((link) => curve(link, at, 'ring'))
    const starts = [0]
    for (const each of points) starts.push((starts.at(-1) as number) + 2 * each.length)
    this.#starts = starts
    const count = starts.at(-1) as number
    const numbers = () => new BufferAttribute(new Float32Array(3 * count), 3)
    const [position, way, along] = [numbers(), numbers(), numbers()]
    this.#lit = numbers().setUsage(DynamicDrawUsage)
    const faces: number[] = []
    points.forEach((each, i) => each.forEach((point, j) => {
      const first = (starts[i] as number) + 2 * j
      for (const [k, edge] of [-1, 1].entries()) {
        position.setXYZ(first + k, ...point.at)
        way.setXYZ(first + k, ...point.way)
        along.setXYZ(first + k, j / (each.length - 1), j / PIECES, edge)
        this.#lit.setXYZ(first + k, 0, 0, -1)
      }
      if (j > 0) faces.push(first - 2, first - 1, first, first, first - 1, first + 1)
    }))
    const geometry = new BufferGeometry().setAttribute('position', position).setAttribute('way', way).setAttribute('along', along).setAttribute('lit', this.#lit)
      .setAttribute('flatAt', numbers()).setAttribute('flatWay', numbers()).setIndex(faces)
    this.#uniforms = {
      turned: { value: { x: 1, y: 0 } }, fold: { value: 0 }, middle: { value: 0 }, around: { value: 1 }, time: { value: 0 }, rises: { value: 0 },
      link: { value: paint('tree-link') }, known: { value: paint('tree-known') }, goal: { value: paint('tree-way') },
    }
    this.mesh = new Mesh(geometry, new ShaderMaterial({ uniforms: this.#uniforms, vertexShader: VERTEX, fragmentShader: FRAGMENT, transparent: true, blending: AdditiveBlending, depthTest: false, depthWrite: false, side: DoubleSide }))
    this.mesh.frustumCulled = false // the shader moves them
    this.mesh.visible = count > 0
    this.spread(at)
  }

  /** Puts them on the plane: names are wider or narrower there. */
  spread(at: At): void {
    const [flatAt, flatWay] = [this.mesh.geometry.getAttribute('flatAt'), this.mesh.geometry.getAttribute('flatWay')]
    this.#links.forEach((link, i) => curve(link, at, 'flat').forEach((point, j) => {
      for (const k of [0, 1]) {
        flatAt.setXYZ((this.#starts[i] as number) + 2 * j + k, ...point.at)
        flatWay.setXYZ((this.#starts[i] as number) + 2 * j + k, ...point.way)
      }
    }))
    flatAt.needsUpdate = flatWay.needsUpdate = true
  }

  /** Lights each link by what the ark knows at both ends, and by the way to the goal. */
  light(known: readonly boolean[], way: readonly boolean[]): void {
    this.#links.forEach(({ need, to }, i) => this.#each(i, (point) => this.#lit.setXY(point, known[need] ? (known[to] ? 1 : 0.45) : 0, way[to] ? 1 : 0)))
    this.#lit.needsUpdate = true
  }

  /** Sends a light along a link, from this time on. */
  send(need: number, to: number, time: number): void {
    const i = this.#links.findIndex((link) => link.need === need && link.to === to)
    if (i < 0) return
    this.#each(i, (point) => this.#lit.setZ(point, time))
    this.#lit.needsUpdate = true
  }

  /** Follows the tree as it turns and unfolds. It allocates nothing. Middle is how far its axis is, and around how wide it is: what is behind is fainter. */
  show(turn: number, fold: number, middle: number, around: number, time: number, moves: boolean): void {
    const { turned, ...uniforms } = this.#uniforms
    turned.value.x = Math.cos(turn)
    turned.value.y = Math.sin(turn)
    uniforms.fold.value = fold
    uniforms.middle.value = middle
    uniforms.around.value = around
    uniforms.time.value = time
    uniforms.rises.value = moves ? 1 : 0
  }

  #each(i: number, put: (point: number) => void): void {
    for (let point = this.#starts[i] as number; point < (this.#starts[i + 1] as number); point++) put(point)
  }
}
