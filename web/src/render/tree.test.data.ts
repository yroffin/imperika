// Graphs of technologies, for the tests. It is not a test, and the pages never import it.
import type { Grown } from './tree-places'

/** The one of config/technologies.yaml: steel, plastic, battery, motor, drill, tools, hold, fast printing, electric capsules, quick recharge and power works. */
export const ofTheGame: readonly Grown[] = [
  { column: 0, needs: [] }, { column: 0, needs: [] }, { column: 0, needs: [] }, { column: 1, needs: [0] }, { column: 2, needs: [1, 2, 3] }, { column: 1, needs: [0] },
  { column: 2, needs: [5] }, { column: 2, needs: [1, 3] }, { column: 3, needs: [6, 2] }, { column: 2, needs: [2, 3] }, { column: 3, needs: [5, 4] },
]

/** As many as asked, on as many levels: each builds on one of the level under it, and some on others below. */
export function grown(count: number, levels: number): readonly Grown[] {
  const out: Grown[] = []
  for (let i = 0; i < count; i++) {
    const column = i % levels
    const under = out.flatMap((one, j) => (one.column === column - 1 ? [j] : []))
    const lower = out.flatMap((one, j) => (one.column < column ? [j] : []))
    const picked = [under[(i * 5) % under.length], ...(i % 2 === 0 ? [lower[(i * 7) % lower.length]] : []), ...(i % 5 === 0 ? [lower[(i * 11) % lower.length]] : [])]
    out.push({ column, needs: [...new Set(picked.filter((need) => need !== undefined))] })
  }
  return out
}
