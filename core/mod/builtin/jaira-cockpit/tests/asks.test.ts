import { describe, expect, test } from 'claude-code/testing'
import { isKeptIn, answerNote, chosen, dialogAnswers, dialogQuestions, openLine, questionsIn, recordOf } from '../hooks/asks.ts'
import { answeredBy, askKey, asksOf, file, filed, moved, parseFiling, seenBy, settled, titled, untitled, type Ask, type Thread } from '../hooks/threads.ts'

const BLOCK = [
  'needs you: 2AYQY0 | Where do open questions live?',
  'Today a new session starts with none.',
  '',
  '  - indented line, kept as it is',
  '1. Per board (Recommended) - a new session sees them',
  '2. Per session',
  '   as today',
].join('\n')
const ASK = {
  ticket: '2AYQY0',
  title: 'Where do open questions live?',
  body: 'Today a new session starts with none.\n\n  - indented line, kept as it is',
  options: ['Per board (Recommended) - a new session sees them', 'Per session\nas today'],
}

describe('a question written in the fixed form (2AYQY0)', () => {
  const one = (text: string) => questionsIn(text).asks
  for (const [name, text, want] of [
    ['whole: title, ticket, description, options', BLOCK, [ASK]],
    ['CRLF', BLOCK.replaceAll('\n', '\r\n'), [ASK]],
    ['bold, as a heading, in a list', `**needs you:** MG677R | a?\n## needs you: MG677R | b?\n- needs you: MG677R | c?`, ['a?', 'b?', 'c?'].map(title => ({ ticket: 'MG677R', title, options: [] }))],
    ['no options: the description stays', 'needs you: MG677R | How big?\nThe logo is 40px.', [{ ticket: 'MG677R', title: 'How big?', body: 'The logo is 40px.', options: [] }]],
    ['no ticket', 'needs you: Popup or page?', [{ title: 'Popup or page?', options: [] }]],
    ['a ticket named in the title', 'needs you: accept MG677R in signoff', [{ ticket: 'MG677R', title: 'accept MG677R in signoff', options: [] }]],
    ['a handle of six letters', 'needs you: MMKENA: merge?', [{ ticket: 'MMKENA', title: 'merge?', options: [] }]],
    ['the title on the next line', 'needs you:\n\nPopup or page?\n1. Popup (Recommended)\n2. Page', [{ title: 'Popup or page?', options: ['Popup (Recommended)', 'Page'] }]],
    ['a ticket alone, the title under it', 'needs you: MG677R\nMerge now?', [{ ticket: 'MG677R', title: 'Merge now?', options: [] }]],
    ['a list before the options is description', 'needs you: MG677R | a?\n1. first\n2. then\n\nSo:\n1. yes\n2. no (Recommended)', [{ ticket: 'MG677R', title: 'a?', body: '1. first\n2. then\n\nSo:', options: ['yes', 'no (Recommended)'] }]],
    ['a list after the options is description', 'needs you: MG677R | a?\n1. Yes (empfohlen)\n2. No\n\nAfter that:\n1. tag\n2. announce', [{ ticket: 'MG677R', title: 'a?', body: 'After that:\n1. tag\n2. announce', options: ['Yes (empfohlen)', 'No'] }]],
    ['a list that recommends nothing is description', 'needs you: MG677R | Run it?\nIt does:\n1. build\n2. push', [{ ticket: 'MG677R', title: 'Run it?', body: 'It does:\n1. build\n2. push', options: [] }]],
    ['names keep their marks', '**needs you:** Rename __init__.py to `a__b`, or **both**?', [{ title: 'Rename __init__.py to `a__b`, or **both**?', options: [] }]],
    ['a mark around the whole line, or the handle', '**needs you: a?**\nneeds you: **MG677R** | b?\nneeds you: `MG677R`: c?', [{ title: 'a?', options: [] }, { ticket: 'MG677R', title: 'b?', options: [] }, { ticket: 'MG677R', title: 'c?', options: [] }]],
    ['numbers that start at 0 or 2', 'needs you: a?\n0. x\n2. y (Recommended)', [{ title: 'a?', body: '0. x\n2. y (Recommended)', options: [] }]],
    ['a longer fence around a shorter one', '````\n```\nneeds you: MG677R | quoted\n```\n````', []],
    ['nothing, with a remark', 'needs you: none (all merged)', []],
    ['nothing on a ticket', 'needs you: MG677R | none', []],
    ['a request that opens with no', 'needs you: MG677R | No, the key is missing - please add it', [{ ticket: 'MG677R', title: 'No, the key is missing - please add it', options: [] }]],
    ['more than the word is a question', 'needs you: none yet', [{ title: 'none yet', options: [] }]],
    ['inline code in three backticks opens no fence', '```npm test``` fails.\nneeds you: MG677R | merge?\n```\nlog\n```', [{ ticket: 'MG677R', title: 'merge?', body: '```\nlog\n```', options: [] }]],
    ['a dash, and text under it', 'needs you: MG677R | -\nThe worker goes on.', []],
    ['a question that opens with no', 'needs you: No tests for the parser: merge anyway?', [{ title: 'No tests for the parser: merge anyway?', options: [] }]],
    ['a lone 1. is no choice', 'needs you: MG677R | a?\n1. only', [{ ticket: 'MG677R', title: 'a?', body: '1. only', options: [] }]],
    ['what follows the options is kept', 'needs you: MG677R | a?\n1. yes (Recommended)\n2. no\n\nBoth cost a day.', [{ ticket: 'MG677R', title: 'a?', body: 'Both cost a day.', options: ['yes (Recommended)', 'no'] }]],
    ['more than nine options', `needs you: MG677R | a?\n${Array.from({ length: 12 }, (_, i) => `${i + 1}) (recommended) o${i}`).join('\n')}`, [{ ticket: 'MG677R', title: 'a?', options: Array.from({ length: 12 }, (_, i) => `(recommended) o${i}`) }]],
    ['numbers in a code block are no options', 'needs you: MG677R | a?\n```\n1. x (Recommended)\n2. y\n```', [{ ticket: 'MG677R', title: 'a?', body: '```\n1. x (Recommended)\n2. y\n```', options: [] }]],
    ['quoted in a code block', '```\nneeds you: MG677R | a?\n```', []],
    ['nothing', 'needs you: nothing', []],
    ['empty', 'needs you:', []],
    ['inside a sentence', 'A report says "needs you: x" when it waits.', []],
    ['no text', '', []],
  ] as const) test(name, () => expect(one(text)).toEqual(want as never))

  test('a fence nothing closes hides nothing', () => {
    expect(one(`\`\`\`\ncode\n${BLOCK}`)).toEqual([ASK])
  })
  test('several in one answer are taken one by one; the rest is what the model still reads', () => {
    const { asks, rest } = questionsIn(`W4KK5T is done.\n\n${BLOCK}\n\nneeds you: MG677R | Merge?\n1. yes (Recommended)\n2. no`)
    expect(asks).toEqual([ASK, { ticket: 'MG677R', title: 'Merge?', options: ['yes (Recommended)', 'no'] }])
    expect(rest).toBe('W4KK5T is done.')
  })
  test('no line is lost: every word of a block is in its question', () => {
    const [a] = one(`${BLOCK}\ntrailing\n\n3. three\n\n5. five`)
    const all = [a!.title, a!.body, ...a!.options].join('\n')
    for (const word of ['Today', 'indented', 'Per board', 'as today', 'trailing', 'three', 'five']) expect(all).toContain(word)
  })
})

describe('AskUserQuestion as questions', () => {
  test('the label and its description are one option; the ticket is read off the text', () => {
    const input = { questions: [{ question: 'Merge MG677R?', header: 'Merge', options: [{ label: 'Yes', description: 'today' }, { label: 'No', description: '' }], multiSelect: false }] }
    expect(dialogQuestions(input)).toEqual([{ ticket: 'MG677R', title: 'Merge MG677R?', options: ['Yes - today', 'No'] }])
  })
  for (const bad of [undefined, {}, { questions: 'x' }, { questions: [null, { question: 3 }, { question: ' ' }] }]) {
    test(`nothing in ${JSON.stringify(bad)}`, () => expect(dialogQuestions(bad)).toEqual([]))
  }
  test('a dialog that closed itself, or was refused, answered nothing', () => {
    expect([...dialogAnswers({ answers: { 'a?': 'Yes', 'b?': '' } })]).toEqual([['a?', 'Yes']])
    expect(dialogAnswers({ answers: { 'a?': 'Yes' }, afkTimeoutMs: 1 }).size).toBe(0)
    expect(dialogAnswers(undefined).size).toBe(0)
  })
})

describe('the answer, the reminder and the record', () => {
  const a: Ask = { thread: 3, ticket: 'MG677R', title: 'Cache', question: 'Merge?', body: 'CI is green.', options: ['Yes (Recommended) - today', 'No'], written: true, askedAt: Date.UTC(2026, 11, 22, 10, 0, 0) }
  for (const [said, want] of [['1', a.options[0]!], ['2.', 'No'], ['No', 'No'], ['Yes (Recommended)', a.options[0]!], ['3', '3'], ['later', 'later']] as const) {
    test(`'${said}' is '${want}'`, () => expect(chosen(a.options, said)).toBe(want))
  }
  test('the note is one line, a long answer cut', () => {
    expect(answerNote({ ...a, answer: 'No,\nlater' })).toBe('answer: Merge? -> No, later')
    expect(answerNote({ ...a, answer: 'x'.repeat(5000) }).length).toBeLessThan(530)
  })
  test('an option that is a number is itself, not the one it counts to', () => {
    expect(chosen(['2', '3', '5'], '3')).toBe('3')
    expect(chosen(['2 - a', '3 - b', '5 - c'], '3')).toBe('3 - b')
    expect(chosen(['two', 'three'], '2')).toBe('three')
  })
  test('the reminder is ticket and title, never the description, and counts what it leaves out', () => {
    expect(openLine([], '/q')).toBe('')
    expect(openLine([a], '/q')).toBe('open questions to the person (whole in /q): MG677R Merge?')
    const many = openLine(Array.from({ length: 13 }, () => ({ ...a, question: 'x'.repeat(500) })), '/q')
    expect(many).toContain('+3 more')
    expect(many.length).toBeLessThan(1000)
  })
  test('the record holds the question whole, the choice against the recommendation, and the wait', () => {
    const open = recordOf(a, '/home/a/my repo')
    expect(open.path).toBe('2026-12/20261222T100000000Z-my_repo-3.json')
    expect(JSON.parse(open.text)).toEqual({
      asked: '2026-12-22T10:00:00.000Z', project: '/home/a/my repo', ticket: 'MG677R', title: 'Cache', question: 'Merge?\nCI is green.', options: a.options,
      recommended: a.options[0], answer: null, followed: null, answered: null, waited_min: null, settled: null, asked_by: null, lane: null,
    })
    expect(isKeptIn(a, open.path)).toBe(true)
    for (const other of [{ ...a, thread: 13 }, { ...a, thread: 1 }, { ...a, askedAt: a.askedAt! + 1 }]) expect(isKeptIn(other, open.path)).toBe(false)
    expect(JSON.parse(recordOf({ ...a, lane: 'signoff' }, '/r').text).lane).toBe('signoff')
    const over = recordOf({ ...a, answer: 'No', answeredAt: a.askedAt! + 90 * 60_000, settled: 'answered' }, '/home/a/my repo')
    expect(over.path).toBe(open.path)
    expect(JSON.parse(over.text)).toMatchObject({ answer: 'No', followed: false, waited_min: 90, settled: 'answered' })
    // The person's own words are neither for nor against it.
    expect(JSON.parse(recordOf({ ...a, answer: 'after lunch' }, '/r').text).followed).toBe(null)
  })
})

describe('written questions among the threads', () => {
  const NOW = 1_000_000
  const ts = filed([], [ASK, { ticket: 'MG677R', title: 'Merge?', options: ['yes', 'no'] }], 1, NOW, 'me')
  test('each has a thread of its own, word for word', () => {
    expect(asksOf(ts).map(x => [x.thread, x.ticket, x.question, x.body, x.options])).toEqual([
      [2, 'MG677R', 'Merge?', undefined, ['yes', 'no']], [1, '2AYQY0', ASK.title, ASK.body, ASK.options],
    ])
  })
  test('asked again it takes the new wording, is asked now, and waits in the lane its ticket has now', () => {
    const before = titled(ts, ASK.ticket!, 'cache key', 'human', true)
    expect(before[0]).toMatchObject({ aboutLane: 'human' })
    const again = filed(before, [{ ...ASK, body: 'new' }], 2, NOW + 5, 'me')
    expect(again).toHaveLength(2)
    expect(again[0]).toMatchObject({ id: 1, body: 'new', askedAt: NOW + 5 })
    expect(again[0]!.aboutLane).toBeUndefined()
    expect(untitled(again)).toContain(ASK.ticket)
    // The record of the first asking is closed, or it would stay open for good.
    const over = settled(before, again, NOW + 5)
    expect(over).toMatchObject([{ thread: 1, askedAt: NOW, answeredAt: NOW + 5, settled: 'replaced' }])
    expect(recordOf(over[0]!, '/p').path).not.toBe(recordOf(asksOf(again).find(a => a.thread === 1)!, '/p').path)
    const { body: _, ...bare } = ASK
    expect(filed(ts, [bare], 2, NOW + 5, 'me')[0]!.body).toBeUndefined()
  })
  test('the cheap model\'s question never takes its place', () => {
    const f = parseFiling('{"thread": 1, "title": "Other", "line": "l", "question": "another?", "answered": []}')!
    expect(asksOf(file(ts, f, 2, NOW, 'me')).map(x => x.question)).toEqual(['another?', 'Merge?', ASK.title])
  })
  test('a worker moving on settles it only out of a person\'s lane', () => {
    const lanes = new Map([['MG677R', 'done']])
    const at = (persons: boolean) => asksOf(moved(titled(ts, 'MG677R', 'Cache', 'critique', persons), lanes, 2)).length
    expect([at(false), at(true)]).toEqual([2, 1])
  })
  test('the classifier\'s answers carry the person\'s words, and plain numbers are read as before', () => {
    expect(parseFiling('{"answered": [{"thread": 2, "answer": "yes"}, 3, {"thread": "x"}, null]}')).toMatchObject({ answered: [2, 3], words: { 2: 'yes' } })
  })
  test('the prompt\'s opening words name the question; the answer is what follows', () => {
    const asks = asksOf(ts)
    expect(answeredBy(asks, 'MG677R Merge?: 2')).toMatchObject({ ask: { thread: 2 }, words: '2' })
    expect(answeredBy(asks, 'MG677R Merge?: ')).toBeUndefined()
    expect(answeredBy(asks, 'and MG677R?')).toBeUndefined()
    const [done] = settled(ts, ts.map(x => (x.id === 2 ? { ...x, question: undefined } : x)) as Thread[], NOW + 9, undefined, new Map([[askKey(asksOf(ts)[0]!), '2']]))
    expect(done).toMatchObject({ thread: 2, answer: 'no', settled: 'answered', answeredAt: NOW + 9 })
  })
  test('another session sees the questions, not the subjects talked about', () => {
    const all = [...ts, { id: 3, title: 'Logo', lines: [], lastTurn: 1, session: 'me' }]
    expect(seenBy(all, 'other').map(x => x.id)).toEqual([1, 2])
    expect(seenBy(all, 'me').map(x => x.id)).toEqual([1, 2, 3])
  })
})
