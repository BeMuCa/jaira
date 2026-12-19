import { test } from 'node:test';
import assert from 'node:assert/strict';
import { columns, nextBoard } from './columns.ts';
import type { BoardLane, BoardTicket } from './types.ts';

const lane = (id: string, kind: BoardLane['kind'] = 'work', extra: Partial<BoardLane> = {}): BoardLane => ({ id, name: id, kind, ...extra });
const tk = (id: string): BoardTicket => ({ id, handle: id.slice(-6), title: id, status: '' });

test('an empty board has no columns, an empty lane is a thin column of its own', () => {
  assert.deepEqual(columns({ lanes: [], tickets: {}, logbook: [] }), []);
  const [c] = columns({ lanes: [lane('todo')], tickets: { todo: [] }, logbook: [] });
  assert.equal(c.thin, true);
  assert.equal(c.count, 0);
  assert.equal(columns({ lanes: [lane('todo')], tickets: {}, logbook: [] }, true)[0].thin, false);
});

test('the logbook sits under the terminal lane and is not counted', () => {
  const cols = columns({
    lanes: [lane('todo'), lane('done', 'terminal')],
    tickets: { todo: [tk('A')], done: [tk('B')] },
    logbook: [tk('C'), tk('B')],
  });
  assert.deepEqual(cols[1].cards.map((c) => c.key), ['B', 'log:C', 'log:B']);
  assert.equal(cols[1].count, 1);
  assert.equal(cols[0].cards.length, 1);
});

test('a terminal lane holding only logbook cards is not thin', () => {
  const [c] = columns({ lanes: [lane('done', 'terminal')], tickets: { done: [] }, logbook: [tk('C')] });
  assert.equal(c.thin, false);
  assert.equal(c.count, 0);
});

test('no terminal lane, no logbook cards', () => {
  const [c] = columns({ lanes: [lane('todo')], tickets: { todo: [] }, logbook: [tk('C')] });
  assert.equal(c.cards.length, 0);
});

test('an unknown lane is titled with a question mark; a lane the list lacks is added, never dropped', () => {
  const cols = columns({
    lanes: [lane('todo'), lane('old', 'work', { unknown: true })],
    tickets: { todo: [], old: [tk('A')], ghost: [tk('G')], none: [] },
    logbook: [],
  });
  assert.deepEqual(cols.map((c) => c.title), ['todo', '? old', '? ghost']);
  assert.equal(cols[2].cards[0].ticket.id, 'G');
});

test('500 tickets in one lane build quickly', () => {
  const many = Array.from({ length: 500 }, (_, i) => tk(`T${i}`));
  const t0 = performance.now();
  const [c] = columns({ lanes: [lane('todo')], tickets: { todo: many }, logbook: [] });
  assert.equal(c.cards.length, 500);
  assert.ok(performance.now() - t0 < 100);
});

test('b goes to the next board, wraps, and the default is spelled empty', () => {
  const boards = ['default', 'infra', 'docs'];
  assert.equal(nextBoard(boards, ''), 'infra');
  assert.equal(nextBoard(boards, 'infra'), 'docs');
  assert.equal(nextBoard(boards, 'docs'), '');
  assert.equal(nextBoard(['default'], ''), '');
  assert.equal(nextBoard([], 'x'), 'x');
});
