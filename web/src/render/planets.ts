import { type BufferGeometry, Color, DynamicDrawUsage, Float32BufferAttribute, InstancedBufferAttribute, InstancedBufferGeometry, InstancedInterleavedBuffer, InterleavedBufferAttribute, Mesh, ShaderMaterial } from 'three'
import type { KnownSystem } from '../api/contract'
import { BODIES, type Drift, NUMBERS } from './drift'

// The star and its planets (ADR 0023): squares facing the ark, in one draw call. The shader makes them round.

/** The smallest radius shown, in pixels: from afar, they are as large as a bright star. */
export const SMALLEST = 2.4

const VERTEX = `
  attribute vec3 at;
  attribute vec3 light;
  attribute vec2 size;
  attribute vec3 cloud;
  attribute vec3 band;
  attribute vec3 looks;
  uniform float smallest;
  varying vec3 vWay;
  varying vec3 vAt;
  varying vec3 vLight;
  varying vec3 vCloud;
  varying vec3 vBand;
  varying vec3 vLooks;
  varying float vRadius;
  varying float vPoint;
  varying float vDepth;
  void main() {
    vAt = normalize(at);
    vLight = normalize(light);
    vCloud = cloud;
    vBand = band;
    vLooks = looks;
    vRadius = max(size.x, smallest);
    vPoint = 1.0 - smoothstep(smallest, smallest * 2.5, size.x);
    vDepth = size.y / (size.y + 0.1);
    // A little larger than the disc, for its soft edge. The star has a glow around.
    float wide = vRadius + smallest + (looks.x < 0.5 ? min(vRadius * 2.0, 0.35) : 0.0);
    vec3 right = normalize(cross(abs(vAt.y) < 0.9 ? vec3(0.0, 1.0, 0.0) : vec3(1.0, 0.0, 0.0), vAt));
    vWay = vAt + (right * position.x + cross(vAt, right) * position.y) * tan(min(wide, 1.3));
    gl_Position = projectionMatrix * modelViewMatrix * vec4(vWay, 1.0);
  }`

const FRAGMENT = `
  uniform float smallest;
  uniform float seen;
  varying vec3 vWay;
  varying vec3 vAt;
  varying vec3 vLight;
  varying vec3 vCloud;
  varying vec3 vBand;
  varying vec3 vLooks;
  varying float vRadius;
  varying float vPoint;
  varying float vDepth;

  float lot(vec3 p) { return fract(sin(dot(p, vec3(12.9898, 78.233, 37.719))) * 43758.5453); }
  float noise(vec3 p) {
    vec3 cell = floor(p);
    vec3 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);
    return mix(
      mix(mix(lot(cell), lot(cell + vec3(1, 0, 0)), f.x), mix(lot(cell + vec3(0, 1, 0)), lot(cell + vec3(1, 1, 0)), f.x), f.y),
      mix(mix(lot(cell + vec3(0, 0, 1)), lot(cell + vec3(1, 0, 1)), f.x), mix(lot(cell + vec3(0, 1, 1)), lot(cell + vec3(1, 1, 1)), f.x), f.y), f.z);
  }

  void main() {
    vec3 way = normalize(vWay);
    float off = asin(min(1.0, length(cross(way, vAt)))); // the angle from the centre
    float pixel = smallest / ${SMALLEST.toFixed(1)};
    float inside = clamp((vRadius - off) / pixel + 0.5, 0.0, 1.0);
    if (vLooks.x < 0.5) { // the star
      float edge = sqrt(max(0.0, 1.0 - pow(min(1.0, off / vRadius), 2.0)));
      float glow = pow(max(0.0, 1.0 - (off - vRadius) / min(vRadius * 2.0, 0.35)), 3.0) * 0.45;
      gl_FragColor = vec4(mix(vCloud, vec3(1.0), 0.55 * edge * inside), seen * max(inside, glow));
      gl_FragDepth = inside > 0.5 ? vDepth : 1.0; // the glow hides nothing
    } else {
      if (inside <= 0.0) discard;
      // Where the look meets the ball, seen from its centre.
      float s = sin(vRadius);
      float along = dot(way, vAt);
      float inner = sqrt(max(0.0, s * s - 1.0 + along * along));
      vec3 outward = normalize((way * (along - inner) - vAt) / s);
      float wave = noise(outward * 3.0 + vLooks.z) + 0.5 * noise(outward * 7.0 + vLooks.z);
      float bands = 0.5 + 0.5 * sin(outward.y * vLooks.x + wave * vLooks.y * 3.0 + vLooks.z);
      vec3 colour = mix(vCloud, vBand, 0.75 * bands * (0.7 + 0.3 * wave));
      float day = smoothstep(-0.12, 0.75, dot(outward, vLight));
      float rim = pow(1.0 - max(0.0, dot(outward, -way)), 3.0); // the air, seen through its edge
      colour = colour * (0.07 + 0.93 * day) + vCloud * rim * (0.05 + 0.35 * day);
      // From afar, a point as bright as a star, whatever side is lit.
      colour = mix(colour, mix(vCloud, vec3(1.0), 0.35), vPoint);
      gl_FragColor = vec4(colour, seen * inside);
      gl_FragDepth = vDepth;
    }
    #include <colorspace_fragment>
  }`

/** What each body of a system looks like, on the numbers that move. */
function dressed({ color, planets }: Pick<KnownSystem, 'color' | 'planets'>, numbers: InstancedInterleavedBuffer): InstancedBufferGeometry {
  const clouds = planets.map((planet) => planet.clouds)
  const geometry = new InstancedBufferGeometry()
  geometry.instanceCount = 1 + clouds.length
  // Seen from inside, by the ark: turned the other way, they would not be drawn.
  geometry.setAttribute('position', new Float32BufferAttribute([-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0], 3)).setIndex([0, 2, 1, 0, 3, 2])
  geometry.setAttribute('at', new InterleavedBufferAttribute(numbers, 3, 0))
    .setAttribute('light', new InterleavedBufferAttribute(numbers, 3, 3))
    .setAttribute('size', new InterleavedBufferAttribute(numbers, 2, 6))
  const each = (colours: string[]) => new InstancedBufferAttribute(new Float32Array(colours.flatMap((colour) => new Color(colour).toArray())), 3)
  return geometry.setAttribute('cloud', each([color, ...clouds.map((cloud) => cloud.color)]))
    .setAttribute('band', each([color, ...clouds.map(({ band }) => band)]))
    .setAttribute('looks', new InstancedBufferAttribute(new Float32Array([0, 0, 0, ...clouds.flatMap(({ bands, waves, start }) => [bands, waves, start])]), 3))
}

export class Planets {
  readonly mesh: Mesh<BufferGeometry, ShaderMaterial>
  readonly #numbers: InstancedInterleavedBuffer
  #systems: readonly KnownSystem[] = []
  /** What each of the systems looks like, made once for all of them: going from one to the other makes nothing. */
  readonly #dressed = new Map<string, InstancedBufferGeometry>()
  readonly #smallest = { value: 0 }
  readonly #seen = { value: 1 }

  constructor() {
    this.#numbers = new InstancedInterleavedBuffer(new Float32Array(BODIES * NUMBERS), NUMBERS)
    this.#numbers.setUsage(DynamicDrawUsage)
    this.mesh = new Mesh<BufferGeometry, ShaderMaterial>(new InstancedBufferGeometry(), new ShaderMaterial({
      uniforms: { smallest: this.#smallest, seen: this.#seen }, vertexShader: VERTEX, fragmentShader: FRAGMENT, transparent: true,
    }))
    this.mesh.visible = false // until the systems are known
    this.mesh.frustumCulled = false // they are all around
    this.mesh.renderOrder = 1 // in front of the stars, which are not in the depth
  }

  /** Takes the systems of the server. They only change when it starts with another file: the same ones, sent again, make nothing. */
  know(systems: readonly KnownSystem[]): void {
    if (systems === this.#systems) return
    const same = JSON.stringify(systems) === JSON.stringify(this.#systems)
    this.#systems = systems
    if (same) return
    this.#undress()
    for (const system of systems) this.#dressed.set(system.system, dressed(system, this.#numbers))
  }

  /** Puts them where they are. A pixel is an angle, in radians. From 0 to 1, how much of them is seen. Called for each image: it allocates nothing. */
  show(drift: Drift, pixel: number, seen = 1): void {
    const geometry = drift.system === null ? undefined : this.#dressed.get(drift.system)
    this.mesh.visible = seen > 0 && geometry !== undefined
    this.#seen.value = seen
    if (geometry) this.mesh.geometry = geometry
    ;(this.#numbers.array as Float32Array).set(drift.shown)
    this.#numbers.needsUpdate = true
    this.#smallest.value = pixel * SMALLEST
  }

  #undress(): void {
    for (const geometry of this.#dressed.values()) geometry.dispose()
    this.#dressed.clear()
  }

  /** The looks of every system, those that are not shown too. */
  dispose(): void {
    this.#undress()
  }
}
