// Questions to the person, read and kept word for word (2AYQY0): the block the
// teamlead writes for one, the line that reminds the model of the open ones,
// and the record each leaves under ~/.jaira/questions. Pure; register.tsx
// keeps the list, writes the records and notes the answers.

import { oneLine } from './board.ts'
import { ticketOf } from './digest.ts'
import type { Ask } from './threads.ts'

// One question as it was written. body: everything of it but its first line
// and its options.
export type Written = { ticket?: string; title: string; body?: string; options: string[] }

// The block is the "needs you:" line a report carries, with more under it:
//
//   needs you: 2AYQY0 | Where do open questions live?
//   What the person has to know to answer, as many lines as it takes.
//   1. Per board (Recommended) - a new session sees them
//   2. Per session
//
// It runs to the next such line or the end of the text. A line too many in a
// question is better than one lost, so what follows the options stays in it.
// The options are the numbered list that marks one of its items recommended:
// any other list may be an enumeration, and a wrong button is worse than none.
const MARK = /^ {0,3}(?:#{1,6} +|[-*] +)?(\*\*|__)?needs you:(\*\*|__)?\s*(.*?)\s*$/i
const FENCE = /^\s*(`{3,}|~{3,})(.*)$/
const ITEM = /^ {0,2}(\d+)[.)]\s+(\S.*)$/
const RECOMMENDED = /\((?:recommended|empfohlen|empfehlung|рекоменд\p{L}*)\)/iu
// A handle set apart from the title; six capital letters count here too.
const HEAD = /^[*_`]*([0-9A-HJKMNP-TV-Z]{6})[*_`]*\s*(?:[|·:–—-]\s*(.*))?$/
// Nothing open is said by the word alone, or with a remark in brackets. Any
// other line is a question: one too many is better than one lost. What stands
// under such a line is ordinary text of the answer.
const NOTHING = /^(?:-|–|—|none|nothing|nichts|nein|no|нет|ничего)[.!]?(?:\s*\([^()?]*\)[.!]?)?$/i

// The lines inside a code fence: a block quoted there is an example. A fence
// is closed by one at least as long, and one nothing closes is none; nor is
// '```code```' on one line.
function fenced(lines: readonly string[]): Set<number> {
  const inside = new Set<number>()
  let open: { at: number; mark: string } | undefined
  lines.forEach((l, i) => {
    const [, mark, after] = FENCE.exec(l) ?? []
    if (mark === undefined || (mark.startsWith('`') && after!.includes('`'))) return
    if (open === undefined) open = { at: i, mark }
    else if (mark.startsWith(open.mark) && after!.trim() === '') {
      for (let j = open.at; j <= i; j++) inside.add(j)
      open = undefined
    }
  })
  return inside
}

// The options in the lines, and the lines left without them. A line under an
// item belongs to it up to a blank one, or while indented.
function optionsOf(lines: readonly string[]): { options: string[]; rest: string[] } {
  const code = fenced(lines)
  const lists: number[][][] = []
  let open = false
  lines.forEach((l, i) => {
    const n = code.has(i) ? undefined : ITEM.exec(l)?.[1]
    if (n === '1') lists.push([])
    const list = lists.at(-1)
    if (n !== undefined && list !== undefined && Number(n) === list.length + 1) {
      list.push([i])
      open = true
    } else if (l.trim() === '') open = false
    else if (list !== undefined && (open || /^\s{2,}/.test(l))) list.at(-1)!.push(i)
  })
  const textOf = (item: number[]) => item.map((i, k) => (k === 0 ? ITEM.exec(lines[i]!)![2]! : lines[i]!).trim()).join('\n')
  const chosenList = lists.filter(list => list.length > 1 && list.some(item => RECOMMENDED.test(textOf(item)))).at(-1) ?? []
  const taken = new Set(chosenList.flat())
  return { options: chosenList.map(textOf), rest: lines.filter((_, i) => !taken.has(i)) }
}

// Every question written in the form above, and the text without them, which
// is all the cheap model still has to read.
export function questionsIn(text: string): { asks: Written[]; rest: string } {
  const lines = text.split(/\r?\n/)
  const code = fenced(lines)
  const heads = lines.flatMap((l, i) => (!code.has(i) && MARK.test(l) ? [i] : []))
  const asks: Written[] = []
  const rest = lines.slice(0, heads[0] ?? lines.length)
  heads.forEach((at, k) => {
    const block = lines.slice(at, heads[k + 1] ?? lines.length)
    const [, opened, closed, line] = MARK.exec(block[0]!)!
    // '**needs you: …**': the mark around the whole line is no part of it.
    const head = opened !== undefined && closed === undefined && line!.endsWith(opened) ? line!.slice(0, -opened.length).trim() : line!
    const { options, rest: under } = optionsOf(block.slice(1))
    const named = HEAD.exec(head)
    let title = named === null ? head : named[2] ?? ''
    if (options.length === 0 && NOTHING.test(title)) {
      rest.push(...block)
      return
    }
    if (title === '') {
      // Nothing on the line itself: the first line under it is the question.
      const first = under.findIndex(l => l.trim() !== '')
      if (first < 0 && named === null) {
        rest.push(...block)
        return
      }
      title = first < 0 ? named![1]! : under.splice(first, 1)[0]!.trim()
    }
    const ticket = named?.[1] ?? ticketOf(head)
    const body = under.join('\n').replace(/^(?:[ \t]*\n)+/, '').trimEnd()
    asks.push({ ...(ticket !== undefined ? { ticket } : {}), title, ...(body !== '' ? { body } : {}), options })
  })
  return { asks, rest: rest.join('\n').trim() }
}

// The questions of an AskUserQuestion call, each option with its description.
export function dialogQuestions(input: unknown): Written[] {
  const { questions } = (input ?? {}) as { questions?: unknown }
  if (!Array.isArray(questions)) return []
  return questions.flatMap((q: { question?: unknown; header?: unknown; options?: unknown }) => {
    if (typeof q?.question !== 'string' || q.question.trim() === '') return []
    const ticket = ticketOf(`${typeof q.header === 'string' ? q.header : ''}\n${q.question}`)
    const options = (Array.isArray(q.options) ? q.options : []).flatMap((o: { label?: unknown; description?: unknown }) =>
      typeof o?.label !== 'string' ? [] : [typeof o.description === 'string' && o.description.trim() !== '' ? `${o.label}${ABOUT}${o.description}` : o.label])
    return [{ ...(ticket !== undefined ? { ticket } : {}), title: q.question, options }]
  })
}
const ABOUT = ' - '

// What the person answered to each question of that call, by its text. A
// dialog that closed itself while they were away answered nothing.
export function dialogAnswers(result: unknown): Map<string, string> {
  const { answers, afkTimeoutMs } = (result ?? {}) as { answers?: unknown; afkTimeoutMs?: unknown }
  if (afkTimeoutMs !== undefined || typeof answers !== 'object' || answers === null) return new Map()
  return new Map(Object.entries(answers).filter((x): x is [string, string] => typeof x[1] === 'string' && x[1].trim() !== ''))
}

// The option an answer names: its text, its label or its number; the
// person's own words where it names none.
export function chosen(options: readonly string[], said: string): string {
  const words = said.trim()
  const n = /^(\d+)[.)]?$/.exec(words)?.[1]
  // The text before the number: an option may itself be a number.
  return options.find(o => o === words)
    ?? options.find(o => o.startsWith(`${words}${ABOUT}`))
    ?? (n !== undefined ? options[Number(n) - 1] : undefined)
    ?? words
}

export const recommendedOf = (options: readonly string[]) => options.find(o => RECOMMENDED.test(o))

// An open question as the page on a phone shows it (KTASHP), and what the
// person signs with the answer: one that reads differently by now is not the
// question they answered. Without its title, which is looked up later.
export type ShownAsk = Pick<Ask, 'thread' | 'question' | 'askedAt' | 'ticket' | 'body' | 'options'>
const shownAsk = ({ thread, question, askedAt, ticket, body, options }: Ask): ShownAsk => ({ thread, question, askedAt, ticket, body, options })
export const isAsShown = (a: Ask, shown: ShownAsk) => JSON.stringify(shownAsk(a)) === JSON.stringify(shown)

// The open questions, as the cockpit hands them to that page.
export type ListedAsk = { title: string; ask: ShownAsk }
export const listedAsks = (asks: readonly Ask[]): ListedAsk[] => asks.map(a => ({ title: a.title, ask: shownAsk(a) }))

// What that page sends back; undefined where it is not that, or no answer.
export type PhoneReply = { ask: ShownAsk; answer: string }
export function phoneReplyOf(text: string): PhoneReply | undefined {
  try {
    const r = JSON.parse(text) as Partial<PhoneReply> | null
    return typeof r?.ask?.question === 'string' && typeof r.answer === 'string' && r.answer.trim() !== '' ? { ask: r.ask, answer: r.answer.trim() } : undefined
  } catch {
    return undefined
  }
}

const cut = (s: string, n: number) => (s.length <= n ? s : `${s.slice(0, n - 1)}…`)

// What the note on the ticket says of an answer; the record has it whole.
export function answerNote(a: Ask): string {
  return `answer: ${cut(oneLine(a.question), 300)} -> ${cut(oneLine(a.answer ?? ''), 500)}`
}

const TOLD = 10

// The open questions as the model is reminded of them: ticket and title, and
// where each stands whole. '' for none.
export function openLine(asks: readonly Ask[], dir: string): string {
  if (asks.length === 0) return ''
  const named = asks.slice(0, TOLD).map(a => cut(oneLine(`${a.ticket ?? ''} ${a.question}`), 80))
  return `open questions to the person (whole in ${dir}): ${named.join('; ')}${asks.length > TOLD ? `; +${asks.length - TOLD} more` : ''}`
}

// How the name of its file starts and ends; between them is the repository's.
function nameOf(a: Pick<Ask, 'thread' | 'ticket' | 'askedAt' | 'answeredAt'>): [string, string] {
  const iso = new Date(a.askedAt ?? a.answeredAt ?? 0).toISOString()
  return [`${iso.slice(0, 7)}/${iso.replace(/[-:.]/g, '')}-`, `-${a.thread || a.ticket}.json`]
}
// Whether the file, one of this project's, is the question's.
export function isKeptIn(a: Pick<Ask, 'thread' | 'ticket' | 'askedAt'>, file: string): boolean {
  const [start, end] = nameOf(a)
  return file.startsWith(start) && file.endsWith(end)
}

// The file one question is kept in, and what it holds: written when it is
// asked and again when it is settled. A file each, so that two sessions never
// write the same one; one key per line, so that grep reads a month of them.
export function recordOf(a: Ask, project: string): { path: string; text: string } {
  const [start, end] = nameOf(a)
  const repo = (project.split('/').at(-1) ?? '').replace(/[^\w.-]/g, '_')
  const recommended = recommendedOf(a.options) ?? null
  const answer = a.answer ?? null
  return {
    path: `${start}${repo}${end}`,
    text: `${JSON.stringify({
      asked: a.askedAt === undefined ? null : new Date(a.askedAt).toISOString(),
      project,
      ticket: a.ticket ?? null,
      title: a.title,
      question: a.body === undefined ? a.question : `${a.question}\n${a.body}`,
      options: a.options,
      recommended,
      answer,
      // null: no recommendation, no answer, or one in the person's own words.
      followed: recommended !== null && answer !== null && a.options.includes(answer) ? answer === recommended : null,
      answered: a.answeredAt === undefined ? null : new Date(a.answeredAt).toISOString(),
      waited_min: a.askedAt === undefined || a.answeredAt === undefined ? null : Math.round((a.answeredAt - a.askedAt) / 60_000),
      settled: a.settled ?? null,
      asked_by: a.askedBy ?? null,
      // The lane its ticket stood in when it was asked; jaira counts the question as
      // settled once the ticket left it (Current in core/question).
      lane: a.lane ?? null,
    }, null, 2)}\n`,
  }
}

// An answer the person gave on the board, in Comms (BDA5BZ), as jaira keeps it
// in ~/.jaira/questions/answers.json until a cockpit takes it (Answer in core/question).
// question and options: the record as they saw it. closed: they closed it without
// an answer in jaira web (DTC767); answer is '' then.
export type BoardAnswer = { file: string; project: string; question: string; options: string[]; answer: string; closed?: boolean; at: string }

// The answers to questions of this project; none where the text is not that.
export function boardAnswersIn(text: string, project: string): BoardAnswer[] {
  try {
    const all = JSON.parse(text) as Partial<BoardAnswer>[] | null
    return (Array.isArray(all) ? all : []).filter((a): a is BoardAnswer =>
      a?.project === project && typeof a.file === 'string' && typeof a.question === 'string' && Array.isArray(a.options) && typeof a.answer === 'string' && (a.closed === true || a.answer.trim() !== ''))
  } catch {
    return []
  }
}

// Whether the question is the one in that record, and whether it still reads as
// the person saw it: one asked again keeps its file and takes the new words.
export const isRecordedAt = (a: Ask, b: BoardAnswer) => recordOf(a, b.project).path === b.file
export function readsAs(a: Ask, b: BoardAnswer): boolean {
  const { question, options } = JSON.parse(recordOf(a, b.project).text) as Pick<BoardAnswer, 'question' | 'options'>
  return question === b.question && JSON.stringify(options) === JSON.stringify(b.options)
}

// The question of a record that is on no list any more - dropped to keep that
// short, or asked in a worker's own dialog - and still open; undefined where it
// is settled, reads differently or is no such record.
export function askOfRecord(text: string, b: BoardAnswer): Ask | undefined {
  try {
    const r = JSON.parse(text) as { asked?: string | null; ticket?: string | null; title: string; question?: unknown; answered?: unknown; settled?: unknown; asked_by?: string | null; lane?: string | null }
    if (r.answered != null || r.settled != null || r.question !== b.question) return undefined
    const [question, ...body] = b.question.split('\n')
    const a: Ask = {
      thread: Number(/-(\d+)\.json$/.exec(b.file)?.[1] ?? 0), title: r.title, question: question!, options: b.options, written: true, askedAt: r.asked == null ? 0 : Date.parse(r.asked),
      ...(r.ticket == null ? {} : { ticket: r.ticket }), ...(body.length > 0 ? { body: body.join('\n') } : {}),
      // Absent in a record from before BDA5BZ.
      ...(r.asked_by == null ? {} : { askedBy: r.asked_by }),
      ...(r.lane == null ? {} : { lane: r.lane }),
    }
    return isRecordedAt(a, b) ? a : undefined
  } catch {
    return undefined
  }
}
