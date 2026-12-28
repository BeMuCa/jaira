import { describe, expect, test } from 'claude-code/testing'

import { guard, ttlMs } from '../hooks/cache.ts'
import { add, emptyTotals, row } from '../hooks/metrics.ts'
import { costEq, PRICES, priceOf, writeCost } from '../hooks/prices.ts'
import { CASES } from './cost-cases.ts'

const HOUR = 60 * 60_000

describe('the price table', () => {
  test('says where it comes from and when it was checked', () => {
    expect(PRICES.source).toStartWith('https://platform.claude.com/')
    expect(PRICES.checked).toMatch(/^\d{4}-\d\d-\d\d$/)
  })

  test('finds each of its own keys, bare, dated, dotted, with a window and as Bedrock and Vertex spell it', () => {
    for (const [key, price] of Object.entries(PRICES.models))
      for (const id of [key, `${key}-20260101`, `${key}-latest`, `anthropic/${key.replace(/-(\d+)-(\d+)$/, '-$1.$2')}`, `${key}[1m]`, `us.anthropic.${key}-20260101-v1:0`, `${key}@20260101`])
        expect([id, priceOf(id)]).toEqual([id, price])
  })

  for (const id of ['', 'opus', 'claude-opus-9', 'claude-opus-5-66', 'claude-opus-5.66', 'claude-opus-5.666', 'claude-opus-5_6', 'claude-opus-5-6-next', 'claude-opus-5.6.1', 'claude-sonnet-5x', 'claude-3-5-haiku-20241022', 'gpt-5', 'constructor'])
    test(`does not know ${JSON.stringify(id)}`, () => expect(priceOf(id)).toBeUndefined())
})

describe('what a cache write costs', () => {
  const M = 1_000_000
  for (const [name, input, usd, isGuess] of [
    ['Opus 5.6, an hour', { tokens: M, model: 'claude-opus-5-6', ttl: '1h' }, 8, false],
    ['Opus 5.6, five minutes', { tokens: M, model: 'claude-opus-5-6', ttl: '5m' }, 5, false],
    ['Fable 5.2, an hour', { tokens: M, model: 'claude-fable-5-2', ttl: '1h' }, 16, false],
    ['Haiku 5.5 up to 100k', { tokens: 100_000, model: 'claude-haiku-5-5', ttl: '1h' }, 0.02, false],
    ['Haiku 5.5 past 100k', { tokens: 200_000, model: 'claude-haiku-5-5', ttl: '1h' }, 0.2, false],
    ["the person's own price before the table", { tokens: M, model: 'claude-opus-5-6', ttl: '1h', usdPerMTok: 3 }, 6, false],
    ["the person's own price for an unknown model", { tokens: M, model: 'x', ttl: '5m', usdPerMTok: 2 }, 2.5, false],
    ['an unknown model at the standard price', { tokens: M, model: 'x', ttl: '5m' }, 6.25, true],
  ] as const)
    test(name, () => {
      const cost = writeCost(input)
      expect(Number(cost.usd.toFixed(9))).toBe(usd)
      expect(cost.isGuess).toBe(isGuess)
    })

  test('the guard counts with the lifetime it calls the cache cold by', () => {
    const at = (ttl: number) => guard({ origin: 'composer', text: 'go', tokens: M, now: 3 * HOUR, lastAnswerAt: 0, ttl, threshold: 1, model: 'claude-opus-5-6' })
    expect(at(HOUR)?.usd).toBe(8)
    expect(at(5 * 60_000)?.usd).toBe(5)
  })
})

test('the cache lives as long as the engine says, else by the subscription', () => {
  const window = [{}]
  expect(ttlMs({ rateLimits: window, promptCache: { ttl: '5m' } })).toBe(5 * 60_000)
  expect(ttlMs({ rateLimits: [], promptCache: { ttl: '1h' } })).toBe(HOUR)
  expect(ttlMs({ rateLimits: window })).toBe(HOUR)
  expect(ttlMs({ rateLimits: [] })).toBe(5 * 60_000)
})

describe('cost_eq', () => {
  const usage = (c: (typeof CASES)[number]) => ({
    input_tokens: 1000, cache_creation_input_tokens: 2000, cache_read_input_tokens: 10_000, output_tokens: 7, model: c.model,
    ...(c.hour === null ? {} : { ephemeral_1h_input_tokens: c.hour }),
  })
  for (const c of CASES) test(`${c.model || 'no model'}, an hour: ${c.hour}`, () => expect(Number(costEq(usage(c)).toFixed(6))).toBe(c.costEq))

  test('a session on several models counts each turn at its own', () => {
    const totals = CASES.reduce((t, c) => add(t, usage(c)), emptyTotals())
    const line = row({ arm: 'live', ticket: '', session: 's', lane: 'x', totals, durationMs: 0 })
    expect(line.split(',')[8]).toBe(String(CASES.reduce((n, c) => n + c.costEq, 0)))
  })
})
