const LONGEST_WAIT_MS = 15_000

/** How long to wait before trying again what failed this many times in a row: 1 second, then twice as long each time. */
export const waitAfter = (failures: number): number => Math.min(1000 * 2 ** (failures - 1), LONGEST_WAIT_MS)
