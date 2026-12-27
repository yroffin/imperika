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

/** A material whose points say how each shines. */
export function shining(around: Texture): MeshStandardMaterial {
  const material = new MeshStandardMaterial({ vertexColors: true, envMap: around, envMapIntensity: 0.65 })
  material.onBeforeCompile = (shader) => {
    const replace = (code: string, chunk: string, by: string) => {
      const line = `#include <${chunk}>`
      if (!code.includes(line)) throw new Error('Three.js changed: bodies need another way to shine')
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
