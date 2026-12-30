import { BufferAttribute, BufferGeometry, Points, ShaderMaterial } from 'three'
import type { Paint } from './shine'

// The stars (ADR 0022): made by assets/sky, in one file. The lights and tints in it go from 0 to 1.

export function readSky(file: ArrayBuffer): BufferGeometry {
  const head = new DataView(file)
  if (file.byteLength < 8 || head.getUint32(0, false) !== 0x53544152) throw new Error('The sky is not a file of stars')
  const count = head.getUint32(4, true)
  if (file.byteLength !== 8 + 8 * count) throw new Error('The file of the sky is cut')
  return new BufferGeometry()
    .setAttribute('position', new BufferAttribute(new Int16Array(file, 8, 3 * count), 3, true))
    .setAttribute('light', new BufferAttribute(new Uint8Array(file, 8 + 6 * count, count), 1, true))
    .setAttribute('tint', new BufferAttribute(new Uint8Array(file, 8 + 7 * count, count), 1, true))
}

export type Stars = Points<BufferGeometry, ShaderMaterial>

/** All the stars, in one draw call. They only turn as a whole, with the camera and with the bow. */
export function starry(geometry: BufferGeometry, paint: Paint): Stars {
  const stars = new Points(geometry, new ShaderMaterial({
    uniforms: {
      ratio: { value: 1 }, // the pixels of the screen for one of the page
      seen: { value: 1 }, // from 0 to 1, when the system changes
      blue: { value: paint('star-blue') },
      white: { value: paint('star-white') },
      orange: { value: paint('star-orange') },
    },
    vertexShader: `
      attribute float light;
      attribute float tint;
      uniform float ratio;
      uniform float seen;
      uniform vec3 blue;
      uniform vec3 white;
      uniform vec3 orange;
      varying vec4 vColour;
      void main() {
        vec3 colour = tint < 0.5 ? mix(blue, white, tint * 2.0) : mix(white, orange, tint * 2.0 - 1.0);
        vColour = vec4(colour, seen * min(1.0, 0.35 + 1.6 * light));
        gl_PointSize = ratio * (1.7 + 8.0 * light * light);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }`,
    fragmentShader: `
      varying vec4 vColour;
      void main() {
        // Round, and soft at the edge.
        float seen = 1.0 - smoothstep(0.2, 0.5, length(gl_PointCoord - 0.5));
        gl_FragColor = vec4(vColour.rgb, vColour.a * seen);
        #include <colorspace_fragment>
      }`,
    transparent: true,
    depthTest: false,
    depthWrite: false,
  }))
  stars.frustumCulled = false // they are all around
  return stars
}

export async function bringSky(address: string, paint: Paint, signal: AbortSignal): Promise<Stars> {
  const answer = await fetch(address, { signal })
  if (!answer.ok) throw new Error(`The sky did not come: ${answer.status}`)
  return starry(readSky(await answer.arrayBuffer()), paint)
}
