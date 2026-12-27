import { test } from 'node:test';
import assert from 'node:assert/strict';
import { columns, needsMe, nextBoard, ticketState } from './columns.ts';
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

test('the filter and needs-me hide cards only; a question shows anywhere', () => {
  const t = (id: string, over: object = {}) => ({ id, handle: id, title: id, status: 'x', ...over });
  const hidden = { card: { hidden: true } };
  const d = {
    lanes: [{ id: 'todo', name: 'todo', kind: 'work' }, { id: 'human', name: 'human', kind: 'human' }],
    tickets: { todo: [t('a'), t('b', hidden), t('c', { question: 'why?' })], human: [t('d'), t('e', hidden)] },
    logbook: [],
  } as never;
  const ids = (show: object) => columns(d, false, show).map((c) => c.cards.map((x) => x.ticket.id));
  assert.deepEqual(ids({}), [['a', 'c'], ['d']]);
  assert.deepEqual(ids({ needsMe: true }), [['c'], ['d']]);
  assert.deepEqual(ids({ needsMe: true, open: 'a' }), [['a', 'c'], ['d']]);
  assert.equal(columns(d)[0].count, 2);
});

test('200 and more cards: every one is placed, filtered and counted', () => {
  const todo = Array.from({ length: 450 }, (_, i) => ({ id: `${i}`, handle: `${i}`, title: `t${i}`, status: 'todo', card: { hidden: i % 3 === 0 } }));
  const d = { lanes: [{ id: 'todo', name: 'todo', kind: 'work' }], tickets: { todo }, logbook: [] } as never;
  assert.equal(columns(d)[0].count, 300);
});

test('needs-me counts what the h key would show', () => {
  const lanes = [lane('todo'), lane('signoff', 'human'), lane('done', 'terminal')];
  const asks: BoardTicket = { ...tk('Q'), question: 'which?' };
  const hidden: BoardTicket = { ...tk('H'), card: { hidden: true } as BoardTicket['card'] };
  const cases: [string, Parameters<typeof needsMe>[0], number][] = [
    ['empty board', { lanes: [], tickets: {} }, 0],
    ['a lane without its list', { lanes, tickets: {} }, 0],
    ["a person's lane", { lanes, tickets: { signoff: [tk('A'), tk('B')] } }, 2],
    ['a question in a work lane, once in a person lane', { lanes, tickets: { todo: [asks, tk('A')], signoff: [asks] } }, 2],
    ['the text filter does not change it', { lanes, tickets: { signoff: [hidden] } }, 1],
    ['a question left in the terminal lane', { lanes, tickets: { done: [asks] } }, 0],
    ['a blank question', { lanes, tickets: { todo: [{ ...tk('B'), question: ' ' }] } }, 0],
    ['a parked question', { lanes: [lane('blocked', 'parking')], tickets: { blocked: [asks] } }, 1],
  ];
  for (const [name, data, n] of cases) assert.equal(needsMe(data), n, name);
  const filed = { lanes, tickets: {}, logbook: [asks] };
  assert.equal(needsMe(filed), 0, 'filed tickets are history');
  assert.equal(needsMe(null), 0, 'still loading');
});

test('one state by one rule: a person, then finished, then an agent, then stopped', () => {
  const card = {
    blocked: false, unworked: false, band: '' as const, assignee_me: true, updated_by_me: true,
    plan_done: 0, plan_total: 0, dod_done: 0, dod_total: 0,
  };
  const base: BoardTicket = { ...tk('01ABCDEF'), status: 'todo', card };
  const work = lane('todo');
  const person = lane('human', 'human', { requires_question: true });
  const signoff = lane('signoff', 'human', { requires_human_exit: true });
  const done = lane('done', 'terminal');
  const parked = lane('blocked', 'parking');
  const blocked = { ...card, blocked: true };
  const busy = { ...card, band: 'agent' as const };
  // [name, ticket, lane, a session names it, state]
  const rows: [string, BoardTicket, BoardLane, boolean, string][] = [
    ['nothing', base, work, false, ''],
    ['person lane', base, person, false, 'wait'],
    ['signoff with a session', { ...base, card: busy }, signoff, true, 'wait'],
    // The move out of a question lane empties the field, so a text in it is open.
    ['question on a worked card', { ...base, question: '?', card: busy }, work, true, 'wait'],
    ['question on an idle card', { ...base, question: '?' }, work, false, 'wait'],
    ['question on a parked card', { ...base, question: '?' }, parked, false, 'wait'],
    ['a blank question', { ...base, question: '  \n ' }, work, false, ''],
    ['question left on a finished ticket', { ...base, question: '?' }, done, true, 'done'],
    ['question left on a filed ticket', { ...base, question: '?', filed: '2026-01-02' }, done, false, 'done'],
    ['person lane with a question', { ...base, question: '?' }, person, false, 'wait'],
    ['done with a session', { ...base, card: busy }, done, true, 'done'],
    ['filed with a session', { ...base, filed: '2026-01-02' }, done, true, 'done'],
    ['session', base, work, true, 'work'],
    ['claim', { ...base, card: busy }, work, false, 'work'],
    ['fresh review', { ...base, card: { ...card, band: 'review' } }, work, false, 'work'],
    ['an agent beats blocked', { ...base, card: blocked }, work, true, 'work'],
    ['blocked', { ...base, card: blocked }, work, false, 'stop'],
    ['parked, a session still names it', base, parked, true, 'stop'],
  ];
  for (const [name, t, l, session, want] of rows) assert.equal(ticketState(t, l, session), want, name);
});

test('the ticket just created is shown whatever the filter and needs-me say', () => {
  const hidden = { id: 'new', card: { hidden: true } } as never;
  const d = { lanes: [lane('backlog')], tickets: { backlog: [hidden] }, logbook: [] };
  assert.equal(columns(d, false, { needsMe: true })[0].cards.length, 0);
  assert.equal(columns(d, false, { needsMe: true, made: 'new' })[0].cards.length, 1);
});
