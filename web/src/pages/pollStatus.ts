// A manual refresh (including one after a trigger) supersedes any older GET.
// Periodic reads wait for the preceding read to finish instead of piling up on a slow NAS.
export function pollStatus<T>(
  read: (signal: AbortSignal) => Promise<T>,
  receive: (status: T) => void,
  fail: (error: unknown) => void,
  interval: number | null = 5000,
  initialDelay = 0,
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
      if (!current.signal.aborted && interval !== null) timer = setTimeout(() => void refresh(), interval)
    }
  }

  if (initialDelay > 0) timer = setTimeout(() => void refresh(), initialDelay)
  else void refresh()
  return {
    refresh,
    stop() {
      stopped = true
      clearTimeout(timer)
      request?.abort()
    },
  }
}
