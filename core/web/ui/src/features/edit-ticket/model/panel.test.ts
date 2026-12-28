import { test } from 'node:test';
import assert from 'node:assert/strict';
import { agentLane, answerLanes, answerNote, confirms, firstTab, giveBackLanes, nextState, startLane, tabOf } from './panel.ts';
import { itemSlot } from './drafts.ts';
import type { FullTicket } from '../../../entities/ticket/model/full.ts';

const lane = (id: string, over: object = {}) => ({ id, name: id, kind: 'work', ...over });
const board = [
  lane('todo'), lane('in-progress'), lane('testing'), lane('human', { kind: 'human', requires_question: true }),
  lane('signoff', { kind: 'human', requires_human_exit: true }), lane('done', { kind: 'terminal' }),
  lane('blocked', { kind: 'parking' }),
];
const ids = (l: { id: string }[]) => l.map((x) => x.id);

test('the panel opens on Review only for a sign-off', () => {
  assert.deepEqual(['sign-off', 'answer', ''].map((w) => firstTab(w as 'answer')), ['review', 'overview', 'overview']);
});

test('which tab holds a draft', () => {
  assert.equal(tabOf({ kind: 'field', name: 'title' }), '');
  assert.equal(tabOf({ kind: 'field', name: 'goal' }), 'overview');
  assert.equal(tabOf({ kind: 'field', name: 'body' }), 'overview');
  assert.equal(tabOf(itemSlot('dod', 1, 'x', 'proof')), 'overview');
  assert.equal(tabOf({ kind: 'new', name: 'item/plan' }), 'overview');
  assert.equal(tabOf({ kind: 'new', name: 'note' }), 'notes');
  for (const name of ['reject', 'answer', 'give-back', 'follow-up:goal']) assert.equal(tabOf({ kind: 'new', name }), '', name);
});

test('a box steps todo, doing, done and back; superseded starts again', () => {
  assert.deepEqual(['todo', 'doing', 'done', 'superseded', ''].map(nextState), ['doing', 'done', 'todo', 'todo', 'doing']);
});

test('give back goes to an earlier lane, never a parking or asking one', () => {
  assert.deepEqual(ids(giveBackLanes(board, 'signoff')), ['todo', 'in-progress', 'testing']);
  assert.deepEqual(ids(giveBackLanes(board, 'todo')), []);
  assert.deepEqual(ids(giveBackLanes(board, 'nowhere')), []);
});

test('an answer goes to no terminal, parking, or asking lane', () => {
  assert.deepEqual(ids(answerLanes(board)), ['todo', 'in-progress', 'testing', 'signoff']);
});

test('a parked ticket offers its parking lane, preselected: answering alone does not unpark', () => {
  assert.deepEqual(ids(answerLanes(board, 'blocked')), ['todo', 'in-progress', 'testing', 'signoff', 'blocked']);
  assert.equal(startLane(answerLanes(board, 'blocked')), 'blocked');
  assert.equal(startLane(answerLanes(board, 'blocked'), 'todo'), 'todo');
  assert.equal(startLane(answerLanes(board, 'todo')), 'in-progress', 'not parked');
});

test('in-progress is preselected where the board has it, else nothing', () => {
  assert.equal(startLane(answerLanes(board)), 'in-progress');
  assert.equal(startLane([lane('doing'), lane('build')]), '');
  assert.equal(startLane([]), '');
  assert.equal(startLane(answerLanes(board), 'todo'), 'todo');
  assert.equal(startLane(answerLanes(board), 'done'), 'in-progress');
});

test('the note keeps the question on one line', () => {
  assert.equal(answerNote('yes', ''), 'yes');
  assert.equal(answerNote('yes', '  \n '), 'yes');
  assert.equal(answerNote(' yes\r\nplease \n', 'A or B?'), 'yes\nplease\n\nQuestion was: A or B?');
  assert.equal(answerNote('A', 'which?\r\n## Plan\n- [ ] x'), 'A\n\nQuestion was: which? ## Plan - [ ] x');
});

test('the lane an agent line is judged by: only on the board and not rejected, a lane with no file as a work lane', () => {
  const t = (over: object) => ({ status: 'testing', filed_away: '', 'on-ref-only': false, rejected: null, panel: { lanes: board, unknown_lane: false }, ...over }) as unknown as FullTicket;
  assert.equal(agentLane(t({}))?.id, 'testing');
  assert.equal(agentLane(t({ status: 'gone', panel: { lanes: board, unknown_lane: true } }))?.kind, 'work');
  assert.equal(agentLane(t({ status: '' })), undefined);
  for (const off of [
    { filed_away: '.jaira/logbook/a-2026-12-01/x.md' }, { filed_away: '.jaira\\logbook\\archive\\x.md' }, { 'on-ref-only': true },
    { rejected: { kind: 'wontfix', why: '', by: '', at: '' } },
  ]) assert.equal(agentLane(t(off)), undefined, JSON.stringify(off));
});

test('Accept asks about the open criteria only, and only where the lane demands them', () => {
  const item = (n: number, state: string) => ({ n, text: `c${n}`, state, done: state === 'done', proof: '' });
  const dod_items = ['todo', 'doing', 'done', 'superseded'].map((s, i) => item(i + 1, s));
  const of = (accept_confirms: boolean) => confirms({ dod_items, panel: { accept_confirms } } as unknown as FullTicket).map((i) => i.n);
  assert.deepEqual(of(true), [1, 2]);
  assert.deepEqual(of(false), []);
});
