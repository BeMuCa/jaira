import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Lane } from '@/entities/lane';
import type { Ticket } from '@/entities/ticket';
import { columns } from './columns.ts';

const lane = (id: string, kind: Lane['kind'] = 'work'): Lane => ({ id, name: id.toUpperCase(), kind });
const ticket = (id: string, lane: string): Ticket => ({ id, handle: id, title: id, lane, done: false, direct: true, place: 'board' });
const LANES = [lane('todo'), lane('review'), lane('done', 'terminal'), lane('blocked', 'parking')];
const shape = (lanes: Lane[], tickets: Ticket[]) => columns(lanes, tickets).map((c) => [c.title, c.tickets.map((t) => t.id).join('')]);

test('columns come in the order of the board, each ticket in its lane, an empty lane too', () => {
  assert.deepEqual(shape(LANES, [ticket('A', 'blocked'), ticket('B', 'todo'), ticket('C', 'todo')]), [['TODO', 'BC'], ['REVIEW', ''], ['BLOCKED', 'A']]);
});

test('a lane the board does not have comes last and keeps its tickets', () => {
  assert.deepEqual(shape(LANES, [ticket('A', 'old'), ticket('B', ''), ticket('C', 'todo'), ticket('D', 'old')]).slice(3), [['? old', 'AD'], ['? no lane', 'B']]);
  assert.deepEqual(shape([], [ticket('A', 'todo')]), [['? todo', 'A']]);
  assert.deepEqual(shape([], []), []);
});

test('no ticket is lost or shown twice, the terminal lane included', () => {
  const many = Array.from({ length: 300 }, (_, i) => ticket(`T${i}`, ['todo', 'review', 'done', 'blocked', 'old'][i % 5]));
  const shown = columns(LANES, many).flatMap((c) => c.tickets.map((t) => t.id));
  assert.equal(shown.length, 300);
  assert.equal(new Set(shown).size, 300);
});
