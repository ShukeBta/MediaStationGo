// A manual refresh (including one after a trigger) supersedes any older GET.
// Periodic reads wait for the preceding read to finish instead of piling up on a slow NAS.
export function pollSchedulerStatus<T>(
  read: (signal: AbortSignal) => Promise<T>,
  receive: (status: T) => void,
  fail: (error: unknown) => void,
  interval = 5000,
) {
  let request: AbortController | undefined
  let timer: ReturnType<typeof setTimeout> | undefined
  let stopped = false

  async function refresh() {
    if (stopped) return
    clearTimeout(timer)
    request?.abort()
    const current = new AbortController()
    request = current
    try {
      const status = await read(current.signal)
      if (!current.signal.aborted) receive(status)
    } catch (error) {
      if (!current.signal.aborted) fail(error)
    } finally {
      if (!current.signal.aborted) timer = setTimeout(() => void refresh(), interval)
    }
  }

  void refresh()
  return {
    refresh,
    stop() {
      stopped = true
      clearTimeout(timer)
      request?.abort()
    },
  }
}
