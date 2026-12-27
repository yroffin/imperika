import {
  BackSide, BoxGeometry, BufferGeometry, type Color, CylinderGeometry, Float32BufferAttribute, LatheGeometry, Mesh, MeshBasicMaterial, MeshStandardMaterial,
  PMREMGenerator, Scene, SphereGeometry, type Texture, Vector2, type WebGLRenderer, type WebGLRenderTarget,
} from 'three'
import { merge, type Paint } from './bodies'

// A robot (ADR 0017): an egg leaning forward on two large wheels, a visor and one eye. Its shapes are made here, its
// colours are in the theme, and how each part shines goes with its points: all the robots are one draw call.

/** How a part takes the light: roughness, metalness, and its own light. */
type Finish = readonly [roughness: number, metalness: number, glow: number]
const SHELL: Finish = [0.32, 0, 0]
const LACQUER: Finish = [0.25, 0.35, 0]
const METAL: Finish = [0.38, 0.85, 0]
const RUBBER: Finish = [0.85, 0, 0]
const GLASS: Finish = [0.12, 0.6, 0]
const LIGHT: Finish = [0.4, 0, 1]

/** The egg, before it leans: its foot above the floor, its height, and its radius. */
const FOOT = 0.045
const TALL = 0.325
const RADIUS = 0.1
const LEAN = 0.13

/** The radius of the egg at a height from 0 to 1: wider at the bottom. */
const girth = (height: number) => 2 * RADIUS * Math.sqrt(Math.max(0, height * (1 - height))) * (1 + 0.2 * (1 - 2 * height))

export function robotBody(paint: Paint): BufferGeometry {
  const [shell, cyan, trim, dark, metal, eye] = ['robot-shell', 'robot', 'robot-trim', 'robot-dark', 'robot-metal', 'robot-eye'].map(paint) as [Color, Color, Color, Color, Color, Color]
  const egg = Array.from({ length: 15 }, (_, i) => {
    const height = (1 - Math.cos((i / 14) * Math.PI)) / 2
    return new Vector2(girth(height), height * TALL)
  })
  const belt = [[0.29, -0.002], [0.3, 0.004], [0.345, 0.004], [0.355, -0.002]].map(([height = 0, out = 0]) => new Vector2(girth(height) + out, height * TALL))
  const leaning = [
    part(new LatheGeometry(egg, 26), shell, SHELL),
    part(new LatheGeometry(belt, 26), trim, LACQUER),
    // The face: a metal rim, the glass, and the eye off centre.
    part(pad({ height: 0.665, wide: 1.2, tall: 0.054, lift: 0.0035 }), metal, METAL),
    part(pad({ height: 0.665, wide: 1.13, tall: 0.047, lift: 0.0075 }), dark, GLASS),
    part(pad({ around: 0.3, height: 0.67, wide: 0.27, tall: 0.032, lift: 0.0095, square: 2 }), cyan, [0.4, 0, 0.55]),
    part(pad({ around: 0.3, height: 0.67, wide: 0.2, tall: 0.0245, lift: 0.0115, square: 2 }), eye, LIGHT),
    // The hatch, and its handle.
    part(pad({ height: 0.175, wide: 0.42, tall: 0.026, lift: 0.003 }), metal, METAL),
    part(pad({ height: 0.175, wide: 0.37, tall: 0.022, lift: 0.005 }), shell, SHELL),
    part(pad({ height: 0.21, wide: 0.13, tall: 0.004, lift: 0.0075 }), dark, METAL),
    // The vents, at the back.
    ...[0.5, 0.565, 0.63].map((height) => part(pad({ around: Math.PI, height, wide: 0.5, tall: 0.0065, lift: 0.003 }), dark, METAL)),
    // The light on the top, and the fin behind it.
    part(new CylinderGeometry(0.017, 0.021, 0.008, 12).translate(0, TALL, 0), metal, METAL),
    part(new SphereGeometry(0.013, 10, 3, 0, 2 * Math.PI, 0, Math.PI / 2).translate(0, TALL + 0.003, 0), eye, LIGHT),
    part(new CylinderGeometry(0.008, 0.022, 0.075, 8).scale(0.3, 1, 1).rotateX(-0.5).translate(0, TALL - 0.011, -0.045), trim, LACQUER),
  ]
  for (const one of leaning) one.rotateX(LEAN).translate(0, FOOT, -0.018)
  const sides = [-1, 1].flatMap((side) => [
    ...wheel(0.07, 0.034, side * 0.1, 0, dark, metal),
    part(new SphereGeometry(0.079, 16, 5, 0, 2 * Math.PI, 0, Math.PI * 0.47).scale(0.31, 1, 1).rotateX(-0.25).translate(side * 0.1, 0.073, 0), cyan, LACQUER),
  ])
  return merge([
    ...leaning,
    ...sides,
    ...wheel(0.028, 0.022, 0, -0.088, dark, metal),
    part(new BoxGeometry(0.012, 0.05, 0.014).rotateX(0.5).translate(0, 0.058, -0.076), metal, METAL),
  ])
}

/** A tyre with rounded edges, and its hub. */
function wheel(radius: number, wide: number, x: number, z: number, dark: Color, metal: Color): BufferGeometry[] {
  const half = wide / 2
  const tyre = [[0, -half], [radius * 0.8, -half], [radius, -half * 0.5], [radius, half * 0.5], [radius * 0.8, half], [0, half]].map(([r, y]) => new Vector2(r, y))
  return [
    part(new LatheGeometry(tyre, x ? 18 : 10).rotateZ(Math.PI / 2).translate(x, radius, z), dark, RUBBER),
    part(new CylinderGeometry(radius * 0.5, radius * 0.5, wide + 0.003, x ? 14 : 10).rotateZ(Math.PI / 2).translate(x, radius, z), metal, METAL),
  ]
}

interface Pad {
  /** Its middle: an angle around the egg, 0 at the front, and a height from 0 to 1. */
  readonly around?: number
  readonly height: number
  /** Half its width, as an angle, and half its height. */
  readonly wide: number
  readonly tall: number
  /** How far it stands out of the egg. */
  readonly lift: number
  /** 2 for an oval, more for a rounded rectangle. */
  readonly square?: number
}

/** A plate that follows the egg, with a rounded rim that goes back into it. */
function pad({ around = 0, height, wide, tall, lift, square = 4 }: Pad): BufferGeometry {
  // Few triangles where nobody sees them. Only what goes far around the egg has to bend in its middle.
  const bends = wide > 1
  const sides = bends ? 28 : square === 2 ? 20 : 14
  const rim = [...(bends ? [[0.45, lift]] : []), [0.88, lift], [0.97, lift * 0.7], [1, -0.002]] as [share: number, out: number][]
  const positions: number[] = []
  const faces: number[] = []
  const put = (right: number, up: number, out: number) => {
    const at = height + (up * tall) / TALL
    const radius = girth(at) + out
    const angle = around + right * wide
    positions.push(radius * Math.sin(angle), at * TALL, radius * Math.cos(angle))
  }
  put(0, 0, lift)
  rim.forEach(([share, out], ring) => {
    for (let i = 0; i < sides; i++) {
      const [cos, sin] = [Math.cos((i / sides) * 2 * Math.PI), Math.sin((i / sides) * 2 * Math.PI)]
      const far = share / (Math.abs(cos) ** square + Math.abs(sin) ** square) ** (1 / square)
      put(cos * far, sin * far, out)
      const [here, next] = [1 + ring * sides + i, 1 + ring * sides + ((i + 1) % sides)]
      if (ring === 0) faces.push(0, here, next)
      else faces.push(here - sides, here, next, here - sides, next, next - sides)
    }
  })
  const geometry = new BufferGeometry().setAttribute('position', new Float32BufferAttribute(positions, 3)).setIndex(faces)
  geometry.computeVertexNormals()
  return geometry
}

function part(geometry: BufferGeometry, { r, g, b }: Color, finish: Finish): BufferGeometry {
  const { count } = geometry.getAttribute('position')
  const each = (values: readonly number[]) => new Float32BufferAttribute(Array.from({ length: count }, () => values).flat(), 3)
  return geometry.setAttribute('color', each([r, g, b])).setAttribute('finish', each(finish)).deleteAttribute('uv')
}

/** The material of the robots: each point says how it shines. */
export function robotMaterial(around: Texture): MeshStandardMaterial {
  const material = new MeshStandardMaterial({ vertexColors: true, envMap: around, envMapIntensity: 0.65 })
  material.onBeforeCompile = (shader) => {
    const replace = (code: string, chunk: string, by: string) => {
      const line = `#include <${chunk}>`
      if (!code.includes(line)) throw new Error('Three.js changed: the robots need another way to shine')
      return code.replace(line, `${line}\n${by}`)
    }
    shader.vertexShader = `attribute vec3 finish;\nvarying vec3 vFinish;\n${replace(shader.vertexShader, 'color_vertex', 'vFinish = finish;')}`
    let fragment = replace(shader.fragmentShader, 'roughnessmap_fragment', 'roughnessFactor = vFinish.x;')
    fragment = replace(fragment, 'metalnessmap_fragment', 'metalnessFactor = vFinish.y;')
    // What gives its own light takes none: it is the same in the shade.
    fragment = replace(fragment, 'emissivemap_fragment', 'totalEmissiveRadiance += diffuseColor.rgb * vFinish.z;\ndiffuseColor.rgb *= 1.0 - vFinish.z;')
    shader.fragmentShader = `varying vec3 vFinish;\n${fragment}`
  }
  return material
}

/** What the robots reflect: a dim sky, a large lamp above and two at the sides. Made once, when the view opens. */
export function reflections(renderer: WebGLRenderer, paint: Paint): WebGLRenderTarget {
  const scene = new Scene()
  const glowing = (name: string, strength: number) => new MeshBasicMaterial({ color: paint(name).multiplyScalar(strength), side: BackSide })
  const lamp = (strength: number, x: number, y: number, z: number, wide: number, tall: number, deep: number) => {
    const mesh = new Mesh(new BoxGeometry(wide, tall, deep), glowing('sunlight', strength))
    mesh.position.set(x, y, z)
    // Seen from outside, by a camera at the centre.
    mesh.geometry.scale(-1, 1, 1)
    return mesh
  }
  scene.add(
    new Mesh(new SphereGeometry(20, 16, 12), glowing('ambient', 0.35)),
    lamp(9, 2, 8, 3, 7, 0.2, 3),
    lamp(5, 9, 3, -2, 0.2, 3, 5),
    lamp(3, -8, 3, 6, 4, 3, 0.2),
  )
  const generator = new PMREMGenerator(renderer)
  const made = generator.fromScene(scene, 0.02)
  generator.dispose()
  scene.traverse((object) => {
    if (!(object instanceof Mesh)) return
    object.geometry.dispose()
    object.material.dispose()
  })
  return made
}
