import {
  BackSide, BoxGeometry, type BufferGeometry, type Color, Float32BufferAttribute, Mesh, MeshBasicMaterial, MeshStandardMaterial,
  PMREMGenerator, Scene, SphereGeometry, type Texture, type WebGLRenderer, type WebGLRenderTarget,
} from 'three'
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js'

// How bodies take the light (ADR 0017). It goes with their points, like their colours: a body of many materials is
// still one geometry, and all those alike one draw call.

/** Gives a colour of the theme. */
export type Paint = (name: string) => Color

/** How a part takes the light: roughness, metalness, and its own light. */
export type Finish = readonly [roughness: number, metalness: number, glow: number]
export const SHELL: Finish = [0.32, 0, 0]
export const LACQUER: Finish = [0.25, 0.35, 0]
export const METAL: Finish = [0.38, 0.85, 0]
export const RUBBER: Finish = [0.85, 0, 0]
export const GLASS: Finish = [0.12, 0.6, 0]
export const LIGHT: Finish = [0.4, 0, 1]
export const CLOTH: Finish = [0.7, 0, 0]
export const SKIN: Finish = [0.55, 0, 0]

export function part(geometry: BufferGeometry, { r, g, b }: Color, finish: Finish): BufferGeometry {
  const { count } = geometry.getAttribute('position')
  const each = (values: readonly number[]) => new Float32BufferAttribute(Array.from({ length: count }, () => values).flat(), 3)
  return geometry.setAttribute('color', each([r, g, b])).setAttribute('finish', each(finish)).deleteAttribute('uv')
}

/** One geometry, so one draw call. */
export function merge(parts: BufferGeometry[]): BufferGeometry {
  const whole = mergeGeometries(parts)
  for (const one of parts) one.dispose()
  return whole
}

/** Whose colour a point of a person takes: its own, that of their suit, skin or hair (ADR 0018). */
export const TINT = { own: 0, suit: 1, skin: 2, hair: 3 } as const
/** The limb a point of a person moves with. On the side of -x, the number is negative. */
export const LIMB = { none: 0, leg: 1, foot: 2, arm: 3 } as const

// What a person has more than a robot. Role is the tint, the haircut and the limb of a point. Stride is where they are
// in their two steps, as an angle, and how much they walk, from 0 to 1.
const PERSON = `
attribute vec3 role;
attribute vec3 skinTone;
attribute vec3 hairTone;
attribute float haircut;
attribute vec2 stride;

// Turns what is under a joint, at this height and depth: forwards when the angle is over 0.
void bend(inout vec3 at, inout vec3 facing, vec2 joint, float angle) {
  mat2 turn = mat2(cos(angle), -sin(angle), sin(angle), cos(angle));
  at.yz = joint + turn * (at.yz - joint);
  facing.yz = turn * facing.yz;
}

void walk(inout vec3 at, inout vec3 facing) {
  if (stride.y == 0.0) return;
  float limb = abs(role.z);
  float side = sign(role.z);
  float height = at.y;
  // From 1 to -1 at an even pace, or the feet on the floor would slip.
  float way = asin(0.85 * cos(stride.x)) / 1.016 * stride.y;
  float hip = 0.42 * way;
  if (limb > 2.5) {
    // An arm goes with the leg of the other side.
    float forward = side * way;
    bend(at, facing, vec2(0.5, 0.0), (0.28 + 0.18 * forward) * stride.y * (1.0 - smoothstep(0.47, 0.53, height)));
    bend(at, facing, vec2(0.6, -0.004), 0.42 * forward);
  } else if (limb > 0.5) {
    // The knee bends while the foot is in the air, and the foot stays flat on the floor.
    float knee = 0.95 * max(0.0, side * sin(stride.x)) * stride.y;
    float thigh = 0.4 * knee - side * hip;
    if (limb > 1.5) bend(at, facing, vec2(0.05, 0.0), 0.7 * knee - thigh);
    bend(at, facing, vec2(0.245, 0.0), -knee * (1.0 - smoothstep(0.215, 0.275, height)));
    bend(at, facing, vec2(0.4, 0.0), thigh);
  }
  // Legs apart are less high: the body goes down with them.
  at.y -= 0.35 * (1.0 - cos(hip));
}
`
// The colour of the suit is the one of the instance.
const OWN_COLOURS = 'if (role.x != 1.0) vColor.rgb = role.x < 0.5 ? color : color * (role.x < 2.5 ? skinTone : hairTone);'
const OWN_STEPS = 'vec3 walked = position;\nwalk(walked, objectNormal);'
// A haircut not worn has all its points at the same place: it is not drawn.
const OWN_SHAPE = 'transformed = role.y > 0.5 && abs(role.y - haircut) > 0.5 ? vec3(0.0, 0.7, 0.0) : walked;'

/** The material of who lives aboard: each point says how it shines. A person also has their own colours and haircut, and walks. */
export function shining(around: Texture, person = false): MeshStandardMaterial {
  const material = new MeshStandardMaterial({ vertexColors: true, envMap: around, envMapIntensity: 0.65 })
  // Without it, Three.js compares the text of the function below, which is the same for all, and may mix them up.
  material.customProgramCacheKey = () => (person ? 'person' : 'machine')
  material.onBeforeCompile = (shader) => {
    const replace = (code: string, chunk: string, by: string) => {
      const line = `#include <${chunk}>`
      if (!code.includes(line)) throw new Error('Three.js changed: bodies need another way to shine')
      return code.replace(line, `${line}\n${by}`)
    }
    shader.vertexShader = `attribute vec3 finish;\nvarying vec3 vFinish;\n${replace(shader.vertexShader, 'color_vertex', 'vFinish = finish;')}`
    if (person) {
      const coloured = replace(shader.vertexShader, 'color_vertex', OWN_COLOURS)
      shader.vertexShader = `${PERSON}${replace(replace(coloured, 'beginnormal_vertex', OWN_STEPS), 'begin_vertex', OWN_SHAPE)}`
    }
    let fragment = replace(shader.fragmentShader, 'roughnessmap_fragment', 'roughnessFactor = vFinish.x;')
    fragment = replace(fragment, 'metalnessmap_fragment', 'metalnessFactor = vFinish.y;')
    // What gives its own light takes none: it is the same in the shade.
    fragment = replace(fragment, 'emissivemap_fragment', 'totalEmissiveRadiance += diffuseColor.rgb * vFinish.z;\ndiffuseColor.rgb *= 1.0 - vFinish.z;')
    shader.fragmentShader = `varying vec3 vFinish;\n${fragment}`
  }
  return material
}

/** What the bodies reflect: a dim sky, a large lamp above and two at the sides. Made once, when the view opens. */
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
