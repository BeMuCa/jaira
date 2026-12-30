import { describe, expect, test } from 'claude-code/testing'
import { durationOf, INTERVALS, intervalsOf, runsWith } from '../hooks/intervals.ts'

describe('how often the cockpit repeats things (7ZB172)', () => {
  test('a duration as jaira writes it', () => {
    for (const [text, ms] of [['90s', 90_000], ['1h30m', 5_400_000], ['1.5m', 90_000], ['250ms', 250], [' 10m ', 600_000], ['+30s', 30_000], ['.5h', 1_800_000], ['1.m', 60_000], ['1ns', 1e-6], ['2562047h', 2562047 * 3_600_000]] as const) expect(durationOf(text)).toBe(ms)
    for (const bad of ['', '0s', '0.5ns', '2562048h', '9999999h', '10', '-5m', 'ten', '5 m', 5, null, undefined, {}]) expect(durationOf(bad)).toBe(undefined)
  })

  test('the default where nothing counts, the floor below it', () => {
    const usual = Object.fromEntries(Object.entries(INTERVALS).map(([id, { ms }]) => [id, ms]))
    for (const json of [undefined, '', 'broken', 'null', '[]', '{"every":"5m"}', '{"every":null}', '{"every":["x"]}', '{"every":5}', '{"every":{"cockpit-phone":"soon"}}']) expect(intervalsOf(json)).toEqual(usual as never)
    expect(intervalsOf('{"every":{"cockpit-phone":"1m","cockpit-cleanup":"1s"}}')).toEqual({ ...usual, 'cockpit-phone': 60_000, 'cockpit-cleanup': 300_000 } as never)
  })

  test('the ceiling above it, and the name of the entry in any case', () => {
    expect(intervalsOf('{"Every":{"cockpit-messages":"5h","cockpit-phone":"5h","cockpit-phone-asks":"5h","cockpit-cleanup":"9000h"}}'))
      .toEqual({ 'cockpit-messages': 600_000, 'cockpit-phone': 60_000, 'cockpit-phone-asks': 10_000, 'cockpit-pull-requests': 300_000, 'cockpit-cleanup': 7_776_000_000 } as never)
  })

  test('what ran is kept beside what other sessions wrote, the later time counts', () => {
    const at = (ms: number) => new Date(ms).toISOString()
    const was = JSON.stringify({ a: at(5_000), b: at(1_000), c: 'x' })
    expect(JSON.parse(runsWith(was, new Map([['a', 2_000], ['b', 3_000], ['d', 4_000]])))).toEqual({ a: at(5_000), b: at(3_000), c: 'x', d: at(4_000) })
    for (const broken of [undefined, 'no', '[]', 'null']) expect(JSON.parse(runsWith(broken, new Map([['a', 1_000]])))).toEqual({ a: at(1_000) })
  })
})
