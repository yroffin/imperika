/** A body on the screen, from its foot to its head, in pixels. */
export interface Body {
  readonly key: string
  readonly foot: readonly [number, number]
  readonly head: readonly [number, number]
}

/** The body nearest to a click, null when none is within reach. */
export function nearest(bodies: readonly Body[], x: number, y: number, reach: number): string | null {
  let found: string | null = null
  let least = reach
  for (const { key, foot, head } of bodies) {
    const dx = head[0] - foot[0]
    const dy = head[1] - foot[1]
    const along = Math.min(1, Math.max(0, ((x - foot[0]) * dx + (y - foot[1]) * dy) / (dx * dx + dy * dy || 1)))
    const far = Math.hypot(foot[0] + along * dx - x, foot[1] + along * dy - y)
    if (far <= least) {
      least = far
      found = key
    }
  }
  return found
}
