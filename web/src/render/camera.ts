import type { PerspectiveCamera } from 'three'
import { FIELD, type Framing } from './framing'

/** What is seen beyond the point looked at: the whole ship and its dust, when that point is far beside. */
const BEHIND = 170

/** The azimuth shown may be on its way to the one of the framing, and the ship may keep the camera farther than chosen. Away is
 * how far the ship is from the camera. Called for each image: it allocates nothing. */
export function aim(camera: PerspectiveCamera, { x, z, tilt, azimuth, distance: chosen }: Framing, aspect: number, shown = azimuth, distance = chosen, away = Infinity): void {
  camera.fov = (FIELD * 180) / Math.PI
  camera.aspect = aspect
  // As far as it can be from the camera, or the lines just above the floor would flicker.
  // But never so far that it cuts the ship: its corners are farther than its middle.
  camera.near = Math.min(distance * 0.02, away / 2)
  camera.far = distance + BEHIND
  const level = Math.cos(tilt) * distance
  camera.position.set(x + Math.sin(shown) * level, Math.sin(tilt) * distance, z + Math.cos(shown) * level)
  camera.rotation.set(-tilt, shown, 0, 'YXZ') // and not lookAt, which has no answer from straight above
  camera.updateProjectionMatrix()
}
