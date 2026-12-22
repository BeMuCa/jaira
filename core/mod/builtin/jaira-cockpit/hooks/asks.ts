// Questions to the person, read and kept word for word (2AYQY0): the block the
// teamlead writes for one, the line that reminds the model of the open ones,
// and the record each leaves under ~/.jaira/questions. Pure; register.tsx
// keeps the list, writes the records and notes the answers.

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
const MARK = /^ {0,3}(?:#{1,6} +|[-*] +)?(?:\*\*|__)?needs you:(?:\*\*|__)?\s*(.*?)\s*$/i
const FENCE = /^\s*(```|~~~)/
const ITEM = /^ {0,2}(\d+)[.)]\s+(\S.*)$/
// A handle set apart from the title; six capital letters count here too.
const HEAD = /^([0-9A-HJKMNP-TV-Z]{6})\s*(?:[|·:–—-]\s*(.*))?$/
const NOTHING = /^(?:-|–|—|none|nothing|nichts|nein|no|нет|ничего)?[.!]?$/i

// The lines inside a code fence: a block quoted there is an example. A fence
// nothing closes is none.
function fenced(lines: readonly string[]): Set<number> {
  const inside = new Set<number>()
  let open: { at: number; mark: string } | undefined
  lines.forEach((l, i) => {
    const mark = FENCE.exec(l)?.[1]
    if (mark === undefined) return
    if (open === undefined) open = { at: i, mark }
    else if (open.mark === mark) {
      for (let j = open.at; j <= i; j++) inside.add(j)
      open = undefined
    }
  })
  return inside
}

// The last list numbered 1, 2, … in the lines, and the lines left without it.
// A line under an item belongs to it up to a blank one, or while indented.
function optionsOf(lines: readonly string[]): { options: string[]; rest: string[] } {
  const code = fenced(lines)
  let run: number[][] = []
  let last: number[][] = []
  let open = false
  lines.forEach((l, i) => {
    const n = code.has(i) ? undefined : ITEM.exec(l)?.[1]
    if (n === '1') run = []
    if (n !== undefined && Number(n) === run.length + 1) {
      run.push([i])
      open = true
      if (run.length > 1) last = run
    } else if (l.trim() === '') open = false
    else if (run.length > 0 && (open || /^\s{2,}/.test(l))) run.at(-1)!.push(i)
  })
  const taken = new Set(last.flat())
  return {
    options: last.map(item => item.map((i, k) => (k === 0 ? ITEM.exec(lines[i]!)![2]! : lines[i]!).trim()).join('\n')),
    rest: lines.filter((_, i) => !taken.has(i)),
  }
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
    const head = MARK.exec(block[0]!)![1]!.replace(/\*\*|__|`/g, '').trim()
    const read = optionsOf(block.slice(1))
    const under = read.rest
    const named = HEAD.exec(head)
    let title = named === null ? head : named[2] ?? ''
    if (NOTHING.test(title)) {
      // Nothing on the line itself: the first line under it is the question.
      const first = named === null && title !== '' && read.options.length === 0 ? -1 : under.findIndex(l => l.trim() !== '')
      if (first < 0 && named === null) {
        rest.push(...block)
        return
      }
      title = first < 0 ? named![1]! : under.splice(first, 1)[0]!.trim()
    }
    const ticket = named?.[1] ?? ticketOf(head)
    const body = under.join('\n').replace(/^(?:[ \t]*\n)+/, '').trimEnd()
    asks.push({ ...(ticket !== undefined ? { ticket } : {}), title, ...(body !== '' ? { body } : {}), options: read.options })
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
  return (n !== undefined ? options[Number(n) - 1] : undefined)
    ?? options.find(o => o === words)
    ?? options.find(o => o.startsWith(`${words}${ABOUT}`))
    ?? words
}

const flat = (s: string) => s.replace(/\s+/g, ' ').trim()
const cut = (s: string, n: number) => (s.length <= n ? s : `${s.slice(0, n - 1)}…`)

// What the note on the ticket says of an answer; the record has it whole.
export function answerNote(a: Ask): string {
  return `answer: ${cut(flat(a.question), 300)} -> ${cut(flat(a.answer ?? ''), 500)}`
}

const TOLD = 10

// The open questions as the model is reminded of them: ticket and title, and
// where each stands whole. '' for none.
export function openLine(asks: readonly Ask[], dir: string): string {
  if (asks.length === 0) return ''
  const named = asks.slice(0, TOLD).map(a => cut(flat(`${a.ticket ?? ''} ${a.question}`), 80))
  return `open questions to the person (whole in ${dir}): ${named.join('; ')}${asks.length > TOLD ? `; +${asks.length - TOLD} more` : ''}`
}

const RECOMMENDED = /\((?:recommended|empfohlen|empfehlung|рекоменд\p{L}*)\)/iu

// The file one question is kept in, and what it holds: written when it is
// asked and again when it is settled. A file each, so that two sessions never
// write the same one; one key per line, so that grep reads a month of them.
export function recordOf(a: Ask, project: string): { path: string; text: string } {
  const at = a.askedAt ?? a.answeredAt ?? 0
  const iso = new Date(at).toISOString()
  const repo = (project.split('/').at(-1) ?? '').replace(/[^\w.-]/g, '_')
  const recommended = a.options.find(o => RECOMMENDED.test(o)) ?? null
  const answer = a.answer ?? null
  return {
    path: `${iso.slice(0, 7)}/${iso.replace(/[-:.]/g, '')}-${repo}-${a.thread || a.ticket}.json`,
    text: `${JSON.stringify({
      asked: a.askedAt === undefined ? null : iso,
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
    }, null, 2)}\n`,
  }
}
