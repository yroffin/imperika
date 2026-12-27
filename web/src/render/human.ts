import { BoxGeometry, BufferGeometry, Color, Float32BufferAttribute, SphereGeometry } from 'three'
import { CLOTH, type Finish, GLASS, LACQUER, LIGHT, LIMB, merge, METAL, type Paint, part, RUBBER, SHELL, SKIN, TINT } from './shine'

// A human (ADR 0018). Feet at height 0, facing +z, in tiles of 2 metres: 1.70 m, in a cell. Everyone has the same
// geometry, with every haircut in it; what is theirs goes with their instance.
export const HUMAN = 0.85

export const SKINS = 5
export const HAIRS = 4
export const HAIRCUTS = 3

export interface Look {
  /** Numbers of the theme, from 1. */
  readonly skin: number
  readonly hair: number
  /** 1 short, 2 long, 3 a bun. */
  readonly haircut: number
}

/** The look of a human, by their place in the crew: the three turn at their own pace, so that all are seen before one comes back. */
export function lookOf(place: number): Look {
  return { skin: (place % SKINS) + 1, hair: (place % HAIRS) + 1, haircut: (place % HAIRCUTS) + 1 }
}

export function humanBody(paint: Paint): BufferGeometry {
  const [boots, uniform, metal, dark, cyan] = ['boots', 'uniform', 'robot-metal', 'human-eye', 'robot'].map(paint) as [Color, Color, Color, Color, Color]
  const own = (geometry: BufferGeometry, colour: Color, finish: Finish) => tinted(geometry, 'own', colour, finish)
  // The colour of someone, whole or a little darker.
  const suit = (geometry: BufferGeometry, shade = 1) => tinted(geometry, 'suit', grey(shade), CLOTH)
  const skin = (geometry: BufferGeometry, shade = 1) => tinted(geometry, 'skin', grey(shade), SKIN)
  const hair = (geometry: BufferGeometry, haircut = 0) => tinted(geometry, 'hair', grey(1), HAIR, haircut)

  const pair = (side: number) => [
    // The boot: a sole, a foot and a shaft with a light edge.
    ...moving('foot', side, [
      own(ball(0.034, 0.012, 0.062, 10, 3).translate(side * 0.043, 0.012, 0.014), dark, RUBBER),
      own(ball(0.032, 0.034, 0.058, 12, 6).translate(side * 0.043, 0.036, 0.013), boots, LACQUER),
    ]),
    ...moving('leg', side, [
      own(stack([[0.03, 0.032, 0.036], [0.12, 0.034, 0.037], [0.126, 0.0325, 0.0355]], 12).translate(side * 0.043, 0, -0.003), boots, LACQUER),
      suit(stack([[0.11, 0.029, 0.032], [0.2, 0.034, 0.037], [0.245, 0.032, 0.035, 0, 0.003], [0.33, 0.038, 0.044], [0.4, 0.036, 0.046, -side * 0.006]], 12).translate(side * 0.042, 0, 0)),
      suit(ball(0.024, 0.03, 0.014, 8, 4).translate(side * 0.043, 0.242, 0.031), 0.6),
    ]),
    // The arm: a light shoulder, a sleeve, a cuff and a glove.
    own(ball(0.034, 0.03, 0.038, 12, 5, 0.55).rotateZ(-side * 0.5).translate(side * 0.084, 0.6, -0.004), uniform, SHELL),
    ...moving('arm', side, [
      suit(stack([[0.385, 0.018, 0.02, side * 0.1, 0.022], [0.44, 0.021, 0.023, side * 0.102, 0.012], [0.5, 0.021, 0.024, side * 0.1, 0], [0.57, 0.025, 0.029, side * 0.091, -0.004], [0.615, 0.024, 0.029, side * 0.08, -0.004]], 12)),
      own(stack([[0.376, 0.021, 0.023, side * 0.099, 0.024], [0.394, 0.022, 0.024, side * 0.1, 0.021]], 10), uniform, SHELL),
      own(ball(0.017, 0.029, 0.021, 8, 5).translate(side * 0.098, 0.354, 0.029), boots, CLOTH),
      own(ball(0.008, 0.016, 0.009, 6, 3).rotateX(-0.4).translate(side * 0.084, 0.362, 0.042), boots, CLOTH),
    ]),
    // The face.
    own(ball(0.0085, 0.0125, 0.005, 10, 4).translate(side * 0.024, 0.755, 0.0605), dark, GLASS),
    own(ball(0.0028, 0.0035, 0.002, 5, 3).translate(side * 0.024 + 0.003, 0.76, 0.0652), uniform, LIGHT),
    hair(new BoxGeometry(0.021, 0.0045, 0.005).rotateZ(-side * 0.08).rotateY(side * 0.35).translate(side * 0.025, 0.777, 0.0585)),
    skin(ball(0.008, 0.014, 0.01, 6, 4).translate(side * 0.062, 0.75, -0.002), 0.92),
  ]
  return merge([
    ...pair(-1),
    ...pair(1),
    suit(stack([[0.352, 0.03, 0.028], [0.368, 0.06, 0.044], [0.39, 0.073, 0.052], [0.44, 0.073, 0.054], [0.49, 0.062, 0.047], [0.56, 0.077, 0.055], [0.6, 0.077, 0.053], [0.632, 0.055, 0.042], [0.645, 0.033, 0.034]], 18)),
    // A light yoke on the chest and the back, the collar, the belt and its buckle.
    own(stack([[0.583, 0.0785, 0.0545], [0.588, 0.0805, 0.0565], [0.604, 0.079, 0.0555], [0.634, 0.057, 0.0445], [0.648, 0.036, 0.037]], 18), uniform, SHELL),
    own(stack([[0.64, 0.036, 0.037], [0.665, 0.037, 0.038, 0, 0.001], [0.667, 0.03, 0.031, 0, 0.001]], 14), boots, CLOTH),
    own(stack([[0.448, 0.073, 0.0545], [0.45, 0.0755, 0.057], [0.468, 0.071, 0.0545], [0.47, 0.067, 0.05]], 18), boots, LACQUER),
    own(new BoxGeometry(0.03, 0.02, 0.008).translate(0, 0.459, 0.056), metal, METAL),
    own(ball(0.009, 0.009, 0.004, 8, 3).translate(0.036, 0.585, 0.052), cyan, LIGHT),
    // The backpack: what tells the back from the front.
    own(ball(0.05, 0.075, 0.026, 14, 8, 1, 4).translate(0, 0.545, -0.066), uniform, SHELL),
    own(ball(0.034, 0.02, 0.01, 8, 4, 1, 4).translate(0, 0.52, -0.089), boots, RUBBER),
    own(ball(0.02, 0.005, 0.006, 8, 3).translate(0, 0.578, -0.0885), cyan, LIGHT),
    // The head, from the chin up.
    skin(stack([[0.63, 0.026, 0.027], [0.7, 0.025, 0.027]], 8), 0.9),
    skin(stack([[0.684, 0.016, 0.018, 0, 0.018], [0.69, 0.029, 0.034, 0, 0.014], [0.71, 0.046, 0.05, 0, 0.007], [0.74, 0.058, 0.06, 0, 0.002], [0.775, 0.062, 0.063], [0.81, 0.053, 0.055], [0.832, 0.03, 0.032]], 18)),
    skin(ball(0.0075, 0.011, 0.009, 6, 4).translate(0, 0.737, 0.063), 0.95),
    skin(smile().translate(0, 0.711, 0.0565), 0.55),
    // The hair everyone has leans back: the face stays free. Then one haircut each.
    hair(ball(0.064, 0.05, 0.035, 12, 6).translate(0, 0.763, -0.034)),
    hair(ball(0.067, 0.073, 0.071, 18, 6, 0.53).rotateX(-0.5).translate(0, 0.775, -0.004)),
    hair(ball(0.069, 0.074, 0.073, 18, 5, 0.44).rotateX(-0.12).rotateZ(-0.42).translate(0, 0.775, -0.003), 1),
    hair(ball(0.07, 0.082, 0.045, 14, 8, 1, 2.6).translate(0, 0.742, -0.03), 2),
    hair(ball(0.069, 0.074, 0.073, 18, 5, 0.44).rotateX(-0.08).rotateZ(0.38).translate(0, 0.775, -0.003), 2),
    hair(ball(0.032, 0.03, 0.032, 12, 7).translate(0, 0.813, -0.076), 3),
  ])
}

const HAIR: Finish = [0.5, 0, 0]

const grey = (shade: number) => new Color().setScalar(shade)

function tinted(geometry: BufferGeometry, tint: keyof typeof TINT, colour: Color, finish: Finish, cut = 0): BufferGeometry {
  const role = Array.from({ length: geometry.getAttribute('position').count }, () => [TINT[tint], cut, LIMB.none])
  return part(geometry, colour, finish).setAttribute('role', new Float32BufferAttribute(role.flat(), 3))
}

/** Makes parts move with a limb of a side, 1 or -1. */
function moving(limb: keyof typeof LIMB, side: number, parts: BufferGeometry[]): BufferGeometry[] {
  for (const one of parts) {
    const role = one.getAttribute('role')
    for (let i = 0; i < role.count; i++) role.setZ(i, side * LIMB[limb])
  }
  return parts
}

/** An ellipsoid, or its top only. A squareness over 2 gives a rounded box. */
function ball(x: number, y: number, z: number, around: number, up: number, share = 1, square = 2): BufferGeometry {
  const geometry = new SphereGeometry(1, around, up, 0, 2 * Math.PI, 0, Math.PI * share)
  if (square !== 2) {
    const at = geometry.getAttribute('position')
    for (let i = 0; i < at.count; i++) {
      const far = (Math.abs(at.getX(i)) ** square + Math.abs(at.getY(i)) ** square + Math.abs(at.getZ(i)) ** square) ** (-1 / square)
      at.setXYZ(i, at.getX(i) * far, at.getY(i) * far, at.getZ(i) * far)
    }
    geometry.computeVertexNormals()
  }
  return geometry.scale(x, y, z)
}

/** A mouth whose corners go up. */
function smile(): BufferGeometry {
  const mouth = ball(0.016, 0.0026, 0.003, 10, 3)
  const at = mouth.getAttribute('position')
  for (let i = 0; i < at.count; i++) at.setY(i, at.getY(i) + 18 * at.getX(i) ** 2)
  return mouth
}

type Ring = readonly [height: number, x: number, z: number, atX?: number, atZ?: number]

/** A limb, a torso or a head: ellipses from bottom to top. Both ends are open: they go into another part. */
function stack(rings: readonly Ring[], around: number): BufferGeometry {
  const positions: number[] = []
  const faces: number[] = []
  for (const [height, x, z, atX = 0, atZ = 0] of rings)
    for (let i = 0; i < around; i++) {
      const angle = (i / around) * 2 * Math.PI
      positions.push(atX + Math.sin(angle) * x, height, atZ + Math.cos(angle) * z)
    }
  for (let ring = 1; ring < rings.length; ring++)
    for (let i = 0; i < around; i++) {
      const [a, b] = [(ring - 1) * around + i, (ring - 1) * around + ((i + 1) % around)]
      faces.push(a, b, b + around, a, b + around, a + around)
    }
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3)).setIndex(faces)
  geometry.computeVertexNormals()
  return geometry
}
