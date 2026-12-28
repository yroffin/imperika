import { BufferGeometry, Float32BufferAttribute, LineSegments, ShaderMaterial } from 'three'
import type { Seen, Speed } from '../api/contract'
import { themeColour } from './palette'

/** How fast the ship seems to go at each speed, and how long a streak is, in tiles. */
const PACES: Record<Speed, number> = { slow: 4.5, cruise: 9, fast: 18, ultra: 72 }
/** How gently the pace changes: almost all is done in 2 seconds. */
const GENTLY = 2
const STREAK = 1.6
/** The dust is a tube along the ship, as long as this. What leaves by the stern comes back by the bow. */
export const LONG = 200
const WIDE = 60
const COUNT = 700
/** As much for each part of the way around: what is above the ship goes on where the rest ends. */
const ABOVE = 570
/** How far under the floor the camera is when all the dust above is seen, in radians. */
const SEEN = (5 * Math.PI) / 180

/** Where the streaks start, along the ship and across it. None is in the way of the ship, nor of its Vigil. Those above come last. */
export function grains(depth: number, chance: () => number = Math.random): { x: number; y: number; z: number; above: boolean }[] {
  // The Vigil is 5 high and a little wider than the deck.
  const [high, wide] = [6, depth * 0.72 + 1]
  return Array.from({ length: COUNT + ABOVE }, (_, i) => {
    // Around the lower half, and a little higher. Then the rest, which would be in front of the deck seen from above.
    const above = i >= COUNT
    const angle = above ? Math.PI * (1.05 + chance() * 0.9) : Math.PI * (-0.05 + chance() * 1.1)
    const far = 1 + chance() ** 1.5 * (WIDE / wide - 1)
    return { x: chance() * LONG, y: -Math.sin(angle) * high * far, z: depth / 2 + Math.cos(angle) * wide * far, above }
  })
}

/** The speed at which the dust goes by: only on the way or during a jump, and while the world is known to go on. Null when it is still. */
export function paceOf({ voyage, course, jump }: Pick<Seen, 'voyage' | 'course' | 'jump'>, connected: boolean, reducedMotion: boolean): Speed | null {
  if (!connected || reducedMotion) return null
  if (jump.can === 'jumping') return 'ultra' // whatever the speed of the ark
  return voyage && voyage.left !== null ? course.speed : null
}

/** Dust going by, all in one draw call: the shader moves it. It is what tells that the ship is under way. */
export class Dust {
  readonly mesh: LineSegments
  readonly #gone = { value: 0 }
  /** The pace shown, null while it is still. */
  #pace: number | null = null
  /** How much of the dust above is seen, from 0 to 1. */
  readonly #under = { value: 0 }

  /** Around a deck of this size, in tiles. */
  constructor(width: number, depth: number) {
    const all = grains(depth)
    const geometry = new BufferGeometry()
      .setAttribute('position', new Float32BufferAttribute(all.flatMap(({ x, y, z }) => [x, y, z, x, y, z]), 3))
      .setAttribute('tail', new Float32BufferAttribute(all.flatMap(() => [0, 1]), 1))
      .setAttribute('above', new Float32BufferAttribute(all.flatMap(({ above }) => (above ? [1, 1] : [0, 0])), 1))
    this.mesh = new LineSegments(geometry, new ShaderMaterial({
      uniforms: { gone: this.#gone, under: this.#under, middle: { value: width / 2 }, colour: { value: themeColour('star') } },
      vertexShader: `
        attribute float tail;
        attribute float above;
        uniform float under;
        uniform float gone;
        uniform float middle;
        varying float vSeen;
        void main() {
          float along = mod(position.x - gone, ${LONG.toFixed(1)}) - ${(LONG / 2).toFixed(1)};
          // It comes and goes slowly at both ends, and thins out behind.
          vSeen = (1.0 - smoothstep(${(LONG * 0.25).toFixed(1)}, ${(LONG * 0.48).toFixed(1)}, abs(along))) * (1.0 - tail) * mix(1.0, under, above);
          gl_Position = projectionMatrix * modelViewMatrix * vec4(middle + along + tail * ${STREAK.toFixed(1)}, position.yz, 1.0);
        }`,
      fragmentShader: `
        uniform vec3 colour;
        varying float vSeen;
        void main() {
          gl_FragColor = vec4(colour, 0.55 * vSeen);
          #include <colorspace_fragment>
        }`,
      transparent: true,
      depthWrite: false,
    }))
    this.mesh.frustumCulled = false // the shader moves it
  }

  /** Takes the tilt of the camera: the dust above is only seen from under the floor. */
  seenFrom(tilt: number): void {
    this.#under.value = Math.min(1, Math.max(0, -tilt / SEEN))
  }

  /** Goes by at the pace of a speed, or not at all. */
  advance(seconds: number, speed: Speed | null): void {
    if (speed === null) {
      this.#pace = null
      return
    }
    const pace = PACES[speed]
    this.#pace = this.#pace === null ? pace : this.#pace + (pace - this.#pace) * Math.min(1, seconds * GENTLY)
    this.#gone.value = (this.#gone.value + seconds * this.#pace) % LONG
  }
}
