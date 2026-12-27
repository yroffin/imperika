import type { OrthographicCamera } from 'three'
import { azimuth, ELEVATION, type Framing } from './framing'

/** Far enough for the ship to be entirely in front of the camera. Without perspective, it changes nothing else. */
const DISTANCE = 100

/** The turns shown may be on their way to those of the framing. */
export function aim(camera: OrthographicCamera, framing: Framing, aspect: number, turns = framing.turns): void {
  const half = framing.height / 2
  camera.left = -half * aspect
  camera.right = half * aspect
  camera.top = half
  camera.bottom = -half
  camera.near = 1
  camera.far = 2 * DISTANCE
  const angle = azimuth(turns)
  const level = Math.cos(ELEVATION) * DISTANCE
  camera.position.set(framing.x + Math.sin(angle) * level, Math.sin(ELEVATION) * DISTANCE, framing.z + Math.cos(angle) * level)
  camera.lookAt(framing.x, 0, framing.z)
  camera.updateProjectionMatrix()
}
