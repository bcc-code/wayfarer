import type { BulkJobStatus } from '~/api/generated'

export function isBulkJobDone(status: BulkJobStatus | `${BulkJobStatus}`) {
  return status === 'COMPLETED' || status === 'FAILED'
}

/**
 * Polls a bulk job until it has completed or failed. Returns null when the job
 * is still running after `timeoutMs`, or when `signal` aborts. A failed fetch
 * counts as "not done yet", so a network hiccup doesn't end the polling.
 */
export async function waitForBulkJob<
  T extends { status: BulkJobStatus | `${BulkJobStatus}` },
>(
  fetchJob: () => Promise<T | null | undefined>,
  {
    signal,
    intervalMs = 1000,
    timeoutMs = 60_000,
  }: { signal?: AbortSignal; intervalMs?: number; timeoutMs?: number } = {},
): Promise<T | null> {
  const deadline = Date.now() + timeoutMs
  while (!signal?.aborted && Date.now() < deadline) {
    await new Promise((resolve) => setTimeout(resolve, intervalMs))
    if (signal?.aborted) return null
    const job = await fetchJob().catch(() => null)
    if (signal?.aborted) return null
    if (job && isBulkJobDone(job.status)) return job
  }
  return null
}
