const LONGEST_WAIT_MS = 15_000

/** How long to wait before trying again what failed this many times in a row: 1 second, then twice as long each time. */
export const waitAfter = (failures: number): number => Math.min(1000 * 2 ** (failures - 1), LONGEST_WAIT_MS)

/** Tries until it is done, waiting more and more. Says when it failed. Gives nothing once it is no longer wanted. */
export async function insist<T>(bring: () => Promise<T>, onFailure: (error: unknown) => void, signal: AbortSignal): Promise<T | null> {
  for (let failures = 1; !signal.aborted; failures++) {
    try {
      return await bring()
    } catch (error) {
      if (signal.aborted) return null
      onFailure(error)
      await new Promise((resolve) => setTimeout(resolve, waitAfter(failures)))
    }
  }
  return null
}
