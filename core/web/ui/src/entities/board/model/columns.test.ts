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

test('an unknown lane is titled with a question mark', () => {
  const cols = columns({
    lanes: [lane('todo'), lane('old', 'work', { unknown: true })],
    tickets: { todo: [], old: [tk('A')] },
    logbook: [],
  });
  assert.deepEqual(cols.map((c) => c.title), ['todo', '? old']);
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

test('the filter and needs-me hide cards only; a question shows anywhere and the draft always', () => {
  const t = (id: string, over: object = {}) => ({ id, handle: id, title: id, status: 'x', ...over });
  const hidden = { card: { hidden: true } };
  const d = {
    lanes: [{ id: 'todo', name: 'todo', kind: 'work' }, { id: 'human', name: 'human', kind: 'human' }],
    tickets: { todo: [t('a'), t('b', hidden), t('c', { question: 'why?' }), t('new', hidden)], human: [t('d'), t('e', hidden)] },
    logbook: [],
  } as never;
  const ids = (show: object) => columns(d, false, show).map((c) => c.cards.map((x) => x.ticket.id));
  assert.deepEqual(ids({}), [['a', 'c'], ['d']]);
  assert.deepEqual(ids({ needsMe: true }), [['c'], ['d']]);
  assert.deepEqual(ids({ needsMe: true, draft: 'new' }), [['c', 'new'], ['d']]);
  assert.deepEqual(ids({ needsMe: true, draft: 'new', open: 'a' }), [['a', 'c', 'new'], ['d']]);
  assert.equal(columns(d)[0].count, 2);
});

test('200 and more cards: every one is placed, filtered and counted', () => {
  const todo = Array.from({ length: 450 }, (_, i) => ({ id: `${i}`, handle: `${i}`, title: `t${i}`, status: 'todo', card: { hidden: i % 3 === 0 } }));
  const d = { lanes: [{ id: 'todo', name: 'todo', kind: 'work' }], tickets: { todo }, logbook: [] } as never;
  assert.equal(columns(d)[0].count, 300);
});
