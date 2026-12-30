import { describe, expect, test } from 'claude-code/testing'
import { cpuOf, inTurn, isAtWork, lookOf, runOf, standing, STILL_MS, toHear, waitingAgents, withRun, type Watch } from '../hooks/progress.ts'

const MIN = 60_000
const proc = (pid: number, parent: number, session: number, ticks: number) => `p ${pid} S ${parent} ${pid} ${session} 0 -1 4194304 1 2 3 4 ${ticks} 0 0 0 20 0 1 0`

describe('the look at the processes', () => {
  const look = lookOf(['f 0 12', 'f 1 ', proc(1, 0, 1, 900), proc(50, 1, 50, 700), proc(60, 50, 60, 5), 'h 0 60', proc(61, 60, 60, 20), proc(62, 1, 60, 30), proc(63, 61, 63, 40), proc(70, 50, 50, 8), 'p 71', 'cut'].join('\n'))

  test('sizes, holders, and the time of a run with all it started, orphans of its session too', () => {
    expect(look.sizes.get(0)).toBe(12)
    expect(look.sizes.get(1)).toBe(0)
    expect(look.holders.get(0)).toEqual([60])
    expect(cpuOf(look, [60])).toEqual({ 60: 50, 61: 200, 62: 300, 63: 400 })
  })
  test('one process after the other, each at work, is work', () => {
    expect(isAtWork({ at: 0, cpu: { 1: 5, 2: 300_000 } }, { at: MIN, cpu: { 1: 5, 3: 50_000 } })).toBe(true)
    expect(isAtWork({ at: 0, cpu: { 1: 5, 2: 300_000 } }, { at: MIN, cpu: { 1: 5 } })).toBe(false)
  })
  test('nothing printed is nothing known', () => expect(lookOf('')).toEqual({ sizes: new Map(), holders: new Map(), procs: [] }))
})

describe('standing', () => {
  const seen = (at: number, over: object = {}) => ({ at, work: 'b1:10', ticket: 'x', cpu: {}, ends: false, ...over })
  // The state after looking once a minute, over(i) being what look i saw.
  const after = (minutes: number, over: (i: number) => object = () => ({}), from?: Watch) => {
    let w = from
    for (let i = 0; i <= minutes; i++) w = standing(w, seen((w?.at ?? 0) + MIN, over(i)))
    return w!
  }
  test('nothing moves for twenty minutes: the agent hears of it, a minute before nobody does', () => {
    expect(toHear(after(STILL_MS / MIN - 1))).toBe(undefined)
    expect(toHear(after(STILL_MS / MIN))).toBe('agent')
  })
  for (const [name, over] of [
    ['a growing output', (i: number) => ({ work: `b1:${i}` })],
    ['CPU time without any output', (i: number) => ({ cpu: { 7: i * 700 } })],
    ['a new run', (i: number) => ({ work: `b${Math.floor(i / 15)}:0` })],
    ['a ticket that changes', (i: number) => ({ ticket: `t${Math.floor(i / 15)}` })],
    ['a wait that ends by itself', () => ({ ends: true })],
  ] as const) test(`${name}: two days disturb nobody`, () => {
    let w: Watch | undefined
    for (let i = 0; i < 2 * 24 * 60; i++) {
      w = standing(w, seen((w?.at ?? 0) + MIN, over(i)))
      expect(toHear(w)).toBe(undefined)
    }
  })
  test('a loop that only asks whether something has come is no work', () => expect(toHear(after(20, i => ({ cpu: { 7: i * 60 } })))).toBe('agent'))
  test('a machine that slept for a night has looked at nothing', () => {
    const w = standing(after(3), seen(12 * 60 * MIN))
    expect(toHear(w)).toBe(undefined)
  })
  test('told, it has as long again; a word on the ticket is not yet work, and the person hears of it once', () => {
    const told = { ...after(20), still: 0, told: 1 as const }
    expect(toHear(after(18, () => ({}), told))).toBe(undefined)
    expect(toHear(after(19, () => ({}), told))).toBe('person')
    // Its answer to the line, a turn of its own, is none either.
    expect(toHear(after(20, () => ({}), inTurn(told, told.at + MIN)))).toBe('person')
    const noted = after(20, () => ({ ticket: 'noted' }), told)
    expect(toHear(noted)).toBe('person')
    expect(toHear(after(500, () => ({ ticket: 'noted' }), { ...noted, told: 2 }))).toBe(undefined)
  })
  test('told, and then work: the next standstill starts from the front', () => {
    const w = after(21, () => ({ work: 'b2:0' }), { ...after(20), still: 0, told: 2 })
    expect(toHear(w)).toBe('agent')
  })
})

test('only an agent that ended its turn to wait, and has none of its own alive', () => {
  const a = (id: string, status: string, parentId?: string) => ({ id, status, ...(parentId ? { parentId } : {}) })
  expect(waitingAgents([a('1', 'waiting'), a('2', 'waiting', '1'), a('3', 'running'), a('4', 'waiting'), a('5', 'completed', '4'), a('6', 'idle')]).map(x => x.id)).toEqual(['2', '4'])
})

test('the runs a call left in the background', () => {
  expect(runOf('Bash', { command: 'go test\n ./...' }, { backgroundTaskId: 'b1', backgroundOutputPath: '/t/b1.output' }, 5)).toEqual({ id: 'b1', what: 'go test ./...', at: 5, path: '/t/b1.output' })
  const says = 'Command running in background with ID: b1. Output is being written to: /tmp/a b/tasks/b1.output. You will be notified'
  expect(runOf('Bash', { command: 'x' }, { backgroundTaskId: 'b1' }, 5, says)?.path).toBe('/tmp/a b/tasks/b1.output')
  expect(runOf('Bash', { command: 'x' }, { backgroundTaskId: 'b1' }, 5, `coverage written to: cover.output\n${says}`)?.path).toBe('/tmp/a b/tasks/b1.output')
  expect(runOf('Bash', { command: 'x' }, { backgroundTaskId: 'b1' }, 5)).toEqual({ id: 'b1', what: 'x', at: 5 })
  expect(runOf('Monitor', { description: 'CI' }, { taskId: 'm1', timeoutMs: 300 }, 5)).toEqual({ id: 'm1', what: 'CI', at: 5, until: 305 })
  expect(runOf('Monitor', { description: 'CI' }, { taskId: 'm1', timeoutMs: 0, persistent: true }, 5)).toEqual({ id: 'm1', what: 'CI', at: 5 })
  for (const none of [undefined, null, 'text', {}, { stdout: '' }]) expect(runOf('Bash', { command: 'ls' }, none, 5)).toBe(undefined)
  let runs = withRun(undefined, { id: '0', what: '', at: 0 })
  for (let i = 1; i < 50; i++) runs = withRun(runs, { id: String(i), what: '', at: 0 })
  expect(runs.length).toBe(20)
  expect(runs.at(-1)!.id).toBe('49')
})
