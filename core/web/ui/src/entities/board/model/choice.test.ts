import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { Ticket } from '@/entities/ticket';
import { choices, lanesOf, onBoard, settled } from './choice.ts';

const ticket = (id: string, lane: string, board?: string): Ticket => ({ id, handle: id, title: id, lane, board, done: false, direct: true, place: 'board' });
const BOARDS = [
  { name: 'default', lanes: [{ id: 'todo', name: 'Todo', kind: 'work' as const }] },
  { name: 'bugs', lanes: [{ id: 'found', name: 'Found', kind: 'work' as const }, { id: 'todo', name: 'Todo', kind: 'work' as const }] },
];

test('a repository with several boards offers each and all of them, one with a single board nothing', () => {
  assert.deepEqual(choices(['default', 'bugs']).map((c) => [c.value, c.label]), [['', 'All boards'], ['default', 'default'], ['bugs', 'bugs']]);
  assert.deepEqual(choices(['default']), []);
  assert.deepEqual(choices([]), []);
});

test('a board that is not there is all of them', () => {
  for (const [board, boards, want] of [
    ['bugs', ['default', 'bugs'], 'bugs'],
    ['default', ['default', 'bugs'], 'default'],
    ['', ['default', 'bugs'], ''],
    ['gone', ['default', 'bugs'], ''],
    ['BUGS', ['default', 'bugs'], ''],
    ['bugs', ['default'], ''],
    ['default', ['default'], ''],
    ['bugs', [], ''],
  ] as const) assert.equal(settled(board, [...boards]), want, `${board} of ${boards}`);
});

test('a board shows its own tickets only, in its own lanes and their order', () => {
  const all = [ticket('A', 'todo'), ticket('B', 'found', 'bugs'), ticket('C', 'todo', 'bugs'), ticket('D', 'x', 'gone')];
  const ids = (board: string) => onBoard(all, board).map((t) => t.id).join('');
  assert.deepEqual(['', 'default', 'bugs', 'art'].map(ids), ['ABCD', 'A', 'BC', '']);
  assert.ok(onBoard(all, 'bugs').every((t) => !t.board));
  assert.equal(onBoard(all, '')[1].board, 'bugs');
  const lanes = (board: string) => lanesOf(BOARDS, board).map((l) => l.id);
  assert.deepEqual(['', 'default', 'bugs'].map(lanes), [['todo'], ['todo'], ['found', 'todo']]);
  assert.deepEqual(lanesOf([], ''), []);
});
