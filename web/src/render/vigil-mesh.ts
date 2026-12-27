import { AdditiveBlending, IcosahedronGeometry, Mesh, MeshBasicMaterial } from 'three'
import type { Deck, SeenVigil } from '../api/contract'
import { themeColour } from './palette'

const OPACITY = 0.16

/** The Vigil around the deck: a faceted glow, which fades as it goes. */
export class VigilMesh {
  readonly mesh: Mesh
  readonly #material: MeshBasicMaterial

  constructor(deck: Deck) {
    this.#material = new MeshBasicMaterial({
      color: themeColour('vigil'), wireframe: true, transparent: true, opacity: 0, blending: AdditiveBlending, depthWrite: false,
    })
    this.mesh = new Mesh(new IcosahedronGeometry(1, 5), this.#material)
    this.mesh.scale.set(deck.width * 0.66, 5, deck.depth * 0.72)
    this.mesh.position.set(deck.width / 2, 0, deck.depth / 2)
  }

  /** Goes smoothly towards the strength of the Vigil. */
  show(vigil: SeenVigil, seconds: number): void {
    this.#material.opacity += (OPACITY * vigil.strength - this.#material.opacity) * Math.min(1, seconds * 3)
    this.mesh.visible = this.#material.opacity > 0.002
  }
}
