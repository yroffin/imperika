import type { PerspectiveCamera } from 'three'
import { FIELD, type Framing } from './framing'

/** The azimuth shown may be on its way to the one of the framing. Called for each image: it allocates nothing. */
export function aim(camera: PerspectiveCamera, { x, z, distance, tilt, azimuth }: Framing, aspect: number, shown = azimuth): void {
  camera.fov = (FIELD * 180) / Math.PI
  camera.aspect = aspect
  // As far as it can be from the camera, or the lines just above the floor would flicker.
  camera.near = distance * 0.02
  camera.far = distance + 100
  const level = Math.cos(tilt) * distance
  camera.position.set(x + Math.sin(shown) * level, Math.sin(tilt) * distance, z + Math.cos(shown) * level)
  camera.rotation.set(-tilt, shown, 0, 'YXZ') // and not lookAt, which has no answer from straight above
  camera.updateProjectionMatrix()
}
