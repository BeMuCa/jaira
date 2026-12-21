import { test } from 'node:test';
import assert from 'node:assert/strict';
import { cardFlags, cut, filedDay, goalLine, milestoneColours, tagColours } from './card.ts';
import type { BoardLane, BoardTicket, CardInfo } from '@/entities/board';

const card: CardInfo = {
  blocked: false, unworked: false, band: '', assignee_me: true, updated_by_me: true,
  plan_done: 0, plan_total: 0, dod_done: 0, dod_total: 0,
};
const base: BoardTicket = { id: '01ABCDEF', handle: 'ABCDEF', title: 't', status: 'todo', ready: true, card };
const lane = (extra: Partial<BoardLane> = {}): BoardLane => ({ id: 'todo', name: 'Todo', kind: 'work', ...extra });
const texts = (t: BoardTicket, l?: BoardLane, unsent: string[] = []) => cardFlags(t, l, new Set(unsent)).map((f) => f.text);

test('a plain ticket has no flags', () => {
  assert.deepEqual(texts(base, lane()), []);
  assert.deepEqual(texts({ ...base, card: undefined }, undefined), []);
});

test('every flag, in the terminal board order and wording', () => {
  const t: BoardTicket = {
    ...base, ready: false, 'behind-ref': true, 'on-ref-only': true, updated_by: 'Grace Hopper-Murray', executed_by: 'claude-opus-4',
    commits: ['a', 'b'], card: { ...card, blocked: true, unworked: true, updated_by_me: false, plan_done: 1, plan_total: 3, dod_done: 2, dod_total: 4 },
  };
  assert.deepEqual(texts(t, lane({ requires_question: true }), [t.id]), [
    '⇣ pull', '○ spec', '■ blocked', '▲ asks', '◇ unworked', '✎ Grace Hop…', '⇢ pull', '⇅ unsent',
    'Plan 1/3', 'DoD 2/4', '✓ 2', 'claude-…',
  ]);
});

test('sign off only when the lane does not ask; my own change is not marked', () => {
  assert.deepEqual(texts(base, lane({ requires_human_exit: true })), ['◆ sign off']);
  assert.deepEqual(texts(base, lane({ requires_human_exit: true, requires_question: true })), ['▲ asks']);
  assert.deepEqual(texts({ ...base, updated_by: 'ada' }, lane()), []);
});

test('a logbook card says when it was filed', () => {
  assert.deepEqual(texts({ ...base, filed: '2026-01-02' }, lane()), ['⎙ filed 2 Jan']);
  assert.equal(filedDay('garbage'), 'garbage');
  assert.equal(filedDay('2026-13-01'), '2026-13-01');
  assert.equal(filedDay(undefined), '');
});

test('null commits and a missing card do not break', () => {
  assert.deepEqual(texts({ ...base, commits: null, card: undefined }, lane()), []);
});

test('a goal is one line, whatever it holds', () => {
  assert.equal(goalLine('first line\r\nsecond\n\n  third'), 'first line second third');
  assert.equal(goalLine(undefined), '');
  assert.equal(goalLine('  \n '), '');
  assert.equal(goalLine('x'.repeat(1000)).length, 300);
});

test('cut counts code points', () => {
  assert.equal(cut('Ünïcödé😀name', 5), 'Ünïc…');
  assert.equal(cut('short', 10), 'short');
});

test('bars: the first three tags in order, an unregistered one keeps its slot; milestones in file order, 0 is none', () => {
  const t = { ...base, tags: ['a', 'b', 'c', 'd'] };
  assert.deepEqual(tagColours(t, { a: 1, c: 3, d: 4 }), [1, undefined, 3]);
  assert.deepEqual(tagColours({ ...base, tags: null }, {}), []);
  assert.deepEqual(tagColours({ ...base, tags: ['constructor'] }, {}), [undefined]);
  const ms = [
    { id: '1', name: 'q1', colour: 5, members: [t.id] },
    { id: '2', name: 'q2', colour: 0, members: [t.id] },
    { id: '3', name: 'q3', colour: 7, members: ['x'] },
    { id: '4', name: 'q4', colour: 9, members: null },
  ];
  assert.deepEqual(milestoneColours(t, ms), [5, undefined]);
});

test('a card names the epic that counts it, and how many more', () => {
  assert.deepEqual(texts({ ...base, epics: [] }, lane()), []);
  assert.deepEqual(texts({ ...base, epics: ['magic-login'] }, lane()), ['◈ magic-login']);
  assert.deepEqual(texts({ ...base, epics: ['a-very-long-epic-name', 'b'] }, lane()), ['◈ a-very-long-e… +1']);
  assert.match(cardFlags({ ...base, epics: ['x', 'y'] }, lane(), new Set())[0].title, /In epic x, y/);
});
