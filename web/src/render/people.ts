import {
  type BufferAttribute, BufferGeometry, ClampToEdgeWrapping, type Color, CustomBlending, DataTexture, DoubleSide, HalfFloatType, InterleavedBuffer,
  InterleavedBufferAttribute, LinearFilter, LinearMipmapLinearFilter, MeshStandardMaterial, BufferAttribute as Points, RGBAFormat, SRGBColorSpace, Texture, OneFactor, ZeroFactor,
} from 'three'
import { waitAfter } from '../retry'
import type { Paint } from './shine'

// The people (ADR 0021): made by assets/crew, in one glTF file. We read only what that script writes, so a few lines do.

/** As tall as a human is, more or less a few centimetres, in tiles of 2 metres: 1.70 m. Feet at height 0, facing +z. */
export const HUMAN = 0.85
/** How many skins and hairs the theme has. */
export const SKINS = 5
export const HAIRS = 4

/** Whose colour a point takes, as assets/crew/make.py numbers them. */
export const TONE = { own: 0, suit: 1, skin: 2, boots: 3, light: 4, personal: 5, hair: 6 } as const

interface Accessor { bufferView: number; componentType: number; count: number; type: string; normalized?: boolean }
interface File {
  asset: { extras: { bones: string[]; moves: number[]; steps: number; resting: number; near: number[]; haircuts: number[] } }
  meshes: { name: string; primitives: [{ attributes: Record<string, number>; indices: number }] }[]
  accessors: Accessor[]
  bufferViews: { byteOffset: number; byteLength: number; byteStride?: number }[]
  images: { name: string; bufferView: number }[]
}

/** What the file holds, still away from the graphics card. */
export interface People {
  /** One for each of the people: they share all but their shape. Each geometry has two lists of faces, one after the other:
   * for up close, and for afar. */
  readonly bodies: readonly BufferGeometry[]
  /** One for each haircut, made for the head of one of the people. */
  readonly hairs: readonly BufferGeometry[]
  /** For each of the people: three rows of four numbers of 16 bits for each bone, at each moment of two steps, the first
   * again, then the same for their rest. */
  readonly moves: readonly Uint16Array[]
  readonly bones: readonly string[]
  /** The moments of two steps, and of a rest. */
  readonly steps: number
  readonly resting: number
  readonly pictures: ReadonlyMap<string, Uint8Array<ArrayBuffer>>
}

/** For each haircut, whose head it is made for. The file says the same, and a test compares them. */
export const HAIRCUT_OF = [0, 0, 1, 1, 2, 3] as const

/** Who is seen for a human: one of the people, a haircut, and the numbers of a skin and a hair in the theme. */
export interface Look {
  readonly body: number
  readonly haircut: number
  readonly skin: number
  readonly hair: number
}
const look = (haircut: 0 | 1 | 2 | 3 | 4 | 5, skin: number, hair: number): Look => ({ body: HAIRCUT_OF[haircut], haircut, skin, hair })
// The first crew, in order: chosen by eye, for a name and a look to go together.
const CREW = [
  look(0, 3, 2), look(2, 1, 1), look(4, 4, 1), look(5, 5, 1), look(1, 1, 3), look(3, 5, 2),
  look(4, 2, 2), look(5, 3, 1), look(0, 5, 1), look(2, 3, 4), look(4, 5, 1), look(5, 2, 4),
]
/** The look of a human, by their place in the crew: always the same. */
export function seenAs(place: number): Look {
  const chosen = CREW[place]
  if (chosen) return chosen
  const haircut = (place % HAIRCUT_OF.length) as 0 | 1 | 2 | 3 | 4 | 5
  return look(haircut, (place % SKINS) + 1, (Math.floor(place / HAIRCUT_OF.length) % HAIRS) + 1)
}

const KINDS = { 5120: Int8Array, 5121: Uint8Array, 5122: Int16Array, 5123: Uint16Array, 5125: Uint32Array, 5126: Float32Array }
const SIZES: Record<string, number> = { SCALAR: 1, VEC2: 2, VEC3: 3, VEC4: 4 }
const NAMES: Record<string, string> = { POSITION: 'position', NORMAL: 'normal', TEXCOORD_0: 'uv', JOINTS_0: 'joints', WEIGHTS_0: 'weights', _TONE: 'tone' }

export function readPeople(file: ArrayBuffer): People {
  const head = new DataView(file)
  if (head.getUint32(0, true) !== 0x46546c67) throw new Error('The crew is not a glTF file')
  const length = head.getUint32(12, true)
  const json = JSON.parse(new TextDecoder().decode(new Uint8Array(file, 20, length))) as File
  const start = 28 + length
  const view = (index: number) => {
    const one = json.bufferViews[index]
    if (!one) throw new Error('The file of the crew is cut')
    return one
  }
  const values = (index: number) => {
    const one = json.accessors[index]
    const Kind = KINDS[one?.componentType as keyof typeof KINDS]
    if (!one || !Kind) throw new Error('The file of the crew is of another kind')
    const { byteOffset, byteLength, byteStride } = view(one.bufferView)
    const array = new Kind(file, start + byteOffset, byteLength / Kind.BYTES_PER_ELEMENT)
    return { one, array, size: SIZES[one.type] ?? 1, stride: (byteStride ?? 0) / Kind.BYTES_PER_ELEMENT }
  }
  // Two meshes that share an attribute in the file share it on the graphics card too.
  const known = new Map<number, BufferAttribute | InterleavedBufferAttribute>()
  const attribute = (index: number): BufferAttribute | InterleavedBufferAttribute => {
    const same = known.get(index)
    if (same) return same
    const { one, array, size, stride } = values(index)
    const normalized = one.normalized ?? false
    const made = stride ? new InterleavedBufferAttribute(new InterleavedBuffer(array, stride), size, 0, normalized) : new Points(array, size, normalized)
    known.set(index, made)
    return made
  }
  const { bones, moves, steps, resting, near } = json.asset.extras
  const lists = [...new Set(json.meshes.map(({ primitives: [{ indices }] }) => indices))]
  const meshes = (kind: string) => json.meshes.filter(({ name }) => name.startsWith(kind)).map(({ primitives: [{ attributes, indices }] }) => {
    const geometry = new BufferGeometry().setIndex(attribute(indices) as BufferAttribute)
    geometry.userData.near = 3 * (near[lists.indexOf(indices)] ?? 0)
    seenFrom(geometry, false)
    for (const [key, index] of Object.entries(attributes)) geometry.setAttribute(NAMES[key] ?? key, attribute(index))
    return geometry
  })
  const pictures = json.images.map(({ name, bufferView }) => {
    const { byteOffset, byteLength } = view(bufferView)
    return [name, new Uint8Array(file, start + byteOffset, byteLength)] as const
  })
  return { bodies: meshes('body'), hairs: meshes('hair'), moves: moves.map((one) => values(one).array as Uint16Array), bones, steps, resting, pictures: new Map(pictures) }
}

/** Chooses the faces drawn: few of them from afar. */
export function seenFrom(geometry: BufferGeometry, afar: boolean): void {
  const near = geometry.userData.near as number
  if (afar) geometry.setDrawRange(near, (geometry.index?.count ?? near) - near)
  else geometry.setDrawRange(0, near)
}

/** The bones of each moment as a picture: one row for a moment, three points for a bone. */
function movesPicture(moves: Uint16Array, { bones, steps, resting }: People): Texture {
  const picture = new DataTexture(moves, 3 * bones.length, steps + resting + 2, RGBAFormat, HalfFloatType)
  picture.magFilter = picture.minFilter = LinearFilter // between two moments, the card finds the middle by itself
  picture.wrapS = picture.wrapT = ClampToEdgeWrapping
  picture.needsUpdate = true
  return picture
}

async function picture(people: People, name: string, colours: boolean): Promise<Texture> {
  const file = people.pictures.get(name)
  if (!file) throw new Error(`The crew has no picture ${name}`)
  const made = new Texture(await createImageBitmap(new Blob([file], { type: 'image/webp' }), { colorSpaceConversion: 'none', premultiplyAlpha: 'none' }))
  if (colours) made.colorSpace = SRGBColorSpace
  made.flipY = false
  made.minFilter = LinearMipmapLinearFilter
  made.anisotropy = 4
  made.needsUpdate = true
  return made
}

/** Something to show for those who have it: a body or a haircut. */
export interface Part {
  readonly geometry: BufferGeometry
  readonly material: MeshStandardMaterial
}
export interface Clothed {
  readonly bodies: readonly Part[]
  readonly hairs: readonly Part[]
  dispose(): void
}

/** Brings the people. Around is what they reflect. */
export async function bringPeople(address: string, around: Texture, paint: Paint, signal: AbortSignal): Promise<Clothed> {
  const answer = await fetch(address, { signal })
  if (!answer.ok) throw new Error(`The crew did not come: ${answer.status}`)
  const people = readPeople(await answer.arrayBuffer())
  const each = (kind: string, many: readonly BufferGeometry[]) => Promise.all(many.map((_, i) => picture(people, `${kind}-${i + 1}`, true)))
  const [detail, masks, relief, skins, hairs] = await Promise.all([
    picture(people, 'detail', true), picture(people, 'masks', false), picture(people, 'relief', false), each('skin', people.bodies), each('hair', people.hairs),
  ])
  const moves = people.moves.map((one) => movesPicture(one, people))
  const dressed = (material: MeshStandardMaterial, body: number, worn: Worn | null) => dress(material, people, moves[body] ?? null, paint, worn)
  const clothed = {
    bodies: people.bodies.map((geometry, i) => ({
      geometry, material: dressed(new MeshStandardMaterial({ map: detail, normalMap: relief, envMap: around, envMapIntensity: 0.65 }), i, { masks, skin: skins[i] ?? null }),
    })),
    // Hair is thin sheets with holes, seen from both sides. Their edges are softened by the smoothing of the screen, and
    // the canvas stays opaque under them, or the page would show through.
    hairs: people.hairs.map((geometry, i) => ({
      geometry, material: dressed(new MeshStandardMaterial({ map: hairs[i] ?? null, envMap: around, envMapIntensity: 0.4, alphaToCoverage: true, blending: CustomBlending, blendSrc: OneFactor, blendDst: ZeroFactor, blendSrcAlpha: ZeroFactor, blendDstAlpha: OneFactor, side: DoubleSide }), HAIRCUT_OF[i] ?? 0, null),
    })),
  }
  const parts = [...clothed.bodies, ...clothed.hairs]
  return { ...clothed, dispose: () => { for (const one of [detail, masks, relief, ...skins, ...hairs, ...moves, ...parts.flatMap(({ geometry, material }) => [geometry, material])]) one.dispose() } }
}

/** Tries until it is done, waiting more and more. Says when it failed. Gives nothing once it is no longer wanted. */
export async function insist<T>(bring: () => Promise<T>, onFailure: (error: unknown) => void, signal: AbortSignal): Promise<T | null> {
  for (let failures = 1; !signal.aborted; failures++) {
    try {
      return await bring()
    } catch (error) {
      if (signal.aborted) return null
      onFailure(error)
      await new Promise((resolve) => setTimeout(resolve, waitAfter(failures)))
    }
  }
  return null
}

/** What a body has more than hair: where the suit takes which colour, and the skin, on a sheet of its own. */
interface Worn {
  readonly masks: Texture
  readonly skin: Texture | null
}

// Stride is where they are in their two steps, as an angle, how much they walk, from 0 to 1, and where they are in their
// rest, from 0 to 1.
const MOVES = `
attribute vec4 joints;
attribute vec4 weights;
attribute vec4 tone;
attribute vec3 skinTone;
attribute vec3 hairTone;
attribute vec3 stride;
uniform highp sampler2D moves;
uniform vec3 uniformTone;
uniform vec3 bootsTone;
uniform vec3 lightTone;
varying vec3 vBase;
varying vec3 vOwn;
varying vec2 vShine;

vec4 row(float which, float moment, float standing) {
  float across = (which + 0.5) / BONES;
  // One reading is enough for who only stands or only walks, and it is most of the cost of a point.
  if (stride.y < 0.005) return texture2D(moves, vec2(across, standing));
  if (stride.y > 0.995) return texture2D(moves, vec2(across, moment));
  return mix(texture2D(moves, vec2(across, standing)), texture2D(moves, vec2(across, moment)), stride.y);
}
void carry(inout vec3 at, inout vec3 facing) {
  float moment = (fract(stride.x / 6.2831853) * STEPS + 0.5) / (STEPS + RESTING + 2.0);
  float standing = (STEPS + 1.0 + stride.z * RESTING + 0.5) / (STEPS + RESTING + 2.0);
  vec4 a = vec4(0.0), b = vec4(0.0), c = vec4(0.0);
  for (int i = 0; i < 4; i++) {
    if (weights[i] == 0.0) continue;
    float bone = joints[i] * 3.0;
    a += weights[i] * row(bone, moment, standing);
    b += weights[i] * row(bone + 1.0, moment, standing);
    c += weights[i] * row(bone + 2.0, moment, standing);
  }
  vec4 whole = vec4(at, 1.0);
  at = vec3(dot(a, whole), dot(b, whole), dot(c, whole));
  facing = vec3(dot(a.xyz, facing), dot(b.xyz, facing), dot(c.xyz, facing));
}
`
const TONES = `
vBase = tone.x < 0.5 ? vec3(1.0) : tone.x < 1.5 ? uniformTone : tone.x < 2.5 ? skinTone : tone.x < 3.5 ? bootsTone : tone.x < 4.5 ? lightTone : tone.x < 5.5 ? instanceColor : hairTone;
vOwn = instanceColor;
vShine = vec2(tone.y / 255.0, tone.x > 3.5 && tone.x < 4.5 ? 1.0 : 0.0);
vColor.rgb = vec3(1.0);`

// Skin takes a little less light than cloth, or the palest would be white.
const WORN = `
vec3 mask = texture2D(masks, vMapUv).rgb;
vec3 ofSkin = texture2D(skin, vMapUv).rgb;
vec3 toned = mix(mix(mix(vBase, vOwn, mask.g), charcoalTone, mask.b), bootsTone, mask.r);
diffuseColor.rgb = vSkin > 0.5 ? diffuse * ofSkin * 1.6 * vBase : diffuseColor.rgb * 2.0 * toned;`

/** The pictures hold greys around the middle, and masks: every colour comes from the theme, or from someone. */
function dress(material: MeshStandardMaterial, { bones, steps, resting }: People, moves: Texture | null, paint: Paint, worn: Worn | null): MeshStandardMaterial {
  const colour = (name: string): { value: Color } => ({ value: paint(name) })
  material.customProgramCacheKey = () => (worn ? 'people' : 'hair')
  material.onBeforeCompile = (shader) => {
    const after = (code: string, chunk: string, by: string) => {
      const line = `#include <${chunk}>`
      if (!code.includes(line)) throw new Error('Three.js changed: people need another way to be dressed')
      return code.replace(line, `${line}\n${by}`)
    }
    Object.assign(shader.uniforms, { moves: { value: moves }, masks: { value: worn?.masks ?? null }, skin: { value: worn?.skin ?? null }, uniformTone: colour('uniform'), bootsTone: colour('boots'), charcoalTone: colour('charcoal'), lightTone: colour('robot') })
    let vertex = after(shader.vertexShader, 'color_vertex', TONES)
    // Skin has no relief of its own: it reads the corner of the picture, which is flat.
    if (worn) vertex = after(vertex, 'uv_vertex', 'vSkin = tone.x < 0.5 || (tone.x > 1.5 && tone.x < 2.5) ? 1.0 : 0.0;\nif (vSkin > 0.5) vNormalMapUv = vec2(0.0);')
    vertex = after(vertex, 'beginnormal_vertex', 'vec3 carried = position;\ncarry(carried, objectNormal);')
    vertex = after(vertex, 'begin_vertex', 'transformed = carried;')
    shader.vertexShader = `#define BONES ${(3 * bones.length).toFixed(1)}\n#define STEPS ${steps.toFixed(1)}\n#define RESTING ${resting.toFixed(1)}\nvarying float vSkin;\n${MOVES}${vertex}`
    let fragment = after(shader.fragmentShader, 'map_fragment', worn ? WORN : 'diffuseColor.rgb *= 2.0 * vBase;\ndiffuseColor.a = smoothstep(0.25, 0.6, diffuseColor.a);')
    fragment = after(fragment, 'roughnessmap_fragment', 'roughnessFactor = vShine.x;')
    fragment = after(fragment, 'emissivemap_fragment', 'totalEmissiveRadiance += 2.0 * vBase * vShine.y;')
    shader.fragmentShader = `uniform sampler2D masks;\nuniform sampler2D skin;\nuniform vec3 charcoalTone;\nuniform vec3 bootsTone;\nvarying vec3 vBase;\nvarying vec3 vOwn;\nvarying vec2 vShine;\nvarying float vSkin;\n${fragment}`
  }
  return material
}
