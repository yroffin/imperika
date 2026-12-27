import { BoxGeometry, type BufferGeometry, CapsuleGeometry, type Color, CylinderGeometry, Float32BufferAttribute, SphereGeometry } from 'three'
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js'

// The shapes of who lives aboard, made of simple ones (ADR 0015). Feet at height 0, facing +z, in tiles of 2 metres:
// a human of 1.70 m, a robot of 80 cm. Both hold in a cell.
export const HUMAN = 0.85
export const ROBOT = 0.4

/** Gives a colour of the theme. */
type Paint = (name: string) => Color

export function humanBody(paint: Paint): BufferGeometry {
  const pair = (side: number) => [
    suit(new BoxGeometry(0.066, 0.34, 0.08).translate(side * 0.04, 0.2, 0)),
    part(new BoxGeometry(0.07, 0.05, 0.12).translate(side * 0.04, 0.025, 0.015), paint('boots')),
    suit(new CapsuleGeometry(0.025, 0.24, 3, 8).translate(side * 0.099, 0.51, 0)),
    part(new SphereGeometry(0.025, 8, 6).translate(side * 0.099, 0.35, 0), paint('skin')),
  ]
  return merge([
    ...pair(-1),
    ...pair(1),
    suit(new CapsuleGeometry(0.075, 0.18, 4, 12).scale(1.05, 1, 0.85).translate(0, 0.505, 0)),
    part(new CylinderGeometry(0.03, 0.03, 0.08, 8).translate(0, 0.68, 0), paint('skin')),
    part(new SphereGeometry(0.073, 14, 10).translate(0, 0.762, 0), paint('skin')),
    // Half a sphere leaning back: the face stays free.
    part(new SphereGeometry(0.082, 14, 7, 0, 2 * Math.PI, 0, Math.PI / 2).rotateX(-0.6).translate(0, 0.766, -0.004), paint('hair')),
  ])
}

export function robotBody(paint: Paint): BufferGeometry {
  const wheels = [-1, 1].flatMap((side) => [-0.06, 0.06].map((z) =>
    part(new CylinderGeometry(0.05, 0.05, 0.03, 12).rotateZ(Math.PI / 2).translate(side * 0.1, 0.05, z), paint('robot-dark'))))
  return merge([
    ...wheels,
    part(new BoxGeometry(0.17, 0.18, 0.21).translate(0, 0.16, 0), paint('robot')),
    part(new CylinderGeometry(0.03, 0.03, 0.05, 8).translate(0, 0.265, 0), paint('robot-dark')),
    part(new BoxGeometry(0.15, 0.12, 0.13).translate(0, ROBOT - 0.06, 0.01), paint('robot')),
    part(new BoxGeometry(0.13, 0.07, 0.02).translate(0, ROBOT - 0.06, 0.077), paint('robot-dark')),
    part(new SphereGeometry(0.028, 10, 8).translate(0, ROBOT - 0.06, 0.087), paint('robot-eye')),
  ])
}

const part = (geometry: BufferGeometry, colour: Color) => painted(geometry, [colour.r, colour.g, colour.b], 0)
/** What takes the colour of each one. */
const suit = (geometry: BufferGeometry) => painted(geometry, [1, 1, 1], 1)

function painted(geometry: BufferGeometry, colour: readonly number[], tinted: number): BufferGeometry {
  const { count } = geometry.getAttribute('position')
  geometry.setAttribute('color', new Float32BufferAttribute(Array.from({ length: count }, () => colour).flat(), 3))
  geometry.setAttribute('suit', new Float32BufferAttribute(new Array<number>(count).fill(tinted), 1))
  return geometry.deleteAttribute('uv')
}

/** One geometry, so one draw call. */
function merge(parts: BufferGeometry[]): BufferGeometry {
  const whole = mergeGeometries(parts)
  for (const one of parts) one.dispose()
  return whole
}
