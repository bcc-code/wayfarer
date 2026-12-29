import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { waitForBulkJob } from '../../layers/admin/app/utils/bulkJob'

describe('waitForBulkJob', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it.each(['COMPLETED', 'FAILED'] as const)(
    'polls until the job is %s',
    async (status) => {
      const fetchJob = vi
        .fn()
        .mockResolvedValueOnce({ status: 'PENDING' })
        .mockRejectedValueOnce(new Error('network down'))
        .mockResolvedValueOnce({ status: 'PROCESSING' })
        .mockResolvedValue({ status })
      const result = waitForBulkJob(fetchJob)
      await vi.advanceTimersByTimeAsync(10_000)
      expect(await result).toEqual({ status })
      expect(fetchJob).toHaveBeenCalledTimes(4)
    },
  )

  it('gives up after the timeout', async () => {
    const fetchJob = vi.fn().mockResolvedValue({ status: 'PROCESSING' })
    const result = waitForBulkJob(fetchJob, { timeoutMs: 3000 })
    await vi.advanceTimersByTimeAsync(10_000)
    expect(await result).toBeNull()
    expect(fetchJob).toHaveBeenCalledTimes(3)
  })

  it('stops when aborted', async () => {
    const controller = new AbortController()
    const fetchJob = vi.fn().mockResolvedValue({ status: 'PROCESSING' })
    const result = waitForBulkJob(fetchJob, { signal: controller.signal })
    await vi.advanceTimersByTimeAsync(1500)
    controller.abort()
    await vi.advanceTimersByTimeAsync(10_000)
    expect(await result).toBeNull()
    expect(fetchJob).toHaveBeenCalledTimes(1)
  })
})
