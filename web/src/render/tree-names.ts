import { CanvasTexture, type Color, DynamicDrawUsage, Float32BufferAttribute, InstancedBufferAttribute, InstancedBufferGeometry, LinearFilter, LinearMipmapLinearFilter, Mesh, ShaderMaterial, SRGBColorSpace } from 'three'
import type { Paint } from './shine'
import { APART } from './tree-places'
import { NAME, pixelsAt, READABLE } from './tree-turn'

/** A piece of a line: some text, after a small square of its colour when it is a material that has one. */
export interface Piece {
  readonly text: string
  readonly colour: string | null
}

/** What is written beside a technology: its name, and its recipe in one line. */
export interface Label {
  readonly name: string
  readonly line: readonly Piece[]
}

/** The size of the letters of the picture, in pixels, and what is left around them. */
const LETTERS = { name: 40, line: 30 } as const
const PAD = 7
/** How high a line of a picture is, for its letters. */
const HIGH = 1.35
const ACROSS = 2048
/** The height of the letters of a recipe, in tiles, and how far under the middle of the node it is, and the name above it. */
const LINE = 0.16
const UNDER = -0.17
const OVER = 0.09
/** A recipe is written whole up to the first distance from the eye, and no more from the second, in tiles. */
const WHOLE = 12
const GONE = 19
/** How fast a recipe comes or goes: a share per second of what is left. */
const EASE = 8

const VERTEX = `
  attribute vec3 at;
  attribute vec4 place; // from the node, in tiles: to the right, up, wide and high
  attribute vec4 box; // where it is in the picture
  attribute vec2 seen; // how much, and how much larger
  varying vec2 vAt;
  varying float vSeen;
  void main() {
    vSeen = seen.x;
    vAt = mix(box.xy, box.zw, position.xy);
    if (vSeen < 0.004) {
      gl_Position = vec4(2.0, 2.0, 2.0, 1.0); // out of the picture, whole
      return;
    }
    vec3 here = (viewMatrix * vec4(at, 1.0)).xyz;
    here.xy += vec2(place.x + position.x * place.z * seen.y, place.y + (position.y - 0.5) * place.w * seen.y);
    gl_Position = projectionMatrix * vec4(here, 1.0);
  }`

const FRAGMENT = `
  uniform sampler2D written;
  varying vec2 vAt;
  varying float vSeen;
  void main() {
    vec4 letter = texture2D(written, vAt);
    gl_FragColor = vec4(letter.rgb, letter.a * vSeen);
    #include <colorspace_fragment>
  }`

/** Puts boxes of these widths one after the other, on lines as wide as asked. All those of a line are as high. */
export function packed(boxes: readonly { readonly wide: number; readonly high: number }[], across: number): { readonly places: readonly { readonly x: number; readonly y: number }[]; readonly high: number } {
  let [x, y, high] = [0, 0, 0]
  const places = boxes.map((box) => {
    if (x + box.wide > across) {
      x = 0
      y += high
      high = 0
    }
    const place = { x, y }
    x += box.wide
    high = Math.max(high, box.high)
    return place
  })
  return { places, high: y + high }
}

/** The names and the recipes, written in one picture and drawn in one call. The picture is only drawn again when a text or a colour changes. */
export class TreeNames {
  readonly mesh: Mesh<InstancedBufferGeometry, ShaderMaterial>
  /** How wide each name is, in tiles, then how wide each recipe is. */
  wide: readonly number[] = []
  lines: readonly number[] = []
  readonly #canvas = document.createElement('canvas')
  readonly #pen: CanvasRenderingContext2D
  readonly #written = { value: null as CanvasTexture | null }
  readonly #paint: Paint
  readonly #font: string
  /** What the picture shows: all its texts and colours. */
  #text = ''
  readonly #count: number
  /** From the one chosen, then the closest to the eye: sorted again at each image, and almost sorted already. */
  readonly #order: Uint16Array
  /** How much of each recipe is to be seen. */
  readonly #wanted: Float32Array

  /** For so many technologies. */
  constructor(count: number, paint: Paint) {
    const pen = this.#canvas.getContext('2d')
    if (!pen) throw new Error('The names cannot be drawn')
    this.#pen = pen
    this.#paint = paint
    this.#count = count
    this.#order = Uint16Array.from({ length: count }, (_, i) => i)
    this.#wanted = new Float32Array(count)
    this.#font = getComputedStyle(document.documentElement).getPropertyValue('--font') || 'sans-serif'
    const geometry = new InstancedBufferGeometry().setAttribute('position', new Float32BufferAttribute([0, 0, 0, 1, 0, 0, 1, 1, 0, 0, 1, 0], 3)).setIndex([0, 1, 2, 0, 2, 3])
    // The names, then the recipes.
    const each = (size: number) => new InstancedBufferAttribute(new Float32Array(2 * size * count), size)
    geometry.setAttribute('at', each(3).setUsage(DynamicDrawUsage)).setAttribute('seen', each(2).setUsage(DynamicDrawUsage)).setAttribute('place', each(4)).setAttribute('box', each(4))
    geometry.instanceCount = 2 * count
    this.mesh = new Mesh(geometry, new ShaderMaterial({ uniforms: { written: this.#written }, vertexShader: VERTEX, fragmentShader: FRAGMENT, transparent: true, depthTest: false, depthWrite: false }))
    this.mesh.frustumCulled = false // the shader puts them
    this.mesh.renderOrder = 2
  }

  /** Writes them, when they are not the ones written already. True when they changed. */
  write(labels: readonly Label[]): boolean {
    const text = JSON.stringify(labels)
    if (text === this.#text) return false
    this.#text = text
    const pen = this.#pen
    const of = [...labels.map(({ name }) => ({ kind: 'name' as const, pieces: [{ text: name, colour: null }] as readonly Piece[] })), ...labels.map(({ line }) => ({ kind: 'line' as const, pieces: line }))]
    const boxes = of.map(({ kind, pieces }) => {
      this.#letters(kind)
      const long = pieces.reduce((sum, piece) => sum + (piece.colour ? LETTERS[kind] : 0) + pen.measureText(piece.text).width, 0)
      return { wide: Math.ceil(long) + 2 * PAD, high: Math.ceil(LETTERS[kind] * HIGH) + 2 * PAD }
    })
    const across = Math.max(ACROSS, ...boxes.map(({ wide }) => wide))
    const { places, high } = packed(boxes, across)
    this.#canvas.width = across // it empties the picture too
    this.#canvas.height = Math.max(1, high)
    of.forEach(({ kind, pieces }, i) => this.#draw(kind, pieces, places[i]?.x ?? 0, (places[i]?.y ?? 0) + (boxes[i]?.high ?? 0) / 2))
    this.#written.value?.dispose() // it may have another size
    const texture = new CanvasTexture(this.#canvas)
    texture.colorSpace = SRGBColorSpace
    texture.minFilter = LinearMipmapLinearFilter
    texture.magFilter = LinearFilter
    texture.anisotropy = 4
    this.#written.value = texture

    const tiles = (kind: 'name' | 'line') => (kind === 'name' ? NAME : LINE) / LETTERS[kind]
    const widths = boxes.map(({ wide }, i) => (wide - 2 * PAD) * tiles(of[i]?.kind ?? 'name'))
    this.wide = widths.slice(0, labels.length)
    this.lines = widths.slice(labels.length)
    const [put, cut] = [this.mesh.geometry.getAttribute('place'), this.mesh.geometry.getAttribute('box')]
    of.forEach(({ kind }, i) => {
      const [box, place] = [boxes[i] as { wide: number; high: number }, places[i] as { x: number; y: number }]
      put.setXYZW(i, APART - PAD * tiles(kind), kind === 'name' ? OVER : UNDER, box.wide * tiles(kind), box.high * tiles(kind))
      cut.setXYZW(i, place.x / across, 1 - (place.y + box.high) / high, (place.x + box.wide) / across, 1 - place.y / high)
    })
    put.needsUpdate = cut.needsUpdate = true
    return true
  }

  /** Puts them beside their technologies, by three numbers each, and by where those are in the window. The names behind the axis are fainter. A recipe is written for the one
   * chosen and for those near the eye, unless a name or the recipe of a closer one is there. It allocates nothing. */
  show(now: Float32Array, seen: Float32Array, picked: number | null, fold: number, middle: number, around: number, height: number, seconds: number): void {
    const [at, shown] = [this.mesh.geometry.getAttribute('at') as InstancedBufferAttribute, this.mesh.geometry.getAttribute('seen') as InstancedBufferAttribute]
    const [count, numbers, order] = [this.#count, shown.array as Float32Array, this.#order]
    const share = Math.min(1, seconds * EASE)
    for (let i = 1; i < count; i++) {
      const one = order[i] as number
      const away = one === picked ? 0 : (seen[3 * one + 2] as number)
      let j = i - 1
      for (; j >= 0 && ((order[j] as number) === picked ? 0 : (seen[3 * (order[j] as number) + 2] as number)) > away; j--) order[j + 1] = order[j] as number
      order[j + 1] = one
    }
    for (let i = 0; i < count; i++) {
      for (const k of BOTH) at.setXYZ(i + k * count, now[3 * i] as number, now[3 * i + 1] as number, now[3 * i + 2] as number)
      const near = (middle - (seen[3 * i + 2] as number)) / around / 2 + 0.5 // from 0, behind, to 1
      const all = 0.16 + 0.84 * smooth(near, 0.15, 0.75)
      numbers[2 * i] = i === picked ? 1 : all + (1 - all) * fold
      numbers[2 * i + 1] = 1
    }
    for (let k = 0; k < count; k++) {
      const i = order[k] as number
      const away = seen[3 * i + 2] as number
      const pixels = pixelsAt(away, height)
      const larger = Math.max(1, READABLE / (LINE * pixels))
      const line = 2 * (i + count)
      numbers[line + 1] = larger
      let wanted = i === picked ? 1 : away > 0 ? 1 - smooth(away, WHOLE, GONE) : 0
      wanted *= numbers[2 * i] as number // never brighter than its name
      if (i !== picked && wanted > 0 && !this.#free(k, i, seen, larger, height)) wanted = 0
      this.#wanted[i] = wanted
      numbers[line] = (numbers[line] as number) + (wanted - (numbers[line] as number)) * share
    }
    at.needsUpdate = shown.needsUpdate = true
  }

  /** Whether the recipe of one is over no name, but for the faint ones behind, and over no recipe of those before it in the order. */
  #free(before: number, i: number, seen: Float32Array, larger: number, height: number): boolean {
    const mine = pixelsAt(seen[3 * i + 2] as number, height)
    const left = (seen[3 * i] as number) + APART * mine
    const right = left + (this.lines[i] as number) * larger * mine
    const middle = (seen[3 * i + 1] as number) - UNDER * mine
    const half = (LINE * larger * mine) / 2
    const numbers = (this.mesh.geometry.getAttribute('seen') as InstancedBufferAttribute).array
    for (let k = 0; k < this.#count; k++) {
      const other = this.#order[k] as number
      if (other === i) continue
      const pixels = pixelsAt(seen[3 * other + 2] as number, height)
      const [x, y] = [(seen[3 * other] as number) + APART * pixels, seen[3 * other + 1] as number]
      const name = (numbers[2 * other] as number) > 0.5 && Math.abs(y - OVER * pixels - middle) < half + (NAME * pixels) / 2 && x < right && x + (this.wide[other] as number) * pixels > left
      if (name) return false
      if (k >= before || (this.#wanted[other] as number) === 0) continue
      const grown = Math.max(1, READABLE / (LINE * pixels)) * pixels
      if (Math.abs(y - UNDER * pixels - middle) < half + (LINE * grown) / 2 && x < right && x + (this.lines[other] as number) * grown > left) return false
    }
    return true
  }

  dispose(): void {
    this.#written.value?.dispose()
    this.#written.value = null
    this.#canvas.width = this.#canvas.height = 0 // the browser gives the picture back at once
  }

  #letters(kind: 'name' | 'line'): void {
    this.#pen.font = `${kind === 'name' ? 550 : 350} ${LETTERS[kind]}px ${this.#font}`
  }

  #draw(kind: 'name' | 'line', pieces: readonly Piece[], left: number, middle: number): void {
    const pen = this.#pen
    const css = (colour: Color) => `#${colour.getHexString()}`
    this.#letters(kind)
    pen.textBaseline = 'middle'
    pen.lineJoin = 'round'
    pen.lineWidth = PAD
    let x = left + PAD
    for (const { text, colour } of pieces) {
      if (colour) {
        const side = LETTERS[kind] * 0.62
        pen.fillStyle = colour
        pen.fillRect(x, middle - side / 2, side, side)
        pen.lineWidth = 2
        pen.strokeStyle = css(this.#paint('text-muted')) // the coal is as dark as space
        pen.strokeRect(x, middle - side / 2, side, side)
        pen.lineWidth = PAD
        x += LETTERS[kind]
      }
      // A dark edge: the links pass behind.
      pen.strokeStyle = css(this.#paint('space'))
      pen.strokeText(text, x, middle)
      pen.fillStyle = css(this.#paint(kind === 'name' ? 'text' : 'text-muted'))
      pen.fillText(text, x, middle)
      x += pen.measureText(text).width
    }
  }
}

const BOTH = [0, 1] as const

/** From 0 to 1 between two numbers, gently. */
function smooth(value: number, from: number, to: number): number {
  const share = Math.min(1, Math.max(0, (value - from) / (to - from)))
  return share * share * (3 - 2 * share)
}
