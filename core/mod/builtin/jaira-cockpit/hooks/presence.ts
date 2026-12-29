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
  const got = parse<{ state?: string; until?: string; all?: boolean; untold?: unknown[]; mandate?: boolean; by_person?: boolean }>(json)
  const untold = (got?.untold?.length ?? 0) > 0 ? { isUntold: true as const } : {}
  const mandate = got?.mandate === true ? { hasMandate: true as const, ...(got.state === 'away' && got.by_person === true ? { isActing: true as const } : {}) } : {}
  if (got?.state !== 'phone' && got?.state !== 'away') return { state: 'here', ...untold, ...mandate }
  const until = Date.parse(got.until ?? '')
  return { state: got.state, ...(Number.isNaN(until) ? {} : { until }), ...(got.all === true ? { isAll: true as const } : {}), ...untold, ...mandate }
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

// Whether a message of the person's own says that they are leaving, and nothing else.
// jaira believes only their word that they are away, and an agent that passes it on
// is none, so the cockpit hears it here: that sentence is the whole message, with no
// more in it than a time of day. Said another way it goes unheard, and the teamlead accepts
// nothing; heard wrongly it would accept beside a person who sits there.
const LEAVES = new RegExp(
  "^\\s*(?:(?:ok|okay|so|gut|ладно|ок|всё|все)[,.!]?\\s+)?(?:"
  + "i(?:['’]m| am) (?:off|away|leaving|gone)(?: now)?"
  + "|ich bin (?:(?:jetzt|dann|mal|nun) ){0,2}weg"
  + "|(?:я )?(?:уш[её]л|ушла|ухожу|отош[её]л|отошла)"
  + ")(?:\\s+(?:until|till|bis|до)\\s+\\d{1,2}(?:[:.]\\d{2})?(?:\\s*(?:uhr|h|am|pm))?)?[\\s.!]*$", 'i')

export const saysAway = (text: string): boolean => LEAVES.test(text)

// Set on a jaira command that the person's own press or message started: jaira takes
// it for theirs (internal/cli/mandate.go). The others are an agent's marks, which
// this process has where an agent started it.
export const BY_PERSON = { JAIRA_PRESSED_BY_PERSON: '1', JAIRA_SESSION_ID: '', CLAUDE_SESSION_ID: '', CLAUDECODE: '' }
