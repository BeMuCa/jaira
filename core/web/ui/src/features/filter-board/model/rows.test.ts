import { test } from 'node:test';
import assert from 'node:assert/strict';
import { rows } from './rows.ts';

const t = (id: string, over: object = {}) => ({ id, handle: id, title: id, status: 'todo', ...over });
const data = {
  tickets: {
    todo: [t('1', { assignee: 'Ada', creator: 'ada', tags: ['ui'], card: { hidden: true } }), t('2', { assignee: 'Doe, John' })],
  },
  logbook: [t('3', { creator: 'Ada', tags: ['UI'] })],
  tags: { ui: 3, unused: 4 },
  milestones: [
    { id: 'AAA', name: 'q4', colour: 2, members: ['1', '3', 'gone'] },
    { id: 'BBB', name: 'q4', colour: 0, members: [] },
    { id: 'CCC', name: 'solo', colour: 0 },
  ],
};

test('people: assignee or creator, once per ticket, hidden and filed too, most first', () => {
  assert.deepEqual(rows(data, 'user').map((r) => [r.value, r.count]), [['Ada', 2], ['Doe, John', 1]]);
});
test('tags: the registry and the tickets, one row whatever the case', () => {
  assert.deepEqual(rows(data, 'tag').map((r) => [r.value, r.count, r.colour]), [['ui', 2, 3], ['unused', 0, 4]]);
});
test('milestones: twins carry their ID', () => {
  assert.deepEqual(rows(data, 'milestone').map((r) => [r.value, r.count]), [['q4-AAA', 2], ['q4-BBB', 0], ['solo', 0]]);
});
