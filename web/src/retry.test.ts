import { expect, it, vi } from 'vitest'
import { insist, waitAfter } from './retry'

it('waits twice as long after each failure, and 15 seconds at most', () => {
  expect([1, 2, 3, 4, 5, 6, 50].map(waitAfter)).toEqual([1000, 2000, 4000, 8000, 15_000, 15_000, 15_000])
})
it('tries again until it is done, waiting longer each time, and stops when the view closes', async () => {
  vi.useFakeTimers()
  const failed = vi.fn()
  const bring = vi.fn<() => Promise<string>>().mockRejectedValueOnce('one').mockRejectedValueOnce('two').mockResolvedValue('there')
  const came = insist(bring, failed, new AbortController().signal)
  await vi.advanceTimersByTimeAsync(999)
  expect(bring).toHaveBeenCalledTimes(1)
  await vi.advanceTimersByTimeAsync(1)
  expect(bring).toHaveBeenCalledTimes(2)
  await vi.advanceTimersByTimeAsync(2000)
  expect(await came).toBe('there')
  expect(failed).toHaveBeenCalledTimes(2)
  const closed = new AbortController()
  const never = vi.fn(async () => { throw new Error('no') })
  const nothing = insist(never, failed, closed.signal)
  await vi.advanceTimersByTimeAsync(10)
  closed.abort()
  await vi.advanceTimersByTimeAsync(60_000)
  expect(await nothing).toBeNull()
  expect(never).toHaveBeenCalledTimes(1)
  vi.useRealTimers()
})
