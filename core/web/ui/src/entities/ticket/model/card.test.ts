import { test } from 'node:test';
import assert from 'node:assert/strict';
import { filedDay, goalLine, milestoneChips, placeBadges, roundOf, stateBadge, tagChips, ticks } from './card.ts';
import type { BoardLane, BoardTicket, CardInfo, TicketState } from '@/entities/board';

const card: CardInfo = {
  blocked: false, unworked: false, band: '', assignee_me: true, updated_by_me: true,
  plan_done: 0, plan_total: 0, dod_done: 0, dod_total: 0,
};
const base: BoardTicket = { id: '01ABCDEF', handle: 'ABCDEF', title: 't', status: 'todo', ready: true, card };
const lane = (extra: Partial<BoardLane> = {}): BoardLane => ({ id: 'todo', name: 'Todo', kind: 'work', ...extra });
const person = lane({ kind: 'human', requires_question: true });
const signoff = lane({ kind: 'human', requires_human_exit: true });
const done = lane({ kind: 'terminal' });
const parked = lane({ kind: 'parking' });

test('one badge, the first that applies', () => {
  const badge = (t: BoardTicket, l: BoardLane, state: TicketState) => stateBadge(t, l, state)?.text ?? '';
  const all = { ...base, ready: false, blocked_by: ['01XXXXXXQQQQQQ'], card: { ...card, blocked: true, unworked: true } };
  assert.equal(badge(all, person, 'wait'), 'Asks you');
  assert.equal(badge(all, signoff, 'wait'), 'Sign off');
  // An open question says so in signoff too; a blank one is none.
  assert.equal(badge({ ...all, question: '?' }, signoff, 'wait'), 'Asks you');
  assert.equal(badge({ ...all, question: '  ' }, signoff, 'wait'), 'Sign off');
  assert.equal(badge({ ...base, question: '?' }, lane(), ''), '');
  assert.equal(badge(all, done, 'done'), '');
  assert.equal(badge(all, lane(), 'work'), '');
  assert.equal(badge(all, parked, 'stop'), 'Waiting');
  assert.equal(badge(all, lane(), 'stop'), 'After QQQQQQ');
  assert.equal(badge({ ...all, blocked_by: ['pr#12'] }, lane(), 'stop'), 'After PR #12');
  assert.equal(badge({ ...all, blocked_by: ['a', 'b'] }, lane(), 'stop'), 'Blocked');
  assert.equal(badge({ ...all, blocked_by: null }, lane(), 'stop'), 'Blocked');
  assert.equal(badge({ ...base, ready: false, card: { ...card, unworked: true } }, lane(), ''), 'Needs spec');
  assert.equal(badge({ ...base, card: { ...card, unworked: true } }, lane(), ''), 'Unworked');
  assert.equal(badge(base, lane(), ''), '');
  assert.equal(badge({ ...base, card: undefined }, lane(), ''), '');
});

test('where the card stands: old file, on ref, filed, unsent', () => {
  const texts = (t: BoardTicket, unsent: string[] = []) => placeBadges(t, new Set(unsent)).map((b) => b.text);
  assert.deepEqual(texts(base), []);
  assert.deepEqual(texts({ ...base, 'behind-ref': true, 'on-ref-only': true }, [base.id]), ['Old file', 'On ref', 'Unsent']);
  assert.deepEqual(texts({ ...base, filed: '2026-01-02' }), ['Filed 2 Jan']);
  assert.equal(filedDay('garbage'), 'garbage');
  assert.equal(filedDay('2026-13-01'), '2026-13-01');
  assert.equal(filedDay(undefined), '');
});

test('one tick per item, superseded counts as settled', () => {
  const items = (...states: string[]) => ({ ...base, dod_items: states.map((state) => ({ state })) });
  assert.deepEqual(ticks(base), []);
  assert.deepEqual(ticks({ ...base, dod_items: null }), []);
  assert.deepEqual(ticks(items('done', 'superseded', 'doing', 'todo')), ['done', 'done', 'doing', '']);
  assert.equal(ticks(items(...Array<string>(60).fill('done'))).length, 60);
});

test('the round shows from 2 on, not on a finished card', () => {
  assert.equal(roundOf({ ...base, round: 1 }, lane()), 0);
  assert.equal(roundOf(base, lane()), 0);
  assert.equal(roundOf({ ...base, round: 3 }, lane()), 3);
  assert.equal(roundOf({ ...base, round: 3 }, done), 0);
  assert.equal(roundOf({ ...base, round: 3, filed: '' }, lane()), 0);
});

test('two tags and one milestone, the rest named', () => {
  const t = { ...base, tags: ['a', 'constructor', 'c', 'd'] };
  assert.deepEqual(tagChips(t, { a: 1 }), { shown: [{ name: 'a', colour: 1 }, { name: 'constructor', colour: undefined }], rest: ['c', 'd'] });
  assert.deepEqual(tagChips({ ...base, tags: null }, {}), { shown: [], rest: [] });
  const ms = [
    { id: '1', name: 'q1', colour: 0, members: [t.id] },
    { id: '2', name: 'q2', colour: 5, members: ['x'] },
    { id: '3', name: 'q3', colour: 7, members: [t.id] },
    { id: '4', name: 'q4', colour: 9, members: null },
  ];
  assert.deepEqual(milestoneChips(t, ms), { shown: [{ name: 'q1', colour: undefined }], rest: ['q3'] });
});

test('odd text stays one line and whole characters', () => {
  assert.equal(goalLine('first line\r\nsecond\n\n  third'), 'first line second third');
  assert.equal(goalLine(undefined), '');
  assert.equal(goalLine('  \n '), '');
  assert.equal(goalLine('x'.repeat(1000)).length, 300);
});
