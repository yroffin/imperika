import { AdditiveBlending, BufferAttribute, BufferGeometry, type Color, DoubleSide, DynamicDrawUsage, InstancedBufferAttribute, InstancedMesh, Matrix4, OctahedronGeometry, ShaderMaterial, Vector3 } from 'three'
import type { Look } from './tree-looks'

/** The size of a solid, from its middle, the thickness of its edges, and the ring around it, in tiles. */
export const SOLID = 0.25
const EDGE = 0.011
export const RING = 0.36
const THICK = 0.026
const PIECES = 48
/** How large a point is, for a solid. */
const POINT = 0.3
/** How far the light goes around. */
const HALO = 0.85
/** How fast a shape becomes another: a share per second of what is left. */
const EASE = 5

/** What each point of the shape belongs to: the solid, its edges, the ring, or the light around. */
const PARTS = { solid: 0, edges: 1, ring: 2, halo: 3 } as const

const VERTEX = `
  attribute vec2 part; // which one, and the share of the ring
  attribute vec4 shape; // solid, outline, ring, point
  attribute vec4 light; // the share filled, whether a light runs, whether it flickers, and how bright the light around is
  attribute vec3 tint;
  uniform float middle;
  uniform float around;
  uniform float fold;
  varying vec3 vNormal;
  varying vec2 vAt;
  varying vec2 vPart;
  varying vec4 vLight;
  varying vec3 vTint;
  varying float vNear;
  varying float vFull;
  varying float vHollow;
  void main() {
    vPart = part;
    vLight = light;
    vTint = tint;
    vFull = shape.x;
    vHollow = shape.y * (1.0 - shape.x);
    vAt = position.xy;
    mat4 toEye = viewMatrix * instanceMatrix;
    vec3 here = (toEye * vec4(0.0, 0.0, 0.0, 1.0)).xyz;
    vNear = mix(clamp((here.z + middle) / around, -1.0, 1.0) * 0.5 + 0.5, 1.0, fold);
    vNormal = mat3(toEye) * normal;
    float size = part.x < 0.5 ? max(shape.x, shape.w * ${POINT.toFixed(2)}) : part.x < 1.5 ? shape.y : part.x < 2.5 ? shape.z : 1.0;
    // The ring and the light around face the eye.
    here += part.x < 1.5 ? mat3(toEye) * position * size : position * size;
    gl_Position = projectionMatrix * vec4(here, 1.0);
  }`

const FRAGMENT = `
  uniform float time;
  uniform float moves;
  varying vec3 vNormal;
  varying vec2 vAt;
  varying vec2 vPart;
  varying vec4 vLight;
  varying vec3 vTint;
  varying float vNear;
  varying float vFull;
  varying float vHollow;
  void main() {
    vec3 colour = vTint;
    float light;
    if (vPart.x < 0.5) { // its faces catch the light, those behind too: it is clear
      float facet = abs(dot(normalize(vNormal), normalize(vec3(0.35, 0.6, 0.72))));
      light = mix(0.55, 0.2 + 0.55 * facet, vFull);
      colour = mix(colour, vec3(1.0), 0.45 * facet * vFull);
    } else if (vPart.x < 1.5) light = 0.9;
    else if (vPart.x < 2.5) {
      light = vPart.y <= vLight.x ? 1.0 : 0.2;
      // A light runs along what is filled, while trials are made.
      float at = fract(time * 0.4) * max(vLight.x, 0.06);
      light += moves * vLight.y * 1.5 * smoothstep(0.05, 0.0, abs(vPart.y - at));
      colour = mix(colour, vec3(1.0), moves * vLight.y * 0.6 * smoothstep(0.05, 0.0, abs(vPart.y - at)));
    } else {
      // Around an outline, and not in it: it must not look full.
      float far = length(vAt);
      light = pow(max(0.0, 1.0 - far / ${HALO.toFixed(2)}), 2.6) * vLight.w * mix(1.0, smoothstep(${(SOLID * 0.4).toFixed(3)}, ${(SOLID * 1.3).toFixed(3)}, far), vHollow);
    }
    // Two waves that never fall together: a light that is about to go out.
    float flicker = 0.5 + 0.3 * sin(time * 7.3 + vTint.x * 40.0) + 0.3 * sin(time * 11.9);
    light *= mix(1.0, clamp(flicker, 0.12, 1.0), moves * vLight.z);
    gl_FragColor = vec4(colour, light * mix(0.35, 1.0, vNear));
    #include <colorspace_fragment>
  }`

/** The technologies, all in one mesh: every shape that one may take is in its points, and those that it has not are as small as nothing. */
export class TreeNodes {
  readonly mesh: InstancedMesh<BufferGeometry, ShaderMaterial>
  readonly #uniforms = { middle: { value: 0 }, around: { value: 1 }, fold: { value: 0 }, time: { value: 0 }, moves: { value: 0 } }
  readonly #shape: InstancedBufferAttribute
  readonly #light: InstancedBufferAttribute
  readonly #tint: InstancedBufferAttribute
  /** What they become: the numbers of the shape, then those of the light. */
  readonly #to: Float32Array
  /** Whether some are still becoming something else. */
  #changes = false
  readonly #matrix = new Matrix4()

  constructor(count: number) {
    const geometry = body()
    const four = () => new InstancedBufferAttribute(new Float32Array(4 * count), 4).setUsage(DynamicDrawUsage)
    this.#shape = four()
    this.#light = four()
    this.#tint = new InstancedBufferAttribute(new Float32Array(3 * count), 3)
    this.#to = new Float32Array(8 * count)
    geometry.setAttribute('shape', this.#shape).setAttribute('light', this.#light).setAttribute('tint', this.#tint)
    this.mesh = new InstancedMesh(geometry, new ShaderMaterial({ uniforms: this.#uniforms, vertexShader: VERTEX, fragmentShader: FRAGMENT, transparent: true, blending: AdditiveBlending, depthTest: false, depthWrite: false, side: DoubleSide }), count)
    this.mesh.instanceMatrix.setUsage(DynamicDrawUsage)
    this.mesh.frustumCulled = false // they move: the sphere around them would be out of date
    this.mesh.renderOrder = 1
  }

  /** Gives one its look, its colour, and how bright the light around it is. */
  dress(i: number, { solid, outline, ring, point, filled, runs, flickers }: Look, tint: Color, glow: number): void {
    this.#to.set([solid, outline, ring, point, filled, runs ? 1 : 0, flickers ? 1 : 0, glow], 8 * i)
    this.#tint.setXYZ(i, tint.r, tint.g, tint.b)
    this.#tint.needsUpdate = true
    this.#changes = true
  }

  /** Puts them where they are now, by three numbers each, turned as the tree is. It allocates nothing. */
  show(now: Float32Array, turn: number, fold: number, middle: number, around: number, time: number, moves: boolean, seconds: number): void {
    this.#matrix.makeRotationY(turn * (1 - fold))
    for (let i = 0; i < this.mesh.count; i++) {
      this.#matrix.setPosition(now[3 * i] as number, now[3 * i + 1] as number, now[3 * i + 2] as number)
      this.mesh.setMatrixAt(i, this.#matrix)
    }
    this.mesh.instanceMatrix.needsUpdate = true
    this.#uniforms.middle.value = middle
    this.#uniforms.around.value = around
    this.#uniforms.fold.value = fold
    this.#uniforms.time.value = time
    this.#uniforms.moves.value = moves ? 1 : 0
    if (this.#changes) this.#become(moves ? Math.min(1, seconds * EASE) : 1)
  }

  #become(share: number): void {
    let most = 0
    for (let i = 0; i < this.mesh.count; i++) for (let k = 0; k < 4; k++) {
      const at = 4 * i + k
      const one = (this.#to[8 * i + k] as number) - (this.#shape.array[at] as number)
      const other = (this.#to[8 * i + 4 + k] as number) - (this.#light.array[at] as number)
      this.#shape.array[at] = (this.#shape.array[at] as number) + one * share
      this.#light.array[at] = (this.#light.array[at] as number) + other * share
      most = Math.max(most, Math.abs(one), Math.abs(other))
    }
    if (most < 0.001) {
      for (let i = 0; i < this.mesh.count; i++) for (let k = 0; k < 4; k++) {
        this.#shape.array[4 * i + k] = this.#to[8 * i + k] as number
        this.#light.array[4 * i + k] = this.#to[8 * i + 4 + k] as number
      }
      this.#changes = false
    }
    this.#shape.needsUpdate = this.#light.needsUpdate = true
  }
}

/** Every shape in one: a solid of eight faces, its twelve edges, a ring, and a square for the light around. */
function body(): BufferGeometry {
  const [position, normal, part]: [number[], number[], number[]] = [[], [], []]
  const put = (at: Vector3, out: Vector3, which: number, share = 0) => {
    position.push(at.x, at.y, at.z)
    normal.push(out.x, out.y, out.z)
    part.push(which, share)
  }
  const solid = new OctahedronGeometry(SOLID)
  const [points, outs] = [solid.getAttribute('position'), solid.getAttribute('normal')]
  for (let i = 0; i < points.count; i++) put(new Vector3().fromBufferAttribute(points, i), new Vector3().fromBufferAttribute(outs, i), PARTS.solid)
  solid.dispose()

  const tips = [[1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1]].map(([x, y, z]) => new Vector3(x, y, z).multiplyScalar(SOLID))
  tips.forEach((from, i) => tips.slice(i + 1).forEach((to) => {
    if (from.dot(to) !== 0) return // on both sides of the middle: not an edge
    const along = to.clone().sub(from).normalize()
    const one = from.clone().add(to).normalize()
    const other = along.clone().cross(one)
    const corner = (end: Vector3, k: number) => {
      const out = one.clone().multiplyScalar(Math.cos((k * 2 * Math.PI) / 3)).addScaledVector(other, Math.sin((k * 2 * Math.PI) / 3))
      return { out, at: end.clone().addScaledVector(out, EDGE) }
    }
    for (let k = 0; k < 3; k++) {
      const [a, b, c, d] = [corner(from, k), corner(from, k + 1), corner(to, k + 1), corner(to, k)]
      for (const point of [a, b, c, a, c, d]) put(point.at, point.out, PARTS.edges)
    }
  }))

  // From the top, the way the hands of a clock go.
  const face = new Vector3(0, 0, 1)
  const rim = (share: number, far: number) => new Vector3(Math.sin(share * 2 * Math.PI) * far, Math.cos(share * 2 * Math.PI) * far, 0)
  for (let i = 0; i < PIECES; i++) {
    const [from, to] = [i / PIECES, (i + 1) / PIECES]
    for (const [share, far] of [[from, RING - THICK], [from, RING + THICK], [to, RING + THICK], [from, RING - THICK], [to, RING + THICK], [to, RING - THICK]] as const) put(rim(share, far), face, PARTS.ring, share)
  }
  for (const [x, y] of [[-1, -1], [1, -1], [1, 1], [-1, -1], [1, 1], [-1, 1]] as const) put(new Vector3(x, y, 0).multiplyScalar(HALO), face, PARTS.halo)
  return new BufferGeometry().setAttribute('position', new BufferAttribute(new Float32Array(position), 3))
    .setAttribute('normal', new BufferAttribute(new Float32Array(normal), 3))
    .setAttribute('part', new BufferAttribute(new Float32Array(part), 2))
}
