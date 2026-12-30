// How often the cockpit repeats what it does by itself (7ZB172). Pure: the person
// changes it on the settings page of the board, S, which writes "every" into their
// settings.json; core/settings/recurring.go has the same table for that page, and a
// test there holds the two together.

import { parse } from './board.ts'

export const INTERVALS = {
  'cockpit-messages': { ms: 20_000, min: 15_000 },
  'cockpit-phone': { ms: 10_000, min: 5_000 },
  'cockpit-phone-asks': { ms: 2_000, min: 1_000 },
  'cockpit-pull-requests': { ms: 300_000, min: 60_000 },
  'cockpit-cleanup': { ms: 600_000, min: 300_000 },
} as const
export type Repeated = keyof typeof INTERVALS

const UNITS: Record<string, number> = { ms: 1, s: 1_000, m: 60_000, h: 3_600_000 }

// A duration as jaira writes it, 90s or 1h30m; undefined for anything else.
export function durationOf(text: unknown): number | undefined {
  if (typeof text !== 'string' || !/^(\d+(\.\d+)?(ms|s|m|h))+$/.test(text.trim())) return undefined
  const ms = [...text.matchAll(/(\d+(?:\.\d+)?)(ms|s|m|h)/g)].reduce((sum, [, n, unit]) => sum + Number(n) * UNITS[unit!]!, 0)
  return ms > 0 ? ms : undefined
}

// Every interval as settings.json has it, never below its floor; the default where it
// says nothing that counts, or cannot be read.
export function intervalsOf(json: string | undefined): Record<Repeated, number> {
  const every = parse<{ every?: Record<string, unknown> }>(json ?? '')?.every
  return Object.fromEntries(
    Object.entries(INTERVALS).map(([id, { ms, min }]) => [id, Math.max(durationOf(every?.[id]) ?? ms, min)]),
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
