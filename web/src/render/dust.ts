import { DoubleSide, Float32BufferAttribute, InstancedBufferAttribute, InstancedBufferGeometry, Mesh, ShaderMaterial } from 'three'
import type { Seen, Speed } from '../api/contract'
import { themeColour } from './palette'

/** How fast the ship seems to go at each speed, in tiles per second. */
const PACES: Record<Speed, number> = { slow: 4.5, cruise: 9, fast: 18, ultra: 72 }
/** How gently the pace changes: almost all is done in 2 seconds. */
const GENTLY = 2
/** Seconds the dust takes to come, or to go. */
const FADES = 2
/** A streak is as long as this, in tiles, plus the way made in a moment, in seconds. */
const SHORTEST = 0.3
const MOMENT = 0.12
/** How thick a streak is, in tiles. Few are thick. */
const THIN = 0.02
const THICK = 0.12
/** Never drawn thinner than this, in CSS pixels: it gets fainter instead, down to FAINTEST. */
const PIXELS = 1.5
const FAINTEST = 0.55
/** How much of the dust is seen when slow, how much more each time the pace doubles, and how much it may change in a second. */
const FEWEST = 0.7
const MORE = 0.15
const COMES = 0.3
/** The share of the dust that is coming or going, around the last streak seen. */
const EDGE = 0.1
/** A streak fades between these distances from the eye, in tiles. */
const FAR = 9
const NEAR = 3
/** The dust is a tube along the ship, as long as this. What leaves by the stern comes back by the bow. */
export const LONG = 200
const WIDE = 60
const COUNT = 700
/** As much for each part of the way around: what is above the ship goes on where the rest ends. */
const ABOVE = 570
/** How far under the floor the camera is when all the dust above is seen, in radians. */
const SEEN = (5 * Math.PI) / 180

export interface Grain {
  readonly x: number
  readonly y: number
  readonly z: number
  readonly above: boolean
  /** In tiles. */
  readonly thick: number
  /** From 0 to 1: the first ones are seen at any speed, the last ones only when it is high. */
  readonly rank: number
}

/** Where the streaks start, along the ship and across it. None is in the way of the ship, nor of its Vigil. Those above come last. */
export function grains(depth: number, chance: () => number = Math.random): Grain[] {
  // The Vigil is 5 high and a little wider than the deck.
  const [high, wide] = [6, depth * 0.72 + 1]
  return Array.from({ length: COUNT + ABOVE }, (_, i) => {
    // Around the lower half, and a little higher. Then the rest, which would be in front of the deck seen from above.
    const above = i >= COUNT
    const angle = above ? Math.PI * (1.05 + chance() * 0.9) : Math.PI * (-0.05 + chance() * 1.1)
    const far = 1 + chance() ** 1.5 * (WIDE / wide - 1)
    return {
      x: chance() * LONG, y: -Math.sin(angle) * high * far, z: depth / 2 + Math.cos(angle) * wide * far, above,
      thick: THIN + (THICK - THIN) * chance() ** 3,
      rank: (i * 0.618034) % 1, // evenly spread, in both parts
    }
  })
}

/** How the dust goes by: at the pace of a speed, or not. Beside a planet it is still. Once the link is lost, nobody knows. */
export type Going = Speed | 'still' | 'lost' | 'never'

/** Only on the way or during a jump, while the world is known to go on. */
export function goingOf({ voyage, course, jump }: Pick<Seen, 'voyage' | 'course' | 'jump'>, connected: boolean, reducedMotion: boolean): Going {
  if (reducedMotion) return 'never'
  if (!connected) return 'lost'
  if (jump.can === 'jumping') return 'ultra' // whatever the speed of the ark
  return voyage && voyage.left !== null ? course.speed : 'still'
}

/** How much of the dust is seen at a pace, from 0 to 1. */
const shareAt = (pace: number): number => Math.min(1, Math.max(FEWEST, FEWEST + MORE * Math.log2(pace / PACES.slow)))

/** A number as GLSL writes it. */
const glsl = (value: number): string => value.toFixed(3)

const VERTEX = `
  attribute vec3 at;
  attribute vec3 kind; // above, thick, rank
  uniform float gone;
  uniform float streak;
  uniform float share;
  uniform float seen;
  uniform float under;
  uniform float middle;
  uniform float pixel;
  varying float vSeen;
  void main() {
    float along = mod(at.x - gone, ${glsl(LONG)}) - ${glsl(LONG / 2)};
    // Its head is on the side of the stern. Both are seen from the eye.
    vec3 head = (modelViewMatrix * vec4(middle + along, at.yz, 1.0)).xyz;
    vec3 way = mat3(modelViewMatrix) * vec3(1.0, 0.0, 0.0);
    vec3 here = head + way * streak * position.x;
    float near = length(head + way * clamp(-dot(head, way), 0.0, streak));
    // It comes and goes slowly at both ends of the tube, and close to the eye.
    vSeen = seen * mix(1.0, under, kind.x)
      * (1.0 - smoothstep(${glsl(LONG * 0.25)}, ${glsl(LONG * 0.48)}, abs(along)))
      * smoothstep(${glsl(NEAR)}, ${glsl(FAR)}, near)
      * clamp((share * ${glsl(1 + EDGE)} - kind.z) / ${glsl(EDGE)}, 0.0, 1.0);
    if (vSeen <= 0.0 || max(head.z, head.z + way.z * streak) >= 0.0) {
      gl_Position = vec4(2.0, 2.0, 2.0, 1.0); // out of the picture, whole
      return;
    }
    // A flat ribbon that faces the eye.
    vec3 across = cross(way, here);
    float thinnest = -here.z * pixel * ${glsl(PIXELS)};
    vSeen *= (1.0 - position.x) * clamp(kind.y / thinnest, ${glsl(FAINTEST)}, 1.0);
    here += across / max(length(across), 0.0001) * max(kind.y, thinnest) * position.y;
    gl_Position = projectionMatrix * vec4(here, 1.0);
  }`

const FRAGMENT = `
  uniform vec3 colour;
  varying float vSeen;
  void main() {
    gl_FragColor = vec4(colour, vSeen);
    #include <colorspace_fragment>
  }`

/** Dust going by, all in one draw call: the shader moves it. It is what tells that the ship is under way, and how fast. */
export class Dust {
  readonly mesh: Mesh<InstancedBufferGeometry, ShaderMaterial>
  readonly #gone = { value: 0 }
  /** How long a streak is, in tiles. */
  readonly #streak = { value: SHORTEST }
  /** How much of the dust the speed shows, from 0 to 1. */
  readonly #share = { value: FEWEST }
  /** How much all of it is seen, from 0 to 1. */
  readonly #seen = { value: 0 }
  /** How much of the dust above is seen, from 0 to 1. */
  readonly #under = { value: 0 }
  /** The size of a CSS pixel at a distance of 1, in tiles. */
  readonly #pixel = { value: 0 }
  /** The pace shown, null until the first image. */
  #pace: number | null = null

  /** Around a deck of this size, in tiles. */
  constructor(width: number, depth: number) {
    const all = grains(depth)
    const geometry = new InstancedBufferGeometry()
    // From the head to the tail, and from one edge to the other.
    geometry.setAttribute('position', new Float32BufferAttribute([0, -0.5, 0, 1, -0.5, 0, 1, 0.5, 0, 0, 0.5, 0], 3))
    geometry.setIndex([0, 1, 2, 0, 2, 3])
    geometry.setAttribute('at', new InstancedBufferAttribute(new Float32Array(all.flatMap(({ x, y, z }) => [x, y, z])), 3))
    geometry.setAttribute('kind', new InstancedBufferAttribute(new Float32Array(all.flatMap(({ above, thick, rank }) => [above ? 1 : 0, thick, rank])), 3))
    geometry.instanceCount = all.length
    this.mesh = new Mesh(geometry, new ShaderMaterial({
      uniforms: {
        gone: this.#gone, streak: this.#streak, share: this.#share, seen: this.#seen, under: this.#under, pixel: this.#pixel,
        middle: { value: width / 2 }, colour: { value: themeColour('star') },
      },
      vertexShader: VERTEX,
      fragmentShader: FRAGMENT,
      transparent: true,
      depthWrite: false,
      side: DoubleSide,
    }))
    this.mesh.frustumCulled = false // the shader moves it
    this.mesh.visible = false
  }

  /** Takes the tilt of the camera: the dust above is only seen from under the floor. And the size of a CSS pixel at a distance of 1. */
  seenFrom(tilt: number, pixel: number): void {
    this.#under.value = Math.min(1, Math.max(0, -tilt / SEEN))
    this.#pixel.value = pixel
  }

  /** Goes by, or slows down and fades. The first image shows it as it is. */
  advance(seconds: number, going: Going): void {
    const target = going === 'still' || going === 'lost' || going === 'never' ? 0 : PACES[going]
    if (this.#pace === null || going === 'never') {
      this.#pace = target
      this.#seen.value = target > 0 ? 1 : 0
      this.#share.value = shareAt(target)
    } else {
      this.#seen.value = Math.min(1, Math.max(0, this.#seen.value + (target > 0 ? seconds : -seconds) / FADES))
      if (going !== 'lost') this.#pace = target === 0 && this.#seen.value === 0 ? 0 : this.#pace + (target - this.#pace) * Math.min(1, seconds * GENTLY)
      const most = seconds * COMES
      this.#share.value += Math.min(most, Math.max(-most, shareAt(this.#pace) - this.#share.value))
    }
    if (going !== 'lost') this.#gone.value = (this.#gone.value + seconds * this.#pace) % LONG
    this.#streak.value = SHORTEST + MOMENT * this.#pace
    this.mesh.visible = this.#seen.value > 0
  }
}
