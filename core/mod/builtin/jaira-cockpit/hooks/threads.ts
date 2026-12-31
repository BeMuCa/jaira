// Conversation threads: a person jumps between subjects, and five turns later
// nobody knows whether an idea became a ticket, was forgotten, or got a
// question back that was never answered. After each of the person's turns a
// cheap model files the turn under a thread and says where the thread stands.
// Pure; register.tsx makes the model call and keeps the threads.

import { chosen, type Written } from './asks.ts'

export type Thread = {
  id: number
  title: string
  // One line per turn the thread got, oldest first, the last few kept.
  lines: string[]
  ticket?: string
  // The question the assistant put to the person and nobody answered yet,
  // the ticket it is about, that ticket's title once looked up, and the
  // choices it named; all four go together.
  question?: string
  about?: string
  aboutTitle?: string
  options?: string[]
  // When the question was asked (ms), and the lane the ticket it is about
  // stood in then, read with its title; a ticket that leaves that lane
  // settles the question (CSQXKR).
  askedAt?: number
  aboutLane?: string
  // When the same open question was put again (ms): a closing on the board
  // older than that was of the earlier asking.
  againAt?: number
  // Set on a question kept word for word (2AYQY0): what stands under its
  // first line. Nothing the cheap model files replaces such a question.
  written?: true
  body?: string
  // The session the thread was last touched in, and when (ms). The list is
  // the project's: a question shows in every session, a thread without one
  // only in its own.
  session?: string
  touchedAt?: number
  // The full id of the session that asked the open question: where its answer
  // goes (J5PZMF). Not `session`, which another session's turn may take over.
  askedBy?: string
  lastTurn: number
}

// A session's own threads and every open question of the project.
export function seenBy(threads: readonly Thread[], session: string): Thread[] {
  return threads.filter(t => t.question !== undefined || t.session === undefined || t.session === session)
}

const OPTIONS = 9

export const STALE_TURNS = 5
const LINES = 6
const THREADS = 30
const FOREIGN_MS = 7 * 24 * 60 * 60 * 1000

export type Mark = '->' | '?' | '~' | ' '

// -> a ticket holds it; ? a question waits for the person; ~ left lying:
// STALE_TURNS turns with neither; blank: still being talked about.
export function markOf(t: Thread, turn: number): Mark {
  if (t.question !== undefined) return '?'
  if (t.ticket !== undefined) return '->'
  return turn - t.lastTurn >= STALE_TURNS ? '~' : ' '
}

export function tally(threads: readonly Thread[], turn: number): { questions: number; stale: number } {
  let questions = 0
  let stale = 0
  for (const t of threads) {
    const m = markOf(t, turn)
    if (m === '?') questions++
    else if (m === '~') stale++
  }
  return { questions, stale }
}

const clip = (s: string, n: number) => (s.length <= n ? s : `${s.slice(0, n - 1)}…`)

// The request to the cheap model: the threads so far, the person's message,
// the assistant's answer to it. `withTickets` false on a project without a
// board: then no thread can stand on a ticket.
export function classifyPrompt(threads: readonly Thread[], human: string, answer: string, withTickets: boolean): string {
  const known = threads.length === 0
    ? '(none yet)'
    : threads.map(t => `#${t.id} ${t.title}${t.ticket ? ` [ticket ${t.ticket}]` : ''}${t.question ? ` [open question${t.about ? ` on ${t.about}` : ''}: ${t.question}]` : ''}`).join('\n')
  return [
    'You sort one turn of a conversation between a person and an AI assistant into threads.',
    'A thread is one subject the person raised. Reply with ONE JSON object and nothing else:',
    '{"thread": <number of an existing thread, or null for a new one>, "title": "<thread title, at most 8 words, in English>",',
    ' "line": "<what happened in this turn, one short line, in English>",',
    withTickets
      ? ' "ticket": "<the 6-character jaira ticket id the assistant created or linked for this thread in this turn, or null>",'
      : ' "ticket": null,',
    ' "question": "<a question the assistant asked the person in this turn that the person must answer, one line, quoted in the assistant\'s own words and language, never translated, or null>",',
    withTickets
      ? ' "about": "<the 6-character jaira ticket id that question is about, or null>",'
      : ' "about": null,',
    ' "options": [<the answers that question offered the person to choose from, each a short string as the assistant worded it; [] when it offered none>],',
    ' "answered": [{"thread": <number of a thread whose open question the person\'s message answers>, "answer": "<the words of that message that answer it, copied exactly>"}]}',
    '',
    'Threads so far:',
    known,
    '',
    'The person wrote:',
    clip(human, 4000),
    '',
    'The assistant answered:',
    clip(answer, 6000),
  ].join('\n')
}

export type Filing = {
  thread: number | null
  title: string
  line: string
  ticket: string | null
  question: string | null
  about: string | null
  options: string[]
  answered: number[]
  // The person's words that answered each of those threads, where given.
  words?: Record<number, string>
}

export function parseFiling(text: string): Filing | undefined {
  const json = /\{[\s\S]*\}/.exec(text)?.[0]
  if (json === undefined) return undefined
  let raw: Record<string, unknown>
  try {
    raw = JSON.parse(json) as Record<string, unknown>
  } catch {
    return undefined
  }
  const str = (v: unknown) => (typeof v === 'string' && v.trim() !== '' ? v.trim() : null)
  const id = (v: unknown) => {
    const s = str(v)
    return s !== null && /^[0-9A-Za-z]{6}$/.test(s) ? s.toUpperCase() : null
  }
  const options = Array.isArray(raw.options)
    ? raw.options.map(str).filter((o): o is string => o !== null).map(o => clip(o, 160)).slice(0, OPTIONS)
    : []
  const settles = (Array.isArray(raw.answered) ? raw.answered : [])
    .map(a => (typeof a === 'object' && a !== null ? a as { thread?: unknown; answer?: unknown } : { thread: a, answer: undefined }))
    .filter((a): a is { thread: number; answer: unknown } => typeof a.thread === 'number')
  const words = Object.fromEntries(settles.flatMap(a => { const w = str(a.answer); return w === null ? [] : [[a.thread, w]] }))
  return {
    thread: typeof raw.thread === 'number' ? raw.thread : null,
    title: str(raw.title) ?? '…',
    line: str(raw.line) ?? '',
    ticket: id(raw.ticket),
    question: str(raw.question),
    about: id(raw.about),
    options,
    answered: settles.map(a => a.thread),
    ...(Object.keys(words).length > 0 ? { words } : {}),
  }
}

// A thread whose question is answered: the question goes, and with it what
// belonged to it.
export function answered(t: Thread, turn: number): Thread {
  const { question: _q, about: _a, aboutTitle: _t, options: _o, askedAt: _at, againAt: _ag, aboutLane: _l, askedBy: _s, written: _w, body: _b, ...rest } = t
  return { ...rest, lastTurn: turn }
}

// The threads after this turn's filing; now: when it was asked, for a new
// question.
export function file(threads: readonly Thread[], f: Filing, turn: number, now?: number, session?: string, asker?: string): Thread[] {
  const next = threads.map(t => (f.answered.includes(t.id) ? answered(t, turn) : t))
  const found = f.thread === null ? -1 : next.findIndex(t => t.id === f.thread)
  // A question kept word for word is never replaced: another one gets a
  // thread of its own.
  const at = found >= 0 && f.question !== null && next[found]!.written ? -1 : found
  const base: Thread = at >= 0
    ? next[at]!
    : { id: Math.max(0, ...threads.map(t => t.id)) + 1, title: clip(f.title, 80), lines: [], lastTurn: turn }
  // A new question brings its own ticket and choices; none keeps the open one
  // as it was, unless this very turn answered it.
  const kept = f.answered.includes(base.id) ? answered(base, turn) : base
  // The same question asked again on its thread keeps the moment it was
  // first asked.
  const askedAt = base.question === f.question && base.askedAt !== undefined ? base.askedAt : now
  const asked: Thread = f.question === null
    ? kept
    : {
      ...answered(base, turn),
      question: f.question,
      ...(askedAt !== undefined ? { askedAt } : {}),
      ...(base.question === f.question && now !== undefined ? { againAt: now } : {}),
      ...(asker !== undefined ? { askedBy: asker } : {}),
      ...(f.about !== null ? { about: f.about } : {}),
      ...(f.options.length > 0 ? { options: f.options } : {}),
    }
  const updated: Thread = {
    ...asked,
    lines: f.line === '' ? base.lines : [...base.lines, clip(f.line, 160)].slice(-LINES),
    lastTurn: turn,
    ...(f.ticket !== null ? { ticket: f.ticket } : {}),
    ...touch(session, now),
  }
  if (at >= 0) next[at] = updated
  else next.push(updated)
  return capped(next, updated.id, session, now)
}

const touch = (session: string | undefined, now: number | undefined) =>
  ({ ...(session !== undefined ? { session } : {}), ...(now !== undefined ? { touchedAt: now } : {}) })

// Whether the thread's question is this one: a ticket's own, as another may
// ask in the same words.
export const isSame = (t: Thread, a: Written) => t.written === true && t.question === a.title && t.about === a.ticket

// The threads with these questions, each on a thread of its own. One that is
// open already - the same title on the same ticket - takes the new wording
// and keeps the moment it was first asked; the lane it waits in is read anew.
export function filed(threads: readonly Thread[], asks: readonly Written[], turn: number, now: number, session: string, asker?: string): Thread[] {
  let next = [...threads]
  for (const a of asks) {
    const at = next.findIndex(t => isSame(t, a))
    const old = next[at]
    const { body: _b, aboutTitle: _t, aboutLane: _l, ...kept } = old ?? {} as Partial<Thread>
    const thread: Thread = {
      ...(old !== undefined ? { ...kept as Thread, againAt: now } : { id: Math.max(0, ...next.map(t => t.id)) + 1, title: clip(a.title, 80), lines: [], question: a.title, askedAt: now }),
      written: true,
      ...(asker !== undefined ? { askedBy: asker } : {}),
      ...(a.ticket !== undefined ? { about: a.ticket } : {}),
      ...(a.body !== undefined ? { body: a.body } : {}),
      options: a.options,
      lastTurn: turn,
      ...touch(session, now),
    }
    if (old !== undefined) next[at] = thread
    else next.push(thread)
    next = capped(next, thread.id, session, now)
  }
  return next
}

// At most THREADS threads: the ones touched longest ago go first. Neither
// the thread this turn touched nor one whose question still waits is ever
// dropped (CSQXKR), however many of them there are; nor is the newest, whose
// id the next new thread counts on from.
// Counted per session; another session's go once nobody touched them for a
// week.
function capped(all: Thread[], touched: number, session: string | undefined, now = 0): Thread[] {
  const newest = Math.max(...all.map(t => t.id))
  const isMine = (t: Thread) => session === undefined || t.session === undefined || t.session === session
  const threads = all.filter(t => isMine(t) || t.question !== undefined || t.id === newest || now - (t.touchedAt ?? now) < FOREIGN_MS)
  const mine = threads.filter(isMine)
  const over = mine.length - THREADS
  if (over <= 0) return threads
  const drop = new Set(mine.filter(t => t.question === undefined && t.id !== touched && t.id !== newest).sort((a, b) => a.lastTurn - b.lastTurn || a.id - b.id).slice(0, over).map(t => t.id))
  return threads.filter(t => !drop.has(t.id))
}

export function listThreads(threads: readonly Thread[], turn: number, title: string, none: string): string {
  if (threads.length === 0) return none
  const rows = [...threads].reverse().map(t => {
    const mark = markOf(t, turn)
    const stand = mark === '->' ? ` -> ${t.ticket}` : mark === '?' ? ` ? ${t.question}` : ''
    const last = t.lines.at(-1)
    return `${mark} #${t.id} ${t.title}${stand}${last ? `\n     ${last}` : ''}`
  })
  return `${title}\n${rows.join('\n')}`
}

// One question waiting for the person, as the 'Waiting for you' pane lists it.
export type Ask = {
  thread: number
  // The ticket it is about: the one named with the question, else the
  // thread's own; undefined where neither is known.
  ticket?: string
  title: string
  question: string
  options: string[]
  askedAt?: number
  againAt?: number
  // What stands under a question kept word for word.
  body?: string
  written?: true
  askedBy?: string
  // The lane its ticket waits in (aboutLane of its thread).
  lane?: string
  // Set once it is settled, with how; answer: what the person said.
  answeredAt?: number
  settled?: Settled
  answer?: string
  // Since when a cockpit is passing on an answer given on the board; gone once
  // it went out (BDA5BZ).
  sending?: number
}
// replaced: another question took its place on its thread.
export type Settled = 'answered' | 'dismissed' | 'moved' | 'replaced'

// How long a settled question stays in the pane, dimmed.
export const ANSWERED_MS = 24 * 60 * 60 * 1000
// One whose answer did not go out yet waits longer for a cockpit to open.
const UNSENT_MS = 14 * ANSWERED_MS

// Every open question, the one asked last first.
export function asksOf(threads: readonly Thread[]): Ask[] {
  return [...threads]
    .filter(t => t.question !== undefined)
    // Turns are counted per session, so the clock comes first.
    .sort((a, b) => (b.askedAt ?? 0) - (a.askedAt ?? 0) || b.lastTurn - a.lastTurn || b.id - a.id)
    .map(t => {
      const ticket = t.about ?? t.ticket
      return {
        thread: t.id,
        ...(ticket !== undefined ? { ticket } : {}),
        // '' : looked up, and jaira had no title for it.
        title: (t.about !== undefined ? t.aboutTitle : undefined) || t.title,
        question: t.question!,
        options: t.options ?? [],
        ...(t.askedAt !== undefined ? { askedAt: t.askedAt } : {}),
        ...(t.againAt !== undefined ? { againAt: t.againAt } : {}),
        ...(t.written ? { written: true as const } : {}),
        ...(t.body !== undefined ? { body: t.body } : {}),
        ...(t.askedBy !== undefined ? { askedBy: t.askedBy } : {}),
        ...(t.about !== undefined && t.aboutLane !== undefined ? { lane: t.aboutLane } : {}),
      }
    })
}

// What a pick sends into the session: the ticket, or the thread's title where
// there is none, and the choice - 'VTSF24: yes'. A question kept word for
// word is named too: a ticket may have several.
export function answerLine(a: Ask, choice: string): string {
  return `${a.written ? [a.ticket, a.question].filter(x => x !== undefined).join(' ') : a.ticket ?? a.title}: ${choice}`
}

// The one question the person's message answers by its opening words - what
// 'Answer in the chat' put into the prompt - and what they typed after them.
export function answeredBy(asks: readonly Ask[], human: string): { ask: Ask; words: string } | undefined {
  const hits = asks.filter(a => human.startsWith(answerLine(a, '').trimEnd()))
  const words = hits.length === 1 ? human.slice(answerLine(hits[0]!, '').trimEnd().length).trim() : ''
  return words === '' ? undefined : { ask: hits[0]!, words }
}

// The tickets a question names whose title is not looked up yet.
export function untitled(threads: readonly Thread[]): string[] {
  return [...new Set(threads.filter(t => t.question !== undefined && t.about !== undefined && t.aboutTitle === undefined).map(t => t.about!))]
}

// The threads with a ticket's title written onto every question about it;
// '' where jaira had none, so it is not looked up again. lane: the lane the
// ticket stands in now, which the question waits on - a question kept word
// for word only in a person's lane: a worker moving on answers nothing.
export function titled(threads: readonly Thread[], ticket: string, title: string, lane?: string, isPersons = false): Thread[] {
  return threads.map(t => (t.question !== undefined && t.about === ticket && t.aboutTitle === undefined
    ? { ...t, aboutTitle: clip(title, 120), ...(lane !== undefined && lane !== '' && (isPersons || !t.written) ? { aboutLane: lane } : {}) }
    : t))
}

// The tickets whose lane open questions wait on.
export function watched(threads: readonly Thread[]): string[] {
  return [...new Set(threads.filter(t => t.question !== undefined && t.about !== undefined && t.aboutLane !== undefined).map(t => t.about!))]
}

// The threads with every question settled whose ticket left the lane it was
// asked in. lanes: each watched ticket's lane now; null where jaira no
// longer knows it; a ticket missing from it is not known yet and stays.
export function moved(threads: readonly Thread[], lanes: ReadonlyMap<string, string | null>, turn: number): Thread[] {
  return threads.map(t => {
    if (t.question === undefined || t.about === undefined || t.aboutLane === undefined || !lanes.has(t.about)) return t
    return lanes.get(t.about) === t.aboutLane ? t : answered(t, turn)
  })
}

// The questions open before a change and gone after it, settled at now by
// how, or by the person's words in answers (by askKey), which may name an
// option by its number or label unless isAsWritten.
// A thread missing from after was dropped to keep the list short, not
// answered: its question settles nothing.
export function settled(before: readonly Thread[], after: readonly Thread[], now: number, how?: Settled, answers?: ReadonlyMap<string, string>, isAsWritten = false): Ask[] {
  const kept = new Set(after.map(t => t.id))
  // With the moment it was asked: one answered and put again word for word in
  // the same round is a new question, and the old one is settled.
  const still = new Set(after.filter(t => t.question !== undefined).map(t => `${t.id}\n${t.question}\n${t.askedAt ?? ''}`))
  return asksOf(before)
    .filter(a => kept.has(a.thread) && !still.has(`${a.thread}\n${a.question}\n${a.askedAt ?? ''}`))
    .map(a => {
      const said = answers?.get(askKey(a))
      const by = said !== undefined ? 'answered' : how
      return { ...a, answeredAt: now, ...(by !== undefined ? { settled: by } : {}), ...(said !== undefined ? { answer: isAsWritten ? said : chosen(a.options, said) } : {}) }
    })
}

// The settled questions with the person's words (by askKey) on those that were
// settled without any; over: these.
export function answeredLate(done: readonly Ask[], answers: ReadonlyMap<string, string>, now: number): { done: Ask[]; over: Ask[] } {
  const over: Ask[] = []
  const rest = done.filter(a => {
    const said = answers.get(askKey(a))
    if (said === undefined || a.answer !== undefined) return true
    over.push({ ...a, answeredAt: now, settled: 'answered', answer: chosen(a.options, said) })
    return false
  })
  return { done: recent([...over, ...rest], now), over }
}

// The settled questions still shown: the last 24 hours, settled last first.
export function recent(done: readonly Ask[], now: number): Ask[] {
  return done.filter(a => a.answeredAt !== undefined && now - a.answeredAt < (a.sending === undefined ? ANSWERED_MS : UNSENT_MS)).sort((a, b) => b.answeredAt! - a.answeredAt!)
}

const two = (n: number) => String(n).padStart(2, '0')

// A moment as the pane says it: 'today 07:12', another day '23.11. 21:40',
// in local time.
export function whenOf(at: number, now: number): string {
  const d = new Date(at)
  const n = new Date(now)
  const time = `${two(d.getHours())}:${two(d.getMinutes())}`
  return d.toDateString() === n.toDateString() ? `today ${time}` : `${two(d.getDate())}.${two(d.getMonth() + 1)}. ${time}`
}

// Every text the pane shows of these questions that a translation changes:
// each question and each option, once.
export function askTexts(asks: readonly Ask[]): string[] {
  return [...new Set(asks.flatMap(a => [a.question, ...(a.body !== undefined ? [a.body] : []), ...(a.answeredAt === undefined ? a.options : a.answer !== undefined ? [a.answer] : [])]))]
}

// The cheap model's prompt for the pane's Translate: every text in one call,
// back as one JSON array of as many strings in the same order.
export function asksTranslatePrompt(language: string, texts: readonly string[]): string {
  return [
    `Translate each text below into ${language}, plainly. Each is a question an AI assistant put to a person, or one of the answers it offered.`,
    'Keep code identifiers, file paths, commands and ticket handles exactly as written. Add nothing a text does not say.',
    `Answer with a JSON array of exactly ${texts.length} strings, in the same order, and nothing else.`,
    '',
    JSON.stringify(texts),
  ].join('\n')
}

// Which question it is: another session may have put a new one on its thread
// since it was shown, and an answer to the old one is none to that.
export function askKey(a: Pick<Ask, 'thread' | 'question' | 'askedAt'>): string {
  return JSON.stringify([a.thread, a.question, a.askedAt ?? null])
}
const isAsk = (t: Thread, keys: { has: (key: string) => boolean }) =>
  t.question !== undefined && keys.has(askKey({ thread: t.id, title: '', question: t.question, options: [], ...(t.askedAt !== undefined ? { askedAt: t.askedAt } : {}) }))

// The threads with these questions (askKey) taken as answered, at this turn.
export function answer(threads: readonly Thread[], keys: { has: (key: string) => boolean }, turn: number): Thread[] {
  return threads.map(t => (isAsk(t, keys) ? answered(t, turn) : t))
}
