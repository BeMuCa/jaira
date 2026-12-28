// Where the person is, as `jaira away --json` says it: at the computer, on the
// phone or away (E38458). Pure; register.tsx reads, sets and tells it.

import { parse } from './board.ts'
import { isPersonsPrompt } from './cache.ts'
import type { Presence } from '../types'

export const AT_COMPUTER: Presence = { state: 'here' }

// How long nobody writes before the band offers 'away'. Offered only: who writes
// nothing may still be reading.
export const SILENT_MS = 45 * 60_000

export function presenceOf(json: string): Presence {
  const got = parse<{ state?: string; until?: string; all?: boolean; away_from?: string }>(json)
  if (got?.state !== 'phone' && got?.state !== 'away') return { state: 'here', ...(got?.away_from ? { isUntold: true as const } : {}) }
  const until = Date.parse(got.until ?? '')
  return { state: got.state, ...(Number.isNaN(until) ? {} : { until }), ...(got.all === true ? { isAll: true as const } : {}), ...(got.away_from ? { isUntold: true as const } : {}) }
}

// The summary `jaira back --json` made of an absence, '' for none.
export const returnOf = (json: string): string => (parse<{ text?: string }>(json)?.text ?? '').trim()

// The first line of a chat the cockpit opens for Explain or Discuss: spawn.sh types
// it, and it arrives as if the person had.
const CHAT_START = /^(?:Erklaere mir in einfachen Worten das Review zu Ticket |Ticket \S+ wartet auf eine Entscheidung von mir|Lies die Datei ".*" ganz und tu, was darin steht\.)/

// Whether the person wrote this themselves, which ends 'away'. Not what an agent, a
// timer or the cockpit sent, nor what another tab typed (<hc>).
export function isWriting(origin: string, text: string): boolean {
  const lead = text.trimStart()
  return isPersonsPrompt(origin, text) && !lead.startsWith('<hc') && !CHAT_START.test(lead)
}
