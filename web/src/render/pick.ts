/** A body on the screen, from its foot to its head, in pixels. */
export interface Body {
  readonly key: string
  readonly foot: readonly [number, number]
  readonly head: readonly [number, number]
  readonly radius: number
  /** How far it is from the camera, in tiles. */
  readonly away: number
}

/** Who is under a click: the body in front, or the nearest one within reach. Null when there is none. */
export function nearest(bodies: readonly Body[], x: number, y: number, reach: number): string | null {
  let found: Body | null = null
  let least = Infinity
  for (const body of bodies) {
    const { foot, head, radius } = body
    const dx = head[0] - foot[0]
    const dy = head[1] - foot[1]
    const along = Math.min(1, Math.max(0, ((x - foot[0]) * dx + (y - foot[1]) * dy) / (dx * dx + dy * dy || 1)))
    const axis = Math.hypot(foot[0] + along * dx - x, foot[1] + along * dy - y)
    if (axis > Math.max(reach, radius)) continue
    const outside = Math.max(0, axis - radius)
    if (outside < least || (outside === least && found && body.away < found.away)) {
      least = outside
      found = body
    }
  }
  return found?.key ?? null
}
