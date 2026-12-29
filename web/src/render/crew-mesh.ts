import { type BufferGeometry, DynamicDrawUsage, Euler, InstancedBufferAttribute, InstancedMesh, type Material, Matrix4, Mesh, MeshBasicMaterial, type PerspectiveCamera, RingGeometry, type Texture, Vector3 } from 'three'
import { CELLS_PER_TILE, type Material as Matter, type SeenPerson } from '../api/contract'
import { keyOf, SUITS } from '../api/crew'
import { CUBE, type CubesMesh } from './cubes-mesh'
import { HALF } from './framing'
import { themeColour } from './palette'
import { type Clothed, type Look, HUMAN, type Part, seenAs, seenFrom } from './people'
import type { Body } from './pick'
import { ROBOT, robotBody } from './robot'
import { shining } from './shine'
import { Walk } from './walk'

/** Around a body, to know who is clicked. */
const BODY_RADIUS = 0.11
/** Just above the lines of the floor. */
const MARK_LIFT = 0.03

/** Room for the largest crew of ADR 0007. */
export const MOST = 60
/** How high a robot is with a cube on top, and how fast a portrait steps back for it: a share per second of what is left. */
const LADEN = ROBOT + CUBE
const EASE = 6

/** The seconds of a rest: two breaths, and their weight from a leg to the other. */
const REST = 9
/** How tall a human is on the screen, in pixels, when they lose their details, and when they have them back. */
const AFAR = 160
const UP_CLOSE = 185

const middle = (cell: number) => (cell + 0.5) / CELLS_PER_TILE

/** Which body is someone's: their place among the humans, or among the robots. */
export interface Shown {
  human: boolean
  index: number
  /** The cube they carry. */
  load: Matter | null
  /** How high they are with it, in tiles. It changes gently. */
  tall: number
}

/** A mesh someone is part of, and which of its instances they are. */
export interface Worn {
  readonly mesh: InstancedMesh
  readonly slot: number
}

/** Everyone aboard: a draw call for each body and each haircut, one for the robots, one for the mark of who is chosen. */
export class CrewMesh {
  /** The people, once they came: one mesh for each body and each haircut, whoever wears them. */
  people: readonly InstancedMesh[] = []
  readonly robots: InstancedMesh
  readonly mark: Mesh
  /** The one chosen, as last shown. Null when there is none. */
  chosen: Shown | null = null
  readonly #worn: Worn[][] = []
  readonly #shown: Shown = { human: false, index: 0, load: null, tall: ROBOT }
  #looked: string | null = null
  readonly #cubes: CubesMesh
  /** The seconds shown, for who rests. */
  #time = 0
  readonly #matrix = new Matrix4()
  readonly #point = new Vector3()
  readonly #turned = new Euler(0, 0, 0, 'YXZ')
  readonly #walks = new Map<string, Walk>()
  #crew: readonly SeenPerson[] = []
  /** The keys, in the order of the crew: making them for each image would allocate. */
  #keys: readonly string[] = []

  /** Around is what they reflect, and cubes where those they carry go. */
  constructor(around: Texture, cubes: CubesMesh) {
    this.#cubes = cubes
    this.robots = instances(robotBody(themeColour), shining(around))
    const ring = new RingGeometry(0.17, 0.24, 24).rotateX(-Math.PI / 2)
    this.mark = new Mesh(ring, new MeshBasicMaterial({ color: themeColour('chosen'), depthTest: false, transparent: true }))
    this.mark.visible = false
  }

  /** Shows the humans as the people who came: each as one of them, with their haircut. */
  wear({ bodies, hairs }: Clothed): readonly InstancedMesh[] {
    const looks = Array.from({ length: MOST }, (_, place) => seenAs(place))
    const made = (parts: readonly Part[], of: (look: Look) => number) => parts.map(({ geometry, material }, which) => {
      const mesh = instances(geometry, material)
      const places = looks.flatMap((look, place) => (of(look) === which ? [place] : []))
      const each = (values: number[]) => new InstancedBufferAttribute(new Float32Array(values), 3)
      const own = (name: (look: Look) => string) => each(places.flatMap((place) => themeColour(name(looks[place] ?? seenAs(place))).toArray()))
      geometry.setAttribute('skinTone', own(({ skin }) => `skin-${skin}`))
      geometry.setAttribute('hairTone', own(({ hair }) => `hair-${hair}`))
      geometry.setAttribute('stride', new InstancedBufferAttribute(new Float32Array(3 * places.length), 3).setUsage(DynamicDrawUsage))
      places.forEach((place, slot) => {
        mesh.setColorAt(slot, themeColour(`suit-${(place % SUITS) + 1}`))
        this.#worn[place] = [...(this.#worn[place] ?? []), { mesh, slot }]
      })
      return mesh
    })
    // Bodies have points in common: each keeps its own list of them, for what is not.
    this.people = [...made(bodies, ({ body }) => body), ...made(hairs, ({ haircut }) => haircut)]
    return this.people
  }

  /** What the human at this place wears: their body and their hair. */
  worn(place: number): readonly Worn[] {
    return this.#worn[place] ?? []
  }

  show(crew: readonly SeenPerson[], chosen: string | null, sliding: boolean, seconds: number): void {
    if (crew !== this.#crew) this.#follow(crew)
    this.#time += seconds
    let humans = 0
    let robots = 0
    this.mark.visible = false
    this.chosen = null
    for (const mesh of this.people) mesh.count = 0
    for (let i = 0; i < crew.length; i++) {
      const key = this.#keys[i]
      const walk = key === undefined ? undefined : this.#walks.get(key)
      if (!walk) continue
      walk.advance(seconds)
      const x = middle(sliding ? walk.x : walk.cell.x)
      const z = middle(sliding ? walk.z : walk.cell.z)
      const human = Boolean(crew[i]?.who.name)
      this.#turned.set(0, sliding ? walk.heading : walk.facing, 0)
      this.#matrix.makeRotationFromEuler(this.#turned).setPosition(x, 0, z)
      if (human) {
        const pace = sliding ? walk.pace : 0
        const rest = sliding ? (this.#time / REST + humans * 0.618) % 1 : 0 // each at their own moment
        const parts = this.#worn[humans++]
        if (parts) for (let k = 0; k < parts.length; k++) {
          const one = parts[k]
          if (!one) continue
          one.mesh.setMatrixAt(one.slot, this.#matrix)
          ;(one.mesh.geometry.getAttribute('stride') as InstancedBufferAttribute).setXYZ(one.slot, walk.stride, pace, rest)
          one.mesh.count = one.slot + 1 // places come in order: the last one is the highest
        }
      } else this.robots.setMatrixAt(robots++, this.#matrix)
      const load = crew[i]?.load ?? null
      if (load) this.#cubes.put(this.#matrix.setPosition(x, ROBOT + CUBE / 2, z), load)
      if (key === chosen) {
        this.mark.visible = true
        this.mark.position.set(x, MARK_LIFT, z)
        this.#shown.human = human
        this.#shown.index = (human ? humans : robots) - 1
        this.#shown.load = load
        const tall = human ? HUMAN : load ? LADEN : ROBOT
        this.#shown.tall += (tall - this.#shown.tall) * (sliding && key === this.#looked ? Math.min(1, seconds * EASE) : 1)
        this.chosen = this.#shown
      }
    }
    this.#looked = chosen
    for (const mesh of this.people) {
      mesh.instanceMatrix.needsUpdate = true
      mesh.geometry.getAttribute('stride').needsUpdate = true
    }
    this.robots.count = robots
    this.robots.instanceMatrix.needsUpdate = true
  }

  /** Draws fewer faces for those who are small on a screen of this height. A mesh is as detailed as needs the nearest one in sight. */
  detail(camera: PerspectiveCamera, height: number): void {
    camera.updateMatrixWorld()
    for (const { geometry, instanceMatrix: { array }, count } of this.people) {
      let tall = 0
      for (let i = 0; i < count; i++) {
        this.#point.set(array[16 * i + 12] ?? 0, HUMAN / 2, array[16 * i + 14] ?? 0).applyMatrix4(camera.matrixWorldInverse)
        const away = -this.#point.z
        if (away <= camera.near) continue
        const side = HALF * away
        if (Math.abs(this.#point.x) > side * camera.aspect + HUMAN || Math.abs(this.#point.y) > side + HUMAN) continue // out of sight
        tall = Math.max(tall, (HUMAN / (2 * side)) * height)
      }
      const afar = geometry.drawRange.start > 0
      if (afar ? tall > UP_CLOSE : tall < AFAR) seenFrom(geometry, !afar)
    }
  }

  #follow(crew: readonly SeenPerson[]): void {
    this.#crew = crew
    this.#keys = crew.map(({ who }) => keyOf(who))
    crew.forEach((person, i) => {
      const key = this.#keys[i] ?? ''
      const walk = this.#walks.get(key)
      if (walk) walk.follow(person)
      else this.#walks.set(key, new Walk(person))
    })
  }

  /** Where everyone in front of the camera is on a screen of this size, to know who is clicked. */
  bodies(camera: PerspectiveCamera, width: number, height: number): Body[] {
    const onScreen = (x: number, y: number, z: number) => {
      const point = new Vector3(x, y, z).project(camera)
      return [((point.x + 1) / 2) * width, ((1 - point.y) / 2) * height] as const
    }
    return this.#crew.flatMap(({ who, load }, i) => {
      const key = this.#keys[i] ?? ''
      const walk = this.#walks.get(key)
      if (!walk) return []
      const [x, z] = [middle(walk.x), middle(walk.z)]
      const away = -new Vector3(x, 0, z).applyMatrix4(camera.matrixWorldInverse).z
      if (away <= camera.near) return []
      const radius = (BODY_RADIUS / (2 * HALF * away)) * height
      return [{ key, foot: onScreen(x, 0, z), head: onScreen(x, who.name ? HUMAN : load ? LADEN : ROBOT, z), radius, away }]
    })
  }
}

function instances(geometry: BufferGeometry, material: Material): InstancedMesh {
  const mesh = new InstancedMesh(geometry, material, MOST)
  mesh.frustumCulled = false // they move: the sphere around them would be out of date
  mesh.count = 0
  return mesh
}
