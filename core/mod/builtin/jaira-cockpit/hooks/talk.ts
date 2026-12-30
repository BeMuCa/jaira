// The tickets the person and Claude are talking about: the handles in the
// person's last message and in Claude's last answer. A handle is all that is
// read; what is said about it is not. Rules and words over plain values.

import { isPersons, parse } from './board.ts'

// A ticket named in the talk, as its board has it. step: the lane it could go
// to next by a press, and what the gate there still asks for.
export type Talked = { id: string; board?: string; title: string; goal: string; lane: string; step?: { to: string; missing?: string } }

// What of a text is the writer's own. Somebody else's is code and output between
// fences, in a list too, quoted lines, and what tags frame, as an agent's report is.
function ownOf(text: string): string {
  const own: string[] = []
  let fence = ''
  for (const line of text.split('\n')) {
    const bare = line.trim()
    if (fence !== '') {
      if (/^(`+|~+)$/.test(bare) && bare.startsWith(fence)) fence = ''
      continue
    }
    // Backticks later in its line make it code inside a sentence, not a fence.
    const inside = line.replace(/^(?:\s|[-*+]\s|\d+[.)]\s)+/, '')
    fence = /^(?:`{3,}(?!.*`)|~{3,})/.exec(inside)?.[0] ?? ''
    if (fence === '' && !inside.startsWith('>')) own.push(line)
  }
  return own.join('\n').replace(/<([a-z][\w-]*)(?:\s[^<>]*)?>[\s\S]*?<\/\1>/gi, '\n')
}

// A paste of one line is something the person says, an id most of all; a longer
// one is a document.
export const isDocument = (pasted: string): boolean => pasted.trim().includes('\n') || pasted.length > 200

// The handles a text names, once each, in its order; what was pasted into it
// left out. Whether there is such a ticket is not asked here.
export function handlesIn(text: string, pasted: readonly string[] = []): string[] {
  // The box may trim a line or turn a tab into spaces.
  const plain = (x: string) => x.replace(/\r\n?/g, '\n').replace(/[^\S\n]+/g, ' ').replace(/ ?\n ?/g, '\n').trim()
  let own = plain(text)
  // The longest first: a short one may stand inside it.
  for (const p of pasted.map(plain).sort((a, b) => b.length - a.length)) if (p !== '') own = own.split(p).join('\n')
  return [...new Set([...ownOf(own).matchAll(/(?<![\p{L}\p{N}])[0-9A-Z]{6}(?![\p{L}\p{N}])/giu)].map(m => m[0].toUpperCase()))]
}

type Lane = Parameters<typeof isPersons>[0]
type Ticket = { handle: string; title?: string; goal?: string; status: string; next_lane?: string }

// These handles as tickets, in their order; one that is on no board is left
// out. A step by one press is there only for a ticket nobody works on in its
// lane: an agent moves its own, and a person's lane has the Acceptance pane.
export function talkedOf(boards: readonly { name?: string; lanes: string; list: string }[], ids: readonly string[]): Talked[] {
  const known = new Map<string, Talked>()
  for (const b of boards) {
    const lanes = new Map((parse<{ lanes: Lane[] }>(b.lanes)?.lanes ?? []).map(l => [l.id, l]))
    for (const x of parse<{ tickets: Ticket[] }>(b.list)?.tickets ?? []) {
      if (!ids.includes(x.handle) || known.has(x.handle)) continue
      const lane = lanes.get(x.status)
      const rests = lane !== undefined && lane.agentic !== true && lane.terminal !== true && !isPersons(lane)
      const to = rests && x.next_lane && x.next_lane !== x.status && lanes.has(x.next_lane) ? x.next_lane : undefined
      known.set(x.handle, { id: x.handle, ...(b.name === undefined ? {} : { board: b.name }), title: x.title ?? '', goal: (x.goal ?? '').trim(), lane: x.status, ...(to === undefined ? {} : { step: { to } }) })
    }
  }
  return ids.flatMap(id => known.get(id) ?? [])
}

// What the band shows, no taller than its rows were before: the tickets
// talked about first, then those that wait for the person, each ticket once.
export function bandRows<W extends { id: string }>(talked: readonly Talked[], waiting: readonly W[], rows: number, o: { talk: boolean; waiting: boolean }): { talked: Talked[]; waiting: W[]; moreTalked: number; moreWaiting: number } {
  const top = o.talk ? [...talked] : talked.slice(0, rows)
  const rest = waiting.filter(w => !top.some(x => x.id === w.id))
  const below = o.waiting ? rest : rest.slice(0, Math.max(0, rows - top.length))
  return { talked: top, waiting: below, moreTalked: talked.length - top.length, moreWaiting: rest.length - below.length }
}

// ── words ────────────────────────────────────────────────────────────────
// Here and not in texts.ts: the web page is built from that file.
export const talkWords = {
  open: 'Open',
  step: (to: string) => `Move to ${to}`,
  // Why there is no button for the step.
  missing: (to: string, why: string) => `${to} not yet: ${why}`,
  more: (n: number) => `+${n} more talked about`,
  fewer: 'fewer talked about',
  moved: (id: string, to: string) => `${id}: moved to ${to}`,
  left: (id: string, was: string, now: string) => `${id} is no longer in ${was} but in ${now || 'an unknown lane'}: nothing was moved`,
  unread: (id: string) => `${id} could not be read: nothing was moved`,
}

// A gate's refusal in one line: its first reasons, how many more there are.
export function missingOf(refusal: string): string {
  const all = refusal.split('\n').map(x => x.trim()).filter(x => x !== '')
  const first = (all[0] ?? '').replace(/\. .*$/, '')
  return `${first.length > 90 ? `${first.slice(0, 89)}…` : first}${all.length > 1 ? ` (+${all.length - 1})` : ''}`
}
