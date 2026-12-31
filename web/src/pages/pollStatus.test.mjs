import assert from 'node:assert/strict'
import { test } from 'node:test'
import { setImmediate as flush } from 'node:timers/promises'
import { pollStatus } from './pollStatus.ts'

function pending() {
  let resolve, reject
  const promise = new Promise((res, rej) => { resolve = res; reject = rej })
  return { resolve, reject, read: () => promise }
}

test('a refresh after manual execution ignores the superseded status response', async (t) => {
  const old = pending()
  const fresh = pending()
  const reads = [old, fresh]
  const signals = []
  const results = []
  const errors = []
  const poll = pollStatus(signal => {
    signals.push(signal)
    return reads.shift().read()
  }, state => results.push(state), err => errors.push(err))
  t.after(() => poll.stop())

  const updated = poll.refresh()
  assert.equal(signals[0].aborted, true)
  fresh.resolve('running')
  await updated
  old.resolve('idle')
  await flush()
  assert.deepEqual(results, ['running'])
  assert.deepEqual(errors, [])
})

test('slow requests never overlap on the timer; a failed read retries and recovers', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const first = pending()
  const second = pending()
  const reads = [first, second]
  let calls = 0
  const results = []
  const errors = []
  const poll = pollStatus(() => reads[calls++].read(), r => results.push(r), e => errors.push(e.message))
  t.after(() => poll.stop())
  t.mock.timers.tick(15000)
  assert.equal(calls, 1)
  first.reject(new Error('unavailable'))
  await flush()
  assert.deepEqual(errors, ['unavailable'])
  t.mock.timers.tick(4999)
  assert.equal(calls, 1)
  t.mock.timers.tick(1)
  assert.equal(calls, 2)
  second.resolve('ready')
  await flush()
  assert.deepEqual(results, ['ready'])
})

test('cleanup aborts active reads and prevents stale errors or later requests', async () => {
  const inFlight = pending()
  let calls = 0
  let captured
  const events = []
  const poll = pollStatus(signal => {
    calls++
    captured = signal
    return inFlight.read()
  }, r => events.push(r), e => events.push(e.message))
  poll.stop()
  assert.equal(captured.aborted, true)
  inFlight.reject(new Error('aborted'))
  await poll.refresh()
  await flush()
  assert.equal(calls, 1)
  assert.deepEqual(events, [])
})

test('one-shot reads do not repeat after success or failure', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  for (const value of [true, false]) {
    let calls = 0
    const poll = pollStatus(async () => {
      calls++
      if (!value) throw new Error('offline')
    }, () => {}, () => {}, null)
    await flush()
    t.mock.timers.tick(60000)
    assert.equal(calls, 1)
    poll.stop()
  }
})

test('delayed QR reads stop on confirmation and ignore replaced sessions', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const old = pending()
  const seen = []
  let calls = 0
  function start(read) {
    const poll = pollStatus(() => { calls++; return read() }, value => {
      seen.push(value)
      poll.stop()
    }, () => {}, 2000, 2000)
    return poll
  }
  start(old.read).stop()
  const first = start(old.read)
  t.mock.timers.tick(1999)
  assert.equal(calls, 0)
  t.mock.timers.tick(12000)
  assert.equal(calls, 1)
  first.stop()
  start(async () => 'new')
  t.mock.timers.tick(2000)
  old.resolve('old')
  await flush()
  t.mock.timers.tick(60000)
  assert.deepEqual(seen, ['new'])
  assert.equal(calls, 2)
})
