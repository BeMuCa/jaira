// How often the cockpit repeats what it does by itself (7ZB172). Pure: the person
// changes it on the settings page of the board, S, which writes "every" into their
// settings.json; core/settings/recurring.go has the same table for that page, and a
// test there holds the two together.

import { parse } from './board.ts'

export const INTERVALS = {
  'cockpit-messages': { ms: 20_000, min: 15_000, max: 600_000 },
  'cockpit-phone': { ms: 10_000, min: 5_000, max: 60_000 },
  'cockpit-phone-asks': { ms: 2_000, min: 1_000, max: 10_000 },
  'cockpit-pull-requests': { ms: 300_000, min: 60_000 },
  'cockpit-cleanup': { ms: 600_000, min: 300_000 },
}
export type Repeated = keyof typeof INTERVALS

// As core/settings/recurring.go bounds what names no max.
const LONGEST_MS = 90 * 24 * 3_600_000

const UNITS: Record<string, number> = { ns: 1e-6, us: 1e-3, µs: 1e-3, μs: 1e-3, ms: 1, s: 1_000, m: 60_000, h: 3_600_000 }

// A duration as Go reads it, 90s or 1h30m, for the page reads the same text;
// undefined for anything else.
const PART = '(\\d+\\.?\\d*|\\.\\d+)(ns|us|µs|μs|ms|s|m|h)'
export function durationOf(text: unknown): number | undefined {
  if (typeof text !== 'string' || !new RegExp(`^\\+?(?:${PART})+$`).test(text.trim())) return undefined
  const ms = [...text.matchAll(new RegExp(PART, 'g'))].reduce((sum, [, n, unit]) => sum + Number(n) * UNITS[unit!]!, 0)
  // Go counts in whole nanoseconds, in 64 bits: what does not fit is no time there either.
  return ms >= 1e-6 && ms * 1e6 < 2 ** 63 ? ms : undefined
}

// Every interval as settings.json has it, never outside of its bounds; the default where
// it says nothing that counts, or cannot be read. The name of the entry counts in any
// case, as jaira reads it.
export function intervalsOf(json: string | undefined): Record<Repeated, number> {
  const all = parse<Record<string, Record<string, unknown> | null>>(json ?? '') ?? {}
  const every = all[Object.keys(all).filter(k => k.toLowerCase() === 'every').at(-1) ?? '']
  return Object.fromEntries(
    Object.entries(INTERVALS).map(([id, { ms, min, max }]: [string, { ms: number; min: number; max?: number }]) => [id, Math.min(Math.max(durationOf(every?.[id]) ?? ms, min), max ?? LONGEST_MS)]),
  ) as Record<Repeated, number>
}

// When each task ran last, for the page, beside what other sessions wrote there.
export const RUNS_FILE = 'cockpit-runs.json'
export function runsWith(json: string | undefined, ran: ReadonlyMap<string, number>): string {
  const kept = parse<Record<string, unknown>>(json ?? '')
  const all: Record<string, unknown> = typeof kept === 'object' && kept !== null && !Array.isArray(kept) ? { ...kept } : {}
  for (const [id, at] of ran) {
    const before = Date.parse(String(all[id]))
    if (!(before > at)) all[id] = new Date(at).toISOString()
  }
  return `${JSON.stringify(all)}\n`
}
