import { type BufferGeometry, Euler, InstancedMesh, type Material, Matrix4, Mesh, MeshBasicMaterial, MeshLambertMaterial, type PerspectiveCamera, RingGeometry, type Texture, Vector3 } from 'three'
import { CELLS_PER_TILE, type SeenPerson } from '../api/contract'
import { keyOf, SUITS } from '../api/crew'
import { HUMAN, humanBody, ROBOT } from './bodies'
import { HALF } from './framing'
import { themeColour } from './palette'
import type { Body } from './pick'
import { robotBody, robotMaterial } from './robot'
import { Walk } from './walk'

/** Around a body, to know who is clicked. */
const BODY_RADIUS = 0.11
/** Just above the lines of the floor. */
const MARK_LIFT = 0.03

const middle = (cell: number) => (cell + 0.5) / CELLS_PER_TILE

/** Everyone aboard: one draw call for the humans, one for the robots, one for the mark of who is chosen. */
export class CrewMesh {
  readonly humans = instances(humanBody(themeColour), suited())
  readonly robots: InstancedMesh
  readonly mark: Mesh
  readonly #matrix = new Matrix4()
  readonly #turned = new Euler(0, 0, 0, 'YXZ')
  readonly #walks = new Map<string, Walk>()
  #crew: readonly SeenPerson[] = []
  /** The keys, in the order of the crew: making them for each image would allocate. */
  #keys: readonly string[] = []

  /** Around is what the robots reflect. */
  constructor(around: Texture) {
    this.robots = instances(robotBody(themeColour), robotMaterial(around))
    // The place of a human in the crew never changes, so neither does their suit.
    for (let i = 0; i < MOST; i++) this.humans.setColorAt(i, themeColour(`suit-${(i % SUITS) + 1}`))
    const ring = new RingGeometry(0.17, 0.24, 24).rotateX(-Math.PI / 2)
    this.mark = new Mesh(ring, new MeshBasicMaterial({ color: themeColour('chosen'), depthTest: false, transparent: true }))
    this.mark.visible = false
  }

  show(crew: readonly SeenPerson[], chosen: string | null, sliding: boolean, seconds: number): void {
    if (crew !== this.#crew) this.#follow(crew)
    let humans = 0
    let robots = 0
    this.mark.visible = false
    for (let i = 0; i < crew.length; i++) {
      const key = this.#keys[i]
      const walk = key === undefined ? undefined : this.#walks.get(key)
      if (!walk) continue
      walk.advance(seconds)
      const x = middle(sliding ? walk.x : walk.cell.x)
      const z = middle(sliding ? walk.z : walk.cell.z)
      const human = Boolean(crew[i]?.who.name)
      this.#turned.set(0, sliding ? walk.heading : walk.facing, sliding && human ? walk.lean : 0)
      this.#matrix.makeRotationFromEuler(this.#turned).setPosition(x, 0, z)
      if (human) this.humans.setMatrixAt(humans++, this.#matrix)
      else this.robots.setMatrixAt(robots++, this.#matrix)
      if (key === chosen) {
        this.mark.visible = true
        this.mark.position.set(x, MARK_LIFT, z)
      }
    }
    this.humans.count = humans
    this.robots.count = robots
    this.humans.instanceMatrix.needsUpdate = true
    this.robots.instanceMatrix.needsUpdate = true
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
    return this.#crew.flatMap(({ who }, i) => {
      const key = this.#keys[i] ?? ''
      const walk = this.#walks.get(key)
      if (!walk) return []
      const [x, z] = [middle(walk.x), middle(walk.z)]
      const away = -new Vector3(x, 0, z).applyMatrix4(camera.matrixWorldInverse).z
      if (away <= camera.near) return []
      const radius = (BODY_RADIUS / (2 * HALF * away)) * height
      return [{ key, foot: onScreen(x, 0, z), head: onScreen(x, who.name ? HUMAN : ROBOT, z), radius, away }]
    })
  }
}

/** Room for the largest crew of ADR 0007. */
const MOST = 60

/** A material that gives the colour of each one to their suit only, not to their skin. */
function suited(): MeshLambertMaterial {
  const material = new MeshLambertMaterial({ vertexColors: true })
  material.onBeforeCompile = (shader) => {
    const colours = '#include <color_vertex>'
    if (!shader.vertexShader.includes(colours)) throw new Error('Three.js changed: the suits need another way')
    shader.vertexShader = `attribute float suit;\n${shader.vertexShader.replace(colours, `${colours}\nvColor.rgb = mix(color, vColor.rgb, suit);`)}`
  }
  return material
}

function instances(geometry: BufferGeometry, material: Material): InstancedMesh {
  const mesh = new InstancedMesh(geometry, material, MOST)
  mesh.frustumCulled = false // they move: the sphere around them would be out of date
  mesh.count = 0
  return mesh
}
