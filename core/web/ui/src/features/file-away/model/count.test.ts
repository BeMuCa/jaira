import { test } from 'node:test';
import assert from 'node:assert/strict';
import { counted } from './count.ts';
import type { BoardData, BoardTicket } from '../../../entities/board/model/types.ts';

const tk = (id: string, over: Partial<BoardTicket> = {}): BoardTicket => ({ id, handle: id, title: id, status: 'done', ...over });
const card = (hidden: boolean) => ({ hidden }) as BoardTicket['card'];
const data = {
  lanes: [{ id: 'todo', name: 'Todo', kind: 'work' }, { id: 'done', name: 'Done', kind: 'terminal' }],
  tickets: { todo: [tk('t')], done: [tk('a', { card: card(true) }), tk('b', { 'on-ref-only': true }), tk('c', { question: '?' }), tk('d')] },
  logbook: [tk('old')],
} as unknown as BoardData;

test('File away counts the whole last lane, but not tickets on their ref only', () => {
  assert.deepEqual(counted(data, false), { lane: 'done', name: 'Done', ids: ['a', 'c', 'd'], hidden: 1 });
  // a, c and d are all finished: a question left on one waits for nobody.
  assert.equal(counted(data, true).hidden, 3);
});

test('a board with no terminal lane has nothing to file', () => {
  assert.deepEqual(counted({ lanes: [], tickets: {} } as unknown as BoardData, false).ids, []);
});
