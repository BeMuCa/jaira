import { test } from 'node:test';
import assert from 'node:assert/strict';
import { arrivals, snapshot } from './arrivals.ts';

const lanes = [
  { id: 'todo', name: 'todo', kind: 'work' as const },
  { id: 'human', name: 'human', kind: 'human' as const },
  { id: 'signoff', name: 'signoff', kind: 'human' as const },
  { id: 'done', name: 'done', kind: 'terminal' as const },
];
const t = (id: string, question = '') => ({ id, handle: id.toUpperCase(), title: `title ${id}`, status: '', question });
const board = (tickets: Record<string, ReturnType<typeof t>[]>) => ({
  board: '', boards: [], lanes, tickets, tags: {}, milestones: [], sessions: [], unsent: [], warnings: [],
});

test('the first look at a board notifies nothing, whatever waits there', () => {
  assert.deepEqual(arrivals(null, board({ human: [t('a')], signoff: [t('b', 'why?')] })), []);
});

test('a ticket entering a human or signoff lane is one arrival, naming handle and title', () => {
  const before = snapshot(board({ todo: [t('a'), t('b')] }));
  const got = arrivals(before, board({ todo: [], human: [t('a')], signoff: [t('b')] }));
  assert.deepEqual(got.map((x) => [x.handle, x.title, x.lane]), [['A', 'title a', 'human'], ['B', 'title b', 'signoff']]);
});

test('a new question on a ticket that stays put is an arrival; the same question again is not', () => {
  const before = snapshot(board({ todo: [t('a')] }));
  assert.equal(arrivals(before, board({ todo: [t('a', 'which?')] })).length, 1);
  const again = snapshot(board({ todo: [t('a', 'which?')] }));
  assert.equal(arrivals(again, board({ todo: [t('a', 'which?')] })).length, 0);
  assert.equal(arrivals(again, board({ todo: [t('a', 'another?')] })).length, 1);
});

test('entering a human lane with a question is one notification, not two', () => {
  const before = snapshot(board({ todo: [t('a')] }));
  assert.equal(arrivals(before, board({ human: [t('a', 'ok?')] })).length, 1);
});

test('a ticket already waiting, a move between work lanes and a finished ticket stay quiet', () => {
  const before = snapshot(board({ human: [t('a')], todo: [t('b')] }));
  assert.deepEqual(arrivals(before, board({ human: [t('a')], done: [t('b')] })), []);
});

test('a ticket created straight into a human lane arrives', () => {
  const before = snapshot(board({}));
  assert.equal(arrivals(before, board({ human: [t('new')] })).length, 1);
});

test('a filter hiding or showing cards raises nothing', () => {
  const card = (hidden: boolean) => board({ human: [{ ...t('a', 'why?'), card: { hidden } }] as never });
  assert.deepEqual(arrivals(snapshot(card(false)), card(true)), []);
  assert.deepEqual(arrivals(snapshot(card(true)), card(false)), []);
});
