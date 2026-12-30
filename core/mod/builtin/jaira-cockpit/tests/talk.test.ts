import { describe, expect, test } from 'claude-code/testing'
import { bandRows, handlesIn, isDocument, missingOf, talkedOf } from '../hooks/talk.ts'

const LANES = JSON.stringify({ lanes: [{ id: 'backlog' }, { id: 'todo' }, { id: 'in-progress', agentic: true }, { id: 'signoff', human_exit: true }, { id: 'done', terminal: true }] })

describe('handlesIn', () => {
  for (const [name, text, ids] of [
    ['in their order, once each', 'setz MG677R auf done, K7P2QX nicht, MG677R', ['MG677R', 'K7P2QX']],
    ['typed small', 'was ist mit mg677r?', ['MG677R']],
    ['with punctuation around them, in a branch, a file or a commit', '(MG677R), feat/k7p2qx notes/T8QS1Y.md fix(A3K9QP): x', ['MG677R', 'K7P2QX', 'T8QS1Y', 'A3K9QP']],
    ['not out of a longer word', 'xMG677R MG677R1 éMG677R MG677Rß 2026123', []],
    ['nothing in an empty text', '', []],
    ['not out of a code block', 'look\n```\nMG677R\n```\nat K7P2QX', ['K7P2QX']],
    ['nor out of one that is never closed', 'K7P2QX\n~~~sh\nMG677R\nT8QS1Y', ['K7P2QX']],
    ['nor out of one in a list, and what follows it counts', '- ```\n  MG677R\n  ```\nfix K7P2QX', ['K7P2QX']],
    ['nor out of one deeper in', '1. a\n    - b\n        ```sh\n        MG677R\n        ```\nK7P2QX', ['K7P2QX']],
    ['but code inside a sentence opens none', '```npm test``` fails on MG677R\nfix K7P2QX', ['MG677R', 'K7P2QX']],
    ['a longer fence is closed by one as long', '````\n```\nMG677R\n```\n````\nK7P2QX', ['K7P2QX']],
    ['nor out of a quote', '> MG677R is done\nand K7P2QX', ['K7P2QX']],
    ['nor out of an agent\'s report', '<task-notification id="1">\nMG677R\n<result>T8QS1Y</result>\n</task-notification>\nK7P2QX', ['K7P2QX']],
  ] as [string, string, string[]][]) test(name, () => expect(handlesIn(text)).toEqual(ids))

  test('a pasted document is left out, whatever its line ends, and what stands around it stays', () => {
    const doc = 'Report\r\nMG677R is red\r\nK7P2QX too'
    expect(isDocument(doc)).toBe(true)
    expect(handlesIn(`T8QS1Y:\n${doc.replaceAll('\r\n', '\n')}\nand A3K9QP`, [doc])).toEqual(['T8QS1Y', 'A3K9QP'])
    expect(handlesIn('see this:\nRow  one\n  MG677R x', ['Row\tone  \n\tMG677R x\n\n'])).toEqual([])
    expect(handlesIn('MG677R a\nMG677R a\nb', ['MG677R a', 'MG677R a\nb'])).toEqual([])
  })
  test('an id pasted alone is the person\'s own word', () => {
    expect(isDocument('MG677R')).toBe(false)
    expect(isDocument('MG677R\n')).toBe(false)
    expect(isDocument('x'.repeat(201))).toBe(true)
  })
  test('a long text of odd marks takes no time', () => {
    const at = Date.now()
    handlesIn('<a '.repeat(3000) + '```'.repeat(3000) + '<b>'.repeat(3000))
    expect(Date.now() - at).toBeLessThan(2000)
  })
})

test('only what is on a board, in the order asked, with a step only where nobody works it', () => {
  const x = (handle: string, status: string, next_lane = '') => ({ handle, title: `t ${handle}`, goal: ' g ', status, next_lane })
  const boards = [
    { lanes: LANES, list: JSON.stringify({ tickets: [x('AAAAA1', 'backlog', 'todo'), x('AAAAA2', 'in-progress', 'signoff'), x('AAAAA3', 'signoff', 'done'), x('AAAAA4', 'done'), x('AAAAA5', 'gone', 'todo'), x('AAAAA6', 'todo', 'elsewhere')] }) },
    { name: 'video', lanes: LANES, list: JSON.stringify({ tickets: [x('BBBBB1', 'todo', 'in-progress')] }) },
    { name: 'broken', lanes: '', list: 'cut' },
  ]
  const ids = ['BBBBB1', 'NOTHER', 'AAAAA3', 'AAAAA1', 'AAAAA2', 'AAAAA4', 'AAAAA5', 'AAAAA6']
  expect(talkedOf(boards, ids).map(t => [t.id, t.board, t.lane, t.step?.to])).toEqual([
    ['BBBBB1', 'video', 'todo', 'in-progress'], ['AAAAA3', undefined, 'signoff', undefined], ['AAAAA1', undefined, 'backlog', 'todo'], ['AAAAA2', undefined, 'in-progress', undefined],
    ['AAAAA4', undefined, 'done', undefined], ['AAAAA5', undefined, 'gone', undefined], ['AAAAA6', undefined, 'todo', undefined],
  ])
  expect(talkedOf([], ids)).toEqual([])
})

test('the band is as tall as before: three rows for both, each ticket once', () => {
  const talk = (n: number) => Array.from({ length: n }, (_, i) => ({ id: `T${i}`, title: '', goal: '', lane: '' }))
  const w = ['W1', 'T0', 'W2', 'W3'].map(id => ({ id }))
  const at = (n: number, o = { talk: false, waiting: false }) => { const b = bandRows(talk(n), w, 3, o); return [b.talked.map(x => x.id).join(), b.waiting.map(x => x.id).join(), b.moreTalked, b.moreWaiting] }
  expect(at(0)).toEqual(['', 'W1,T0,W2', 0, 1])
  expect(at(1)).toEqual(['T0', 'W1,W2', 0, 1])
  expect(at(12)).toEqual(['T0,T1,T2', '', 9, 3])
  expect(at(12, { talk: true, waiting: true })).toEqual([talk(12).map(x => x.id).join(), 'W1,W2,W3', 0, 0])
})

test('a refusal is said in one line', () => {
  expect(missingOf('lane "todo" requires a goal')).toBe('lane "todo" requires a goal')
  expect(missingOf('criterion 1 is still open. Satisfy it, then try again\n\nb\nc')).toBe('criterion 1 is still open (+2)')
  expect(missingOf('x'.repeat(200)).length).toBe(90)
})
